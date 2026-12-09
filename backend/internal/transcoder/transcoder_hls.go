package transcoder

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/logger"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

// AudioVariant represents an audio track variant for HLS.
type AudioVariant struct {
	Language    string
	Name        string
	StreamIndex int
	IsDefault   bool
}

// GenerateHLS transcodes (or stream-copies) a video file into HLS segments.
// startOffset seeks the input before transcoding so the resulting HLS session
// starts near the user-requested timeline position.
// videoCopy=true: copies the video stream unchanged and only transcodes audio.
// For video copy, waits for the full transcode to finish (typically ~30-90s)
// so the complete playlist is available and seeking works instantly.
// For full transcode, returns as soon as the first segment is ready.
// Skips if already cached. Deduplicates concurrent requests for the same media.
func (t *Transcoder) GenerateHLS(mediaID int64, streamSessionID string, inputPath string, fileID int64, subtitleStreamIndex int, videoCopy bool, startOffset float64, maxHeight int) error {
	hlsLog := logger.NewWith("hls", "media_id", mediaID, "session", streamSessionID)
	dir := t.HLSDir(mediaID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	startOffset = normalizeStartOffset(startOffset)
	prefix := hlsPrefix(streamSessionID, fileID, subtitleStreamIndex, videoCopy, startOffset)
	masterPath := filepath.Join(dir, prefix+"master.m3u8")
	firstSeg := filepath.Join(dir, prefix+"seg_0000.m4s")
	hdr := isHDRFile(inputPath)

	hlsLog.Debug("GenerateHLS",
		"video_copy", videoCopy,
		"start_offset", startOffset,
		"max_height", maxHeight,
		"hdr", hdr,
		"prefix", prefix,
		"input", filepath.Base(inputPath),
	)

	if videoCopy {
		// Video copy is lightweight (no video encoding) and skips the semaphore.
		// Use background mode so the client can start playing as soon as the
		// first segment is ready, instead of waiting for the full file.
		return t.startHLSBackground(
			mediaID, streamSessionID, masterPath, firstSeg, inputPath, dir, prefix,
			subtitleStreamIndex, hdr, "", videoCopy, startOffset, maxHeight,
		)
	}
	return t.startHLSBackground(
		mediaID, streamSessionID, masterPath, firstSeg, inputPath, dir, prefix,
		subtitleStreamIndex, hdr, t.hwAccel, videoCopy, startOffset, maxHeight,
	)
}

// runHLSFFmpeg runs FFmpeg for single-quality HLS with the given encoder.
// videoCopy=true: copies the video stream unchanged (-c:v copy), transcodes audio only.
// hwAccel="" forces software encoding regardless of t.hwAccel.
func (t *Transcoder) runHLSFFmpeg(ctx context.Context, inputPath, dir, prefix string, siIdx int, hdr bool, hwAccel string, videoCopy bool, startOffset float64, maxHeight int) error {
	masterPath := filepath.Join(dir, prefix+"master.m3u8")
	segPattern := filepath.Join(dir, prefix+"seg_%04d.m4s")
	startOffset = normalizeStartOffset(startOffset)

	var args []string
	if videoCopy {
		// Video copy with fMP4 segments. For seek + stream-copy we must NOT use
		// -copyts -start_at_zero: that combo only shifts mux-level offset and
		// leaves moof/tfdt PTS at the original input timestamps, so playlist
		// EXTINF time disagrees with actual segment PTS and MSE rejects all
		// data via the append window (buffered=empty loop with bufferFullError).
		// Instead let ffmpeg shift timestamps to zero by default, with
		// -avoid_negative_ts make_zero as a safety net to keep PTS monotonic.
		args = []string{"-hide_banner", "-loglevel", "warning",
			"-probesize", "5000000", "-analyzeduration", "5000000",
		}
		if startOffset > 0 {
			args = append(args, "-ss", fmt.Sprintf("%.3f", startOffset))
		}
		args = append(args,
			"-i", inputPath,
			"-avoid_negative_ts", "make_zero",
			"-map_metadata", "-1", "-map_chapters", "-1",
			"-map", "0:v:0", "-map", "0:a:0",
			"-sn",
			"-c:v", "copy",
			"-max_muxing_queue_size", "4096",
			"-muxdelay", "0", "-muxpreload", "0",
			"-c:a", "aac", "-b:a", "192k", "-ac", "2",
			"-f", "hls",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", prefix+"init.mp4",
			"-max_delay", "5000000",
			"-hls_time", "6",
			"-hls_list_size", "0",
			"-hls_playlist_type", "event",
			"-hls_segment_filename", segPattern,
			masterPath,
		)
	} else {
		args = []string{"-hide_banner", "-loglevel", "warning"}
		// TODO: Legacy mode GenerateHLS doesn't pass DVProfile right now. Force SW tonemapping (false) to be safe.
		args = append(args, buildFFmpegInputArgs(hwAccel, hdr, 0, false, inputPath)...)
		if startOffset > 0 {
			args = append(args, "-ss", fmt.Sprintf("%.3f", startOffset))
		}
		args = append(args, "-i", inputPath)
		if siIdx >= 0 {
			args = append(args, buildImageSubtitleBurnInArgs(hwAccel, hdr, inputPath, siIdx)...)
		} else {
			encArgs := buildVideoEncodeArgs(hwAccel, hdr, siIdx, inputPath, 0, false)
			// Insert scale filter for max_height (before any existing -vf).
			// Use HW-aware scale filter to avoid mixing software/hardware filters.
			if maxHeight > 0 {
				scaleFilter := hwScaleFilter(hwAccel, maxHeight)
				inserted := false
				for i, arg := range encArgs {
					if arg == "-vf" && i+1 < len(encArgs) {
						if hdr {
							// HDR: scale AFTER tonemap — placing scale before tonemapx
							// corrupts the HDR color pipeline (swscale can strip color
							// metadata, producing green/magenta color shift).
							encArgs[i+1] = encArgs[i+1] + "," + scaleFilter
						} else if hwAccel == "vaapi" {
							encArgs[i+1] = strings.Replace(encArgs[i+1], "scale_vaapi=format=nv12", scaleFilter, 1)
						} else {
							encArgs[i+1] = scaleFilter + "," + encArgs[i+1]
						}
						inserted = true
						break
					}
				}
				if !inserted {
					encArgs = append([]string{"-vf", scaleFilter}, encArgs...)
				}
			}
			args = append(args, encArgs...)
		}
		args = append(args,
			"-c:a", "aac", "-b:a", "128k", "-ac", "2",
			"-f", "hls",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", prefix+"init.mp4",
			"-hls_time", "6",
			"-hls_list_size", "0",
			"-hls_playlist_type", "event",
			"-hls_segment_filename", segPattern,
			masterPath,
		)
	}

	t.log.Debug("runHLSFFmpeg starting",
		"video_copy", videoCopy,
		"hw_accel", hwAccel,
		"start_offset", startOffset,
		"master", filepath.Base(masterPath),
	)
	t.log.Debug("ffmpeg args", "cmd", "ffmpeg "+strings.Join(args, " "))
	ffmpegStart := time.Now()
	cmd := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			t.log.Debug("ffmpeg cancelled",
				"master", filepath.Base(masterPath),
				"ran_for", time.Since(ffmpegStart),
			)
			return fmt.Errorf("ffmpeg cancelled: %w", ctx.Err())
		}
		stderrStr := stderr.String()
		t.log.Error("ffmpeg failed",
			"master", filepath.Base(masterPath),
			"ran_for", time.Since(ffmpegStart),
			"error", err,
			"stderr", stderrStr,
		)
		return fmt.Errorf("ffmpeg: %w — %s", err, stderrStr)
	}
	t.log.Info("ffmpeg completed",
		"master", filepath.Base(masterPath),
		"video_copy", videoCopy,
		"duration", time.Since(ffmpegStart),
	)
	return nil
}

// GenerateHLSWithAudio generates HLS with multiple audio tracks using #EXT-X-MEDIA.
// Uses a single FFmpeg process for video + all audio outputs (one input read, one
// semaphore slot, video segments start immediately without waiting for audio).
// Falls back to simple HLS when <= 1 audio track.
// videoCopy=true: copies the video stream unchanged, transcodes audio only.
func (t *Transcoder) GenerateHLSWithAudio(mediaID int64, streamSessionID string, inputPath string, audioTracks []model.AudioTrack, fileID int64, subtitleStreamIndex int, videoCopy bool, startOffset float64, maxHeight int) error {
	hlsLog := logger.NewWith("hls-multi", "media_id", mediaID, "session", streamSessionID)
	dir := t.HLSDir(mediaID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	startOffset = normalizeStartOffset(startOffset)
	prefix := hlsPrefix(streamSessionID, fileID, subtitleStreamIndex, videoCopy, startOffset)
	masterPath := filepath.Join(dir, prefix+"master.m3u8")

	hlsLog.Debug("GenerateHLSWithAudio",
		"audio_tracks", len(audioTracks),
		"video_copy", videoCopy,
		"start_offset", startOffset,
		"input", filepath.Base(inputPath),
	)

	if len(audioTracks) == 0 {
		return t.GenerateHLS(mediaID, streamSessionID, inputPath, fileID, subtitleStreamIndex, videoCopy, startOffset, maxHeight)
	}
	// Note: even with a single audio track, we use the multi-output path
	// to ensure the selected track's StreamIndex is used (GenerateHLS
	// hardcodes 0:a:0 which always maps to the first audio stream).

	t.CancelTranscodeByStreamSessionIDExcept(streamSessionID, masterPath)

	// Check active map first (in-progress transcode).
	firstVideoSeg := filepath.Join(dir, prefix+"video_0000.m4s")
	t.mu.Lock()
	if job, ok := t.active[masterPath]; ok {
		t.mu.Unlock()
		return t.waitForFirstSegment(job, firstVideoSeg)
	}
	// Full cache hit: master exists and video playlist is complete.
	videoPlaylist := filepath.Join(dir, prefix+"video.m3u8")
	if isHLSComplete(videoPlaylist) {
		t.mu.Unlock()
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &transcodeJob{
		done:            make(chan struct{}),
		cancel:          cancel,
		mediaID:         mediaID,
		streamSessionID: streamSessionID,
		lastActivity:    time.Now(),
	}
	t.active[masterPath] = job
	t.mu.Unlock()

	hdr := isHDRFile(inputPath)

	// Build variants list (fast, synchronous).
	variants := make([]AudioVariant, 0, len(audioTracks))
	for _, track := range audioTracks {
		name := track.Title
		if name == "" {
			name = track.Language
			if name == "" {
				name = fmt.Sprintf("Audio %d", track.StreamIndex)
			}
		}
		name = strings.ReplaceAll(name, `"`, `'`)
		variants = append(variants, AudioVariant{
			Language:    track.Language,
			Name:        name,
			StreamIndex: track.StreamIndex,
			IsDefault:   track.IsDefault,
		})
	}

	// Audio playlists are namespaced with the same prefix as video to avoid
	// cache collisions between different file/subtitle/videoCopy variants.
	audioPlaylistPaths := make(map[int]string)
	for _, v := range variants {
		audioPlaylistPaths[v.StreamIndex] = filepath.Join(dir, fmt.Sprintf("%saudio_%d.m3u8", prefix, v.StreamIndex))
	}

	// Write master.m3u8 BEFORE encoding starts — it only contains URIs that
	// reference the audio and video playlists. Clients fetch those sub-playlists
	// on demand; WaitForSegment handles the case where they aren't ready yet.
	if err := t.writeMasterPlaylistWithAudio(masterPath, variants, audioPlaylistPaths, prefix); err != nil {
		t.mu.Lock()
		job.err = err
		close(job.done)
		delete(t.active, masterPath)
		t.mu.Unlock()
		return err
	}

	// Single FFmpeg process: video + all audio outputs in one pass.
	// Video copy is lightweight (no encoding) — skip semaphore to avoid
	// blocking on heavy transcode jobs that hold all slots.
	go func() {
		defer cancel()
		if !videoCopy {
			hlsLog.Debug("acquiring transcode slot...")
			slotStart := time.Now()
			release := t.acquireSlot()
			hlsLog.Debug("transcode slot acquired", "waited", time.Since(slotStart))
			defer release()
		}

		ffmpegStart := time.Now()
		job.err = t.runMultiOutputHLS(
			ctx,
			inputPath,
			dir,
			prefix,
			variants,
			subtitleStreamIndex,
			hdr,
			t.hwAccel,
			videoCopy,
			startOffset,
		)
		if job.err != nil && t.hwAccel != "" && !videoCopy && ctx.Err() == nil {
			hlsLog.Warn("HW encode failed, retrying software", "error", job.err)
			job.err = t.runMultiOutputHLS(
				ctx,
				inputPath,
				dir,
				prefix,
				variants,
				subtitleStreamIndex,
				hdr,
				"",
				videoCopy,
				startOffset,
			)
		}

		if job.err != nil && ctx.Err() != nil {
			hlsLog.Debug("multi-audio transcode cancelled")
		} else if job.err != nil {
			hlsLog.Error("multi-audio transcode failed", "error", job.err, "ran_for", time.Since(ffmpegStart))
		} else {
			hlsLog.Info("multi-audio transcode completed", "duration", time.Since(ffmpegStart))
		}

		t.mu.Lock()
		close(job.done)
		delete(t.active, masterPath)
		t.mu.Unlock()
	}()

	return t.waitForFirstSegment(job, firstVideoSeg)
}

// runMultiOutputHLS runs a single FFmpeg process that produces video HLS + N audio
// HLS outputs simultaneously. This avoids reading the input file N+1 times and
// ensures video encoding starts immediately (no audio-blocking-video bottleneck).
func (t *Transcoder) runMultiOutputHLS(ctx context.Context, inputPath, dir, prefix string, variants []AudioVariant, siIdx int, hdr bool, hwAccel string, videoCopy bool, startOffset float64) error {
	args := []string{"-hide_banner", "-loglevel", "warning"}
	startOffset = normalizeStartOffset(startOffset)
	if videoCopy {
		args = append(args, ffmpegInputProbeArgs(inputPath)...)
	} else {
		args = append(args, buildFFmpegInputArgs(hwAccel, hdr, 0, false, inputPath)...)
	}
	if startOffset > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", startOffset))
	}
	args = append(args, "-i", inputPath)

	// Video copy: shift timestamps to zero (default ffmpeg behavior, no -copyts)
	// and use -avoid_negative_ts make_zero as a safety net so moof/tfdt is
	// monotonic from 0. See runHLSFFmpeg comment for the reasoning.
	if videoCopy {
		args = append(args,
			"-avoid_negative_ts", "make_zero",
			"-map_metadata", "-1", "-map_chapters", "-1",
			"-max_muxing_queue_size", "4096",
		)
	}

	// ── Video output ────────────────────────────────────────────────────────
	if videoCopy {
		args = append(args, "-map", "0:v:0", "-c:v", "copy")
	} else if siIdx >= 0 {
		args = append(args, buildImageSubtitleBurnInVideoOnlyArgs(hwAccel, hdr, inputPath, siIdx)...)
	} else {
		args = append(args, "-map", "0:v:0")
		args = append(args, buildVideoEncodeArgs(hwAccel, hdr, siIdx, inputPath, 0, false)...)
	}
	var videoHLSArgs []string
	if videoCopy {
		// fMP4 segments for video copy — timestamps in MOOF atoms.
		videoHLSArgs = []string{
			"-an",
			"-muxdelay", "0", "-muxpreload", "0",
			"-f", "hls", "-max_delay", "5000000",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", prefix + "video_init.mp4",
			"-hls_time", "6",
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-hls_segment_filename", filepath.Join(dir, prefix+"video_%04d.m4s"),
			filepath.Join(dir, prefix+"video.m3u8"),
		}
	} else {
		videoHLSArgs = []string{
			"-an",
			"-f", "hls", "-max_delay", "5000000",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", prefix + "video_init.mp4",
			"-hls_time", "6",
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-hls_segment_filename", filepath.Join(dir, prefix+"video_%04d.m4s"),
			filepath.Join(dir, prefix+"video.m3u8"),
		}
	}
	args = append(args, videoHLSArgs...)

	// ── Audio outputs (one per track, CPU-only AAC) ──
	for _, v := range variants {
		args = append(args,
			"-map", fmt.Sprintf("0:%d", v.StreamIndex),
			"-c:a", "aac", "-b:a", "128k", "-ac", "2",
			"-f", "hls", "-max_delay", "5000000",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", fmt.Sprintf("%saudio_%d_init.mp4", prefix, v.StreamIndex),
			"-hls_time", "6",
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-hls_segment_filename", filepath.Join(dir, fmt.Sprintf("%saudio_%d_%%04d.m4s", prefix, v.StreamIndex)),
			filepath.Join(dir, fmt.Sprintf("%saudio_%d.m3u8", prefix, v.StreamIndex)),
		)
	}

	t.log.Debug("runMultiOutputHLS starting",
		"video_copy", videoCopy,
		"hw_accel", hwAccel,
		"start_offset", startOffset,
		"audio_variants", len(variants),
	)
	t.log.Debug("ffmpeg multi-output args", "cmd", "ffmpeg "+strings.Join(args, " "))
	ffStart := time.Now()
	cmd := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			t.log.Debug("ffmpeg multi-output cancelled", "ran_for", time.Since(ffStart))
			return fmt.Errorf("ffmpeg cancelled: %w", ctx.Err())
		}
		stderrStr := stderr.String()
		t.log.Error("ffmpeg multi-output failed",
			"ran_for", time.Since(ffStart),
			"error", err,
			"stderr", stderrStr,
		)
		return fmt.Errorf("transcode multi-output HLS: %w — %s", err, stderrStr)
	}
	t.log.Info("ffmpeg multi-output completed",
		"video_copy", videoCopy,
		"duration", time.Since(ffStart),
	)
	return nil
}

// startHLSBackground launches FFmpeg for a single-stream HLS transcode in the
// background. Returns as soon as the first .ts segment exists (or an error).
// Deduplicates: a second call for the same masterPath joins the existing job.
func (t *Transcoder) startHLSBackground(mediaID int64, streamSessionID, masterPath, firstSeg, inputPath, dir, prefix string, siIdx int, hdr bool, hwAccel string, videoCopy bool, startOffset float64, maxHeight int) error {
	bgLog := logger.NewWith("hls-bg", "media_id", mediaID, "session", streamSessionID)
	t.CancelTranscodeByStreamSessionIDExcept(streamSessionID, masterPath)

	// Check active map first (in-progress transcode).
	t.mu.Lock()
	if job, ok := t.active[masterPath]; ok {
		t.mu.Unlock()
		bgLog.Debug("joining existing job", "master", filepath.Base(masterPath))
		return t.waitForFirstSegment(job, firstSeg)
	}
	// Full cache hit: complete playlist on disk and not currently running.
	if isHLSComplete(masterPath) {
		t.mu.Unlock()
		bgLog.Debug("cache hit — playlist complete", "master", filepath.Base(masterPath))
		return nil
	}
	bgLog.Debug("starting new background transcode",
		"video_copy", videoCopy,
		"hw_accel", hwAccel,
		"start_offset", startOffset,
		"max_height", maxHeight,
	)
	// Start new background transcode with cancellation support.
	ctx, cancel := context.WithCancel(context.Background())
	job := &transcodeJob{
		done:            make(chan struct{}),
		cancel:          cancel,
		mediaID:         mediaID,
		streamSessionID: streamSessionID,
		lastActivity:    time.Now(),
	}
	t.active[masterPath] = job
	t.mu.Unlock()

	go func() {
		defer cancel()
		// Video copy is lightweight (no encoding) — skip semaphore to avoid
		// blocking on heavy transcode jobs that hold all slots.
		if !videoCopy {
			bgLog.Debug("acquiring transcode slot (30s timeout)...")
			slotStart := time.Now()
			release := t.tryAcquireSlot(30 * time.Second)
			if release == nil {
				bgLog.Error("all transcode slots busy", "waited", time.Since(slotStart))
				t.mu.Lock()
				job.err = fmt.Errorf("all transcode slots busy, try again later")
				close(job.done)
				delete(t.active, masterPath)
				t.mu.Unlock()
				return
			}
			bgLog.Debug("transcode slot acquired", "waited", time.Since(slotStart))
			defer release()
		}

		ffmpegStart := time.Now()
		err := t.runHLSFFmpeg(ctx, inputPath, dir, prefix, siIdx, hdr, hwAccel, videoCopy, startOffset, maxHeight)
		// Only retry with software encoder when HW encoding was attempted (not for video copy).
		if err != nil && hwAccel != "" && !videoCopy && ctx.Err() == nil {
			bgLog.Warn("HW encode failed, retrying software", "error", err)
			err = t.runHLSFFmpeg(ctx, inputPath, dir, prefix, siIdx, hdr, "", videoCopy, startOffset, maxHeight)
		}

		if err != nil && ctx.Err() != nil {
			bgLog.Debug("transcode cancelled")
		} else if err != nil {
			bgLog.Error("background transcode failed", "error", err, "ran_for", time.Since(ffmpegStart))
		} else {
			bgLog.Info("background transcode completed", "duration", time.Since(ffmpegStart))
		}

		// Signal completion BEFORE removing from active map so WaitForSegment
		// can observe the done channel and fail fast instead of timing out.
		t.mu.Lock()
		job.err = err
		close(job.done)
		delete(t.active, masterPath)
		t.mu.Unlock()
	}()

	return t.waitForFirstSegment(job, firstSeg)
}

// startHLSAndWaitComplete is like startHLSBackground but waits for the full
// transcode to finish instead of returning after the first segment.
// Used for video copy mode where the transcode is fast (~30-90s) and we want
// the complete playlist available immediately so seeking works to any position.
func (t *Transcoder) startHLSAndWaitComplete(mediaID int64, streamSessionID, masterPath, firstSeg, inputPath, dir, prefix string, siIdx int, hdr bool, videoCopy bool, startOffset float64, maxHeight int) error {
	t.CancelTranscodeByStreamSessionIDExcept(streamSessionID, masterPath)

	t.mu.Lock()
	if job, ok := t.active[masterPath]; ok {
		t.mu.Unlock()
		// Another goroutine is already transcoding — wait for it to finish.
		<-job.done
		return job.err
	}
	if isHLSComplete(masterPath) {
		t.mu.Unlock()
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &transcodeJob{
		done:            make(chan struct{}),
		cancel:          cancel,
		mediaID:         mediaID,
		streamSessionID: streamSessionID,
		lastActivity:    time.Now(),
	}
	t.active[masterPath] = job
	t.mu.Unlock()
	defer cancel()

	// Run synchronously — video copy is lightweight (no video encoding)
	// and skips the semaphore, so it won't block other transcodes.
	err := t.runHLSFFmpeg(ctx, inputPath, dir, prefix, siIdx, hdr, "", videoCopy, startOffset, maxHeight)
	if err != nil {
		log.Printf("transcoder: video copy transcode failed for %s: %v", masterPath, err)
	}

	t.mu.Lock()
	job.err = err
	close(job.done)
	delete(t.active, masterPath)
	t.mu.Unlock()

	return err
}

// writeMasterPlaylistWithAudio creates the master playlist with #EXT-X-MEDIA tags.
func (t *Transcoder) writeMasterPlaylistWithAudio(masterPath string, variants []AudioVariant, audioPaths map[int]string, prefix string) error {
	var sb strings.Builder
	sb.WriteString("#EXTM3U\n")
	sb.WriteString("#EXT-X-VERSION:4\n")

	groupID := "audio"
	for _, v := range variants {
		// AUTOSELECT must be YES when DEFAULT=YES (RFC 8216 §4.3.4.1).
		yesNo := "NO"
		if v.IsDefault {
			yesNo = "YES"
		}
		sb.WriteString(fmt.Sprintf(
			"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"%s\",LANGUAGE=\"%s\",NAME=\"%s\",DEFAULT=%s,AUTOSELECT=%s,URI=\"%s\"\n",
			groupID,
			v.Language,
			v.Name,
			yesNo,
			yesNo,
			filepath.Base(audioPaths[v.StreamIndex]),
		))
	}

	// 4 Mbps is a realistic estimate for CRF=22 at typical 1080p content.
	sb.WriteString(fmt.Sprintf(
		"#EXT-X-STREAM-INF:BANDWIDTH=4000000,AUDIO=\"%s\"\n",
		groupID,
	))
	sb.WriteString(prefix + "video.m3u8\n")

	return os.WriteFile(masterPath, []byte(sb.String()), 0644)
}

// V2EncoderOpts configures a single-process HLS V2 encode session.
// Used by Session (stream_session.go) to launch per-session FFmpeg processes that produce
// separate video and audio HLS streams (one .m3u8 + .m4s set per track).
type V2EncoderOpts struct {
	InputPath         string
	OutputDir         string
	Prefix            string
	StartSegNum       int
	AudioTracks       []model.AudioTrack
	VideoCopy         bool
	SubtitleStreamIdx int
	DVProfile         int
	MaxHeight         int
	HwAccel           string
	EnableHwTonemap   bool
	SegLength         float64
}

// StartHLSV2Encoder launches a single jellyfin-ffmpeg process that produces
// separate video and per-audio-track HLS fMP4 output streams. The process runs
// continuously until the context is cancelled or playback ends; callers use
// PrimeFromSegment to restart it at a new seek position.
func StartHLSV2Encoder(ctx context.Context, opts V2EncoderOpts) (*exec.Cmd, error) {
	args := []string{"-hide_banner", "-loglevel", "warning"}

	startOffset := float64(opts.StartSegNum) * opts.SegLength

	// Detect HDR before building input args — HDR+VAAPI needs software decode.
	hdr := isHDRFile(opts.InputPath)

	if opts.VideoCopy {
		args = append(args, ffmpegInputProbeArgs(opts.InputPath)...)
	} else {
		args = append(args, buildFFmpegInputArgs(opts.HwAccel, hdr, opts.DVProfile, opts.EnableHwTonemap, opts.InputPath)...)
	}

	if startOffset > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", startOffset))
	}
	args = append(args, "-i", opts.InputPath)

	// CRITICAL: preserve source PTS so segment timestamps match the original
	// video timeline. When ffmpeg is restarted mid-video via -ss, shifting PTS
	// to zero (via -avoid_negative_ts make_zero) causes hls.js to place the
	// first emitted segment at player time 0 instead of at the seek position,
	// so video.currentTime set to the user's resume point points to an empty
	// range and playback freezes. This matches Jellyfin's DynamicHlsController.
	args = append(args,
		"-copyts",
		"-avoid_negative_ts", "disabled",
	)

	if opts.VideoCopy {
		args = append(args,
			"-map_metadata", "-1", "-map_chapters", "-1",
			"-max_muxing_queue_size", "4096",
		)
	}

	if opts.VideoCopy {
		args = append(args, "-map", "0:v:0", "-c:v", "copy")
	} else if opts.SubtitleStreamIdx >= 0 {
		args = append(args, buildImageSubtitleBurnInVideoOnlyArgs(opts.HwAccel, hdr, opts.InputPath, opts.SubtitleStreamIdx)...)
	} else {
		args = append(args, "-map", "0:v:0")
		encArgs := buildVideoEncodeArgs(opts.HwAccel, hdr, opts.SubtitleStreamIdx, opts.InputPath, opts.DVProfile, opts.EnableHwTonemap)
		if opts.MaxHeight > 0 {
			scaleFilter := hwScaleFilter(opts.HwAccel, opts.MaxHeight)
			inserted := false
			for i, arg := range encArgs {
				if arg == "-vf" && i+1 < len(encArgs) {
					if hdr {
						// HDR: scale AFTER tonemap — placing scale before zscale
						// corrupts the HDR color pipeline (swscale strips BT.2020
						// metadata, producing green/magenta color shift).
						encArgs[i+1] = encArgs[i+1] + "," + scaleFilter
					} else if opts.HwAccel == "vaapi" {
						encArgs[i+1] = strings.Replace(encArgs[i+1], "scale_vaapi=format=nv12", scaleFilter, 1)
					} else {
						encArgs[i+1] = scaleFilter + "," + encArgs[i+1]
					}
					inserted = true
					break
				}
			}
			if !inserted {
				encArgs = append([]string{"-vf", scaleFilter}, encArgs...)
			}
		}
		args = append(args, encArgs...)
	}
	if !opts.VideoCopy {
		// A keyframe every SegLength seconds makes every segment SegLength long, so
		// segment N starts at N*SegLength, as seeks and session restarts assume.
		// t counts from the session's first frame, which -ss puts on that grid.
		args = append(args, "-force_key_frames:0", fmt.Sprintf("expr:gte(t,n_forced*%v)", opts.SegLength))
	}

	var videoHLSArgs []string
	if opts.VideoCopy {
		videoHLSArgs = []string{
			"-an",
			"-muxdelay", "0", "-muxpreload", "0",
			"-f", "hls", "-max_delay", "5000000",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", opts.Prefix + "video_-1.mp4",
			"-hls_time", fmt.Sprintf("%v", opts.SegLength),
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-start_number", fmt.Sprintf("%d", opts.StartSegNum),
			"-hls_segment_filename", filepath.Join(opts.OutputDir, opts.Prefix+"video_%d.m4s"),
			filepath.Join(opts.OutputDir, opts.Prefix+"video.m3u8"),
		}
	} else {
		videoHLSArgs = []string{
			"-an",
			"-f", "hls", "-max_delay", "5000000",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", opts.Prefix + "video_-1.mp4",
			"-hls_time", fmt.Sprintf("%v", opts.SegLength),
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-start_number", fmt.Sprintf("%d", opts.StartSegNum),
			"-hls_segment_filename", filepath.Join(opts.OutputDir, opts.Prefix+"video_%d.m4s"),
			filepath.Join(opts.OutputDir, opts.Prefix+"video.m3u8"),
		}
	}
	args = append(args, videoHLSArgs...)

	for i, track := range opts.AudioTracks {
		args = append(args,
			"-map", fmt.Sprintf("0:%d", track.StreamIndex),
			"-c:a", "aac", "-b:a", "192k", "-ac", "2",
			"-af", "aresample=async=1",
			"-f", "hls", "-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", fmt.Sprintf("%saudio%d_-1.mp4", opts.Prefix, i),
			"-hls_time", fmt.Sprintf("%v", opts.SegLength),
			"-hls_list_size", "0", "-hls_playlist_type", "event",
			"-start_number", fmt.Sprintf("%d", opts.StartSegNum),
			"-hls_segment_filename", filepath.Join(opts.OutputDir, fmt.Sprintf("%saudio%d_%%d.m4s", opts.Prefix, i)),
			filepath.Join(opts.OutputDir, fmt.Sprintf("%saudio%d.m3u8", opts.Prefix, i)),
		)
	}

	cmd := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), args...)

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("create ffmpeg stderr pipe: %w", err)
	}
	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			slog.Warn("ffmpeg_v2", "prefix", opts.Prefix, "line", scanner.Text())
		}
	}()

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
