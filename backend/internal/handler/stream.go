package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/mediaerr"
	"github.com/oh-my-oops/velox/internal/apperror/streamerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/hls"
	"github.com/oh-my-oops/velox/internal/logger"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/playback"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/transcoder"
)

type StreamHandler struct {
	svc *service.StreamService
	mgr *transcoder.Manager
	log *slog.Logger
}

func NewStreamHandler(svc *service.StreamService, mgr *transcoder.Manager) *StreamHandler {
	return &StreamHandler{svc: svc, mgr: mgr, log: logger.New("stream")}
}

// pickAudioTracks returns only the audio track matching the given track ID query
// param. Encoding ALL audio streams simultaneously is fragile — a single
// corrupt/unsupported stream can crash the whole ffmpeg process. When no ID is
// provided (or it doesn't match), we fall back to the default track or the first
// one so we always encode exactly one stream.
func pickAudioTracks(all []model.AudioTrack, atParam string) []model.AudioTrack {
	if len(all) == 0 {
		return all
	}
	if atParam != "" {
		if atID, err := strconv.ParseInt(atParam, 10, 64); err == nil {
			for _, t := range all {
				if t.ID == atID {
					return []model.AudioTrack{t}
				}
			}
		}
	}
	for _, t := range all {
		if t.IsDefault {
			return []model.AudioTrack{t}
		}
	}
	return all[:1]
}

// DirectPlay routes the request to the appropriate streaming method based on the
// playback decision engine:
//   - DirectPlay  → HTTP range request (full range support)
//   - DirectStream → fragmented MP4 remux pipe (no codec transcode)
//   - TranscodeAudio / FullTranscode → redirect to HLS master playlist
func (h *StreamHandler) DirectPlay(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	streamSessionID := streamSessionIDFromValues(r.URL.Query())

	// Parse optional file ID — GetPlaybackInfo embeds ?fid= so we serve the exact same file.
	var fileID int64
	if fid := r.URL.Query().Get("fid"); fid != "" {
		if n, parseErr := strconv.ParseInt(fid, 10, 64); parseErr == nil {
			fileID = n
		}
	}

	mf, err := h.svc.GetPrimaryFile(r.Context(), id, fileID)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, mediaerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get media file: %w", err))
		return
	}

	mediaInfo := playback.MediaFileInfo{
		ID:                 int(mf.ID),
		Path:               mf.FilePath,
		VideoCodec:         mf.VideoCodec,
		AudioCodec:         mf.AudioCodec,
		Container:          mf.Container,
		Width:              mf.Width,
		Height:             mf.Height,
		Duration:           int(mf.Duration),
		Bitrate:            mf.Bitrate / 1000,
		IsHDR:              resolveIsHDR(mf),
		NeedsServerTonemap: resolveNeedsTonemap(mf),
	}

	decision := playback.PlaybackDecision{Method: explicitPlaybackMethod(r.URL.Query().Get("pm"))}
	h.log.Debug("DirectPlay request",
		"media_id", id,
		"file_id", fileID,
		"explicit_method", r.URL.Query().Get("pm"),
		"codec", mf.VideoCodec+"/"+mf.AudioCodec,
		"resolution", fmt.Sprintf("%dx%d", mf.Width, mf.Height),
	)
	if decision.Method == "" {
		// Fallback for callers that hit /api/stream directly without going through
		// POST /api/playback/{id}/info first.
		profile := playback.DetectClient(r.UserAgent())
		prefs := playback.UserPreferences{
			MaxStreamingQuality: "original",
			PreferDirectPlay:    true,
		}
		decision = playback.Decide(mediaInfo, profile, prefs)
	}

	// If a non-default audio track is selected (forwarded by GetPlaybackInfo via ?at=N),
	// keep DirectStream lightweight when possible by remuxing the requested audio
	// track; otherwise fall back to HLS.
	if at := r.URL.Query().Get("at"); at != "" {
		trackID, parseErr := strconv.ParseInt(at, 10, 64)
		if parseErr == nil && (decision.Method == playback.MethodDirectPlay || decision.Method == playback.MethodDirectStream) {
			track, trackErr := h.svc.GetAudioTrackForMediaFile(r.Context(), mf.ID, trackID)
			if trackErr == nil {
				w.Header().Set("Content-Type", "video/mp4")
				if err := h.svc.RemuxSelectedAudioToWriter(r.Context(), id, mf, track.StreamIndex, w); err != nil {
					log.Printf("stream: selected-audio remux failed for media %d track %d (%s): %v", id, trackID, mf.FilePath, err)
				}
				return
			}
		}

		http.Redirect(w, r, buildHLSRedirectURL(id, mf.ID, streamSessionID, r.URL.Query()), http.StatusTemporaryRedirect)
		return
	}

	// Check for pre-transcoded file (Plan P: instant playback).
	// Only when no explicit playback method is set — explicit direct play always serves the original.
	if r.URL.Query().Get("pm") == "" {
		if ptFile, err := h.svc.FindPretranscode(r.Context(), mf.ID, 0); err == nil && ptFile != nil && ptFile.Status == "ready" {
			f, err := os.Open(ptFile.FilePath)
			if err == nil {
				defer f.Close()
				stat, err := f.Stat()
				if err == nil {
					w.Header().Set("Cache-Control", "no-store")
					http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
					return
				}
			}
			// Pre-transcode file missing/corrupt — redirect to HLS transcode instead of
			// falling through to Direct Play (which may serve an incompatible original file).
			log.Printf("stream: pretranscode file missing for media %d (%s), falling back to HLS", id, ptFile.FilePath)
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, buildHLSRedirectURL(id, mf.ID, streamSessionID, r.URL.Query()), http.StatusTemporaryRedirect)
			return
		}
	}

	switch decision.Method {
	case playback.MethodDirectPlay:
		resolvedPath, err := h.svc.ResolveFilePath(r.Context(), id, mf)
		if err != nil {
			respondErr(w, r, fmt.Errorf("resolve media path: %w", err))
			return
		}

		// If it's a cloud path, redirect the client directly to the CDN!
		if strings.HasPrefix(resolvedPath, "http://") || strings.HasPrefix(resolvedPath, "https://") {
			http.Redirect(w, r, resolvedPath, http.StatusTemporaryRedirect)
			return
		}

		f, err := os.Open(resolvedPath)
		if err != nil {
			respondErr(w, r, fmt.Errorf("open media file: %w", err))
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil {
			respondErr(w, r, fmt.Errorf("stat media file: %w", err))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)

	case playback.MethodDirectStream:
		// Remux to fragmented MP4 — no codec change, only container repack.
		// Range requests are not supported on a live pipe.
		w.Header().Set("Content-Type", "video/mp4")
		if err := h.svc.RemuxToWriter(r.Context(), id, mf, w); err != nil {
			// Headers already sent; cannot write an error response.
			log.Printf("stream: directstream remux failed for media %d (%s): %v", id, mf.FilePath, err)
			return
		}

	default:
		// TranscodeAudio or FullTranscode: redirect client to HLS endpoint.
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, buildHLSRedirectURL(id, mf.ID, streamSessionID, r.URL.Query()), http.StatusTemporaryRedirect)
	}
}

// HLSMaster serves the realtime HLS master playlist using the merged session engine.
// It is mounted at /api/stream/{id}/hls/master.m3u8.
func (h *StreamHandler) HLSMaster(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	if h.mgr == nil {
		respondErr(w, r, errors.New("stream manager not configured"))
		return
	}

	ss := streamSessionIDFromValues(r.URL.Query())
	if ss == "" {
		ss = newStreamSessionID()
	}

	var fileID int64
	if fid := r.URL.Query().Get("fid"); fid != "" {
		if n, parseErr := strconv.ParseInt(fid, 10, 64); parseErr == nil {
			fileID = n
		}
	}

	subtitleIdx := -1
	if si := r.URL.Query().Get("si"); si != "" {
		if n, parseErr := strconv.Atoi(si); parseErr == nil {
			subtitleIdx = n
		}
	}

	videoCopy := r.URL.Query().Get("vcopy") == "1"

	maxHeight := 0
	if mh := r.URL.Query().Get("mh"); mh != "" {
		if n, parseErr := strconv.Atoi(mh); parseErr == nil {
			maxHeight = n
		}
	}

	mf, err := h.svc.GetPrimaryFile(r.Context(), id, fileID)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, mediaerr.FileNotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get media file: %w", err))
		return
	}

	audioTracks, _ := h.svc.ListAudioTracksForMediaFile(r.Context(), mf.ID)
	audioTracks = pickAudioTracks(audioTracks, r.URL.Query().Get("at"))

	var audioTrackID int64 = 0
	if len(audioTracks) > 0 {
		audioTrackID = audioTracks[0].ID
	}

	key := hls.SessionKey{
		StreamSessionID:   ss,
		MediaID:           id,
		FileID:            mf.ID,
		SubtitleStreamIdx: subtitleIdx,
		AudioTrackID:      audioTrackID,
		VideoCopy:         videoCopy,
		MaxHeight:         maxHeight,
	}

	dvProfile := mf.DVProfile
	resolver := func() (string, error) {
		return h.svc.ResolveFilePath(context.Background(), id, mf)
	}

	sess, err := h.mgr.GetOrCreate(r.Context(), key, resolver, mf.Duration, audioTracks, dvProfile)
	if err != nil {
		respondErr(w, r, fmt.Errorf("create hls session: %w", err))
		return
	}

	startSeg := 0
	if so := r.URL.Query().Get("start"); so != "" {
		if n, err := strconv.ParseFloat(so, 64); err == nil && n > 0 {
			startSeg = int(math.Floor(n / sess.SegLength))
		}
	}

	if err := sess.PrimeFromSegment(r.Context(), startSeg); err != nil {
		h.log.Error("Failed to prime ffmpeg on master m3u8 request", "err", err)
		respondErr(w, r, streamerr.TranscoderUnavailable())
		return
	}

	bw := mf.Bitrate
	if bw == 0 {
		bw = 4000000
	}

	masterStr := hls.GenerateMasterPlaylist(audioTracks, sess.Prefix(), bw)
	masterBytes := rewriteHLSPlaylist([]byte(masterStr), r.URL.Query())

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(masterBytes)
}

// HLSABRMaster serves the adaptive bitrate HLS master playlist.
// Triggers multi-quality transcoding (480p/720p/1080p) if not yet cached.
// The FE quality picker (hls.js levels API) uses the resulting variant streams.
func (h *StreamHandler) HLSABRMaster(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	if streamSessionIDFromValues(r.URL.Query()) != "" {
		respondErr(w, r, streamerr.ABRDisabledForSession())
		return
	}

	var fileID int64
	if fid := r.URL.Query().Get("fid"); fid != "" {
		if n, parseErr := strconv.ParseInt(fid, 10, 64); parseErr == nil {
			fileID = n
		}
	}

	playlistPath, err := h.svc.PrepareABRHLS(r.Context(), id, fileID)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, mediaerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("abr transcoding: %w", err))
		return
	}
	serveHLSPlaylist(w, r, playlistPath)
}

// HLSSegment serves individual HLS .ts segments.
func (h *StreamHandler) HLSSegment(w http.ResponseWriter, r *http.Request) {
	if h.mgr != nil && h.serveV2HLSMedia(w, r) {
		return
	}
	h.serveLegacyHLSSegment(w, r)
}

// serveV2HLSMedia handles v2 fMP4 playlists and segments. It returns false
// when the segment filename is not a v2 session filename, allowing legacy
// MPEG-TS segments from older playlist URLs to continue working.
func (h *StreamHandler) serveV2HLSMedia(w http.ResponseWriter, r *http.Request) bool {
	filename := r.PathValue("segment")

	key, kind, segNum, err := hls.ParseFilename(filename)
	if err != nil {
		return false
	}
	// The route's access check covered {id}, so the file must be for it too.
	if id, idErr := parseID(r, "id"); idErr != nil || id != key.MediaID {
		respondErr(w, r, mediaerr.FileNotFound())
		return true
	}

	mf, err := h.svc.GetPrimaryFile(r.Context(), key.MediaID, key.FileID)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, mediaerr.FileNotFound())
		return true
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get media file: %w", err))
		return true
	}
	audioTracks, _ := h.svc.ListAudioTracksForMediaFile(r.Context(), mf.ID)
	audioTracks = pickAudioTracks(audioTracks, r.URL.Query().Get("at"))

	dvProfile := mf.DVProfile
	resolver := func() (string, error) {
		return h.svc.ResolveFilePath(context.Background(), key.MediaID, mf) // Use background context since resolver might run async or out of original request scope during FFmpeg restarts
	}

	sess, err := h.mgr.GetOrCreate(r.Context(), key, resolver, mf.Duration, audioTracks, dvProfile)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get hls session: %w", err))
		return true
	}

	if strings.HasSuffix(filename, ".m3u8") {
		startSeg := sess.SessionStartSegment()
		if _, ok := sess.GetExtinfSnapshot(kind)[startSeg]; !ok {
			_ = sess.RequestSegment(r.Context(), kind, startSeg)
		}

		// Read before the snapshot: a finished session has read ffmpeg's last segments.
		finished := sess.Finished()
		snapshot := sess.GetExtinfSnapshot(kind)
		opts := hls.RenderOpts{
			ExtinfMap:       snapshot,
			SessionStartSeg: startSeg,
			TotalDuration:   mf.Duration,
			SegLength:       sess.SegLength,
			Prefix:          sess.Prefix(),
			Kind:            kind,
			Finished:        finished,
		}
		// Players align audio to the video's timestamps, so only the video playlist says
		// where the session starts.
		if kind == "video" {
			opts.StartTime, opts.HasStartTime = sess.StartTime(r.Context())
		}
		playlist := hls.RenderMediaPlaylist(opts)

		playlistBytes := rewriteHLSPlaylist([]byte(playlist), r.URL.Query())

		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(playlistBytes)
		return true
	}

	if strings.HasSuffix(filename, ".mp4") && segNum == -1 {
		if err := sess.RequestInitSegment(r.Context(), kind); err != nil {
			h.log.Debug("init segment not available", "segment", filename, "error", err)
			respondErr(w, r, streamerr.SegmentNotFound())
			return true
		}
		serveStaticSegment(w, r, filepath.Join(sess.OutputDir, filename))
		return true
	}

	if strings.HasSuffix(filename, ".m4s") {
		if err := sess.RequestSegment(r.Context(), kind, segNum); err != nil {
			h.log.Debug("segment not available", "segment", filename, "error", err)
			respondErr(w, r, streamerr.SegmentNotFound())
			return true
		}
		serveStaticSegment(w, r, filepath.Join(sess.OutputDir, filename))
		return true
	}

	respondErr(w, r, apperror.Validation("segment", "unsupported extension"))
	return true
}

func (h *StreamHandler) serveLegacyHLSSegment(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	segment := r.PathValue("segment")
	if !isValidSegmentName(segment) {
		respondErr(w, r, apperror.Validation("segment", "invalid segment name"))
		return
	}
	path := h.svc.SegmentPath(id, segment)
	streamSessionID := streamSessionIDFromValues(r.URL.Query())
	if streamSessionID == "" {
		streamSessionID = extractStreamSessionIDFromSegmentName(segment)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		h.log.Debug("segment not ready, waiting",
			"media_id", id,
			"segment", segment,
			"session", streamSessionID,
		)
		waitStart := time.Now()
		if !h.svc.WaitForSegment(streamSessionID, path, 90*time.Second) {
			h.log.Warn("segment wait timeout",
				"media_id", id,
				"segment", segment,
				"waited", time.Since(waitStart),
			)
			respondErr(w, r, streamerr.SegmentNotFound())
			return
		}
		h.log.Debug("segment ready",
			"media_id", id,
			"segment", segment,
			"waited", time.Since(waitStart),
		)
	}

	if strings.HasSuffix(segment, ".m3u8") {
		serveHLSPlaylist(w, r, path)
		return
	}

	// Update last activity so abandoned transcode sessions are killed after a timeout.
	h.svc.TouchTranscodeActivity(id, streamSessionID)

	if strings.HasSuffix(segment, ".mp4") || strings.HasSuffix(segment, ".m4s") {
		w.Header().Set("Content-Type", "video/mp4")
	} else {
		w.Header().Set("Content-Type", "video/mp2t")
	}
	// Allow browser to cache segments for 5 minutes to avoid re-downloading
	// the same segment on seek/rebuffer. Segments are immutable once written.
	w.Header().Set("Cache-Control", "public, max-age=300")
	http.ServeFile(w, r, path)
}

func serveStaticSegment(w http.ResponseWriter, r *http.Request, path string) {
	if strings.HasSuffix(path, ".mp4") || strings.HasSuffix(path, ".m4s") {
		w.Header().Set("Content-Type", "video/mp4")
	} else {
		w.Header().Set("Content-Type", "video/mp2t")
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	http.ServeFile(w, r, path)
}

// StopTranscode kills active FFmpeg transcode processes for a media item.
// Called by the client when leaving the watch page or switching media/quality.
func (h *StreamHandler) StopTranscode(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	streamSessionID := streamSessionIDFromValues(r.URL.Query())
	// Without a stream session this stops every viewer of the media.
	if _, isAdmin, _ := auth.UserFromContext(r.Context()); streamSessionID == "" && !isAdmin {
		respondErr(w, r, apperror.Validation(streamSessionQueryKey, "stream session id required"))
		return
	}
	killed := h.svc.StopTranscode(id, streamSessionID)
	if h.mgr != nil {
		if streamSessionID != "" {
			killed += h.mgr.CancelByStreamSessionID(streamSessionID)
		} else {
			killed += h.mgr.CancelByMediaID(id)
		}
	}
	respondJSON(w, http.StatusOK, map[string]int{"killed": killed})
}

// StopTranscodeBySession kills active FFmpeg processes for a specific
// viewer-scoped stream session without affecting other viewers of the same media.
func (h *StreamHandler) StopTranscodeBySession(w http.ResponseWriter, r *http.Request) {
	streamSessionID := sanitizeStreamSessionID(r.PathValue("ssid"))
	if streamSessionID == "" {
		respondErr(w, r, apperror.Validation("ssid", "invalid stream session id"))
		return
	}
	killed := h.svc.StopTranscode(0, streamSessionID)
	if h.mgr != nil {
		killed += h.mgr.CancelByStreamSessionID(streamSessionID)
	}
	respondJSON(w, http.StatusOK, map[string]int{"killed": killed})
}

// isValidSegmentName validates that a segment filename is safe to serve.
// Only alphanumeric, underscore, hyphen, and dot are allowed; no path separators.
// Accepts .ts (MPEG-TS segments), .m3u8 (audio sub-playlists), and .mp4 (fMP4 init segments).
func isValidSegmentName(name string) bool {
	if name == "" {
		return false
	}
	if !strings.HasSuffix(name, ".ts") && !strings.HasSuffix(name, ".m4s") && !strings.HasSuffix(name, ".m3u8") && !strings.HasSuffix(name, ".mp4") {
		return false
	}
	for _, c := range name {
		allowed := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.'
		if !allowed {
			return false
		}
	}
	return true
}

func buildHLSRedirectURL(mediaID, fileID int64, streamSessionID string, original url.Values) string {
	query := make(url.Values)
	query.Set("fid", strconv.FormatInt(fileID, 10))

	for _, key := range []string{"api_key", "token", "at", "si", "vcopy", "start", streamSessionQueryKey} {
		if value := original.Get(key); value != "" {
			query.Set(key, value)
		}
	}
	if streamSessionID != "" {
		query.Set(streamSessionQueryKey, streamSessionID)
	}

	return "/api/stream/" + strconv.FormatInt(mediaID, 10) + "/hls/master.m3u8?" + query.Encode()
}

func explicitPlaybackMethod(raw string) playback.PlaybackMethod {
	switch raw {
	case "direct":
		return playback.MethodDirectPlay
	case "directstream":
		return playback.MethodDirectStream
	default:
		return ""
	}
}

func serveHLSPlaylist(w http.ResponseWriter, r *http.Request, playlistPath string) {
	content, err := os.ReadFile(playlistPath)
	if err != nil {
		respondErr(w, r, fmt.Errorf("read playlist: %w", err))
		return
	}

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(rewriteHLSPlaylist(content, r.URL.Query()))
}

func rewriteHLSPlaylist(content []byte, original url.Values) []byte {
	apiKey := original.Get("api_key")
	token := original.Get("token")
	at := original.Get("at")
	si := original.Get("si")
	start := original.Get("start")
	streamSessionID := original.Get(streamSessionQueryKey)

	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "#EXT-X-MEDIA:") ||
			strings.HasPrefix(trimmed, "#EXT-X-MAP:") ||
			strings.HasPrefix(trimmed, "#EXT-X-I-FRAME-STREAM-INF:") ||
			strings.HasPrefix(trimmed, "#EXT-X-KEY:") {
			lines[i] = rewriteExtXMediaURI(line, apiKey, token, at, si, start, streamSessionID)
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		lines[i] = appendQueryToPlaylistURI(line, apiKey, token, at, si, start, streamSessionID)
	}

	return []byte(strings.Join(lines, "\n"))
}

func rewriteExtXMediaURI(line, apiKey, token, at, si, startOffset, streamSessionID string) string {
	const marker = `URI="`
	start := strings.Index(line, marker)
	if start < 0 {
		return line
	}
	start += len(marker)
	end := strings.Index(line[start:], `"`)
	if end < 0 {
		return line
	}
	end += start

	return line[:start] + appendQueryToPlaylistURI(line[start:end], apiKey, token, at, si, startOffset, streamSessionID) + line[end:]
}

func appendQueryToPlaylistURI(rawURI, apiKey, token, at, si, start, streamSessionID string) string {
	uri, err := url.Parse(rawURI)
	if err != nil || uri == nil {
		return rawURI
	}

	query := uri.Query()
	if apiKey != "" {
		query.Set("api_key", apiKey)
	}
	if token != "" {
		query.Set("token", token)
	}
	if streamSessionID != "" {
		query.Set(streamSessionQueryKey, streamSessionID)
	}
	if at != "" && strings.HasSuffix(uri.Path, ".m3u8") {
		query.Set("at", at)
	}
	if si != "" && strings.HasSuffix(uri.Path, ".m3u8") {
		query.Set("si", si)
	}
	if start != "" && strings.HasSuffix(uri.Path, ".m3u8") {
		query.Set("start", start)
	}
	uri.RawQuery = query.Encode()
	return uri.String()
}

func parseStartOffset(raw string) float64 {
	if raw == "" {
		return 0
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
