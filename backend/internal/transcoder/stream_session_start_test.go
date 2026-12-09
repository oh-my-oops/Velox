package transcoder

import (
	"context"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/oh-my-oops/velox/internal/hls"
	"github.com/oh-my-oops/velox/internal/model"
)

// A copied video starts at the keyframe before the requested segment; StartTime
// must report that keyframe, on the movie's timeline.
func TestSessionStartTimeCopiedVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	// 90 s, a keyframe every 10 s, with B-frames.
	mkv := filepath.Join(dir, "src.mkv")
	run(t, "ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=24:duration=90",
		"-f", "lavfi", "-i", "sine=duration=90", "-c:v", "libx264", "-preset", "veryfast", "-bf", "2",
		"-g", "240", "-keyint_min", "240", "-sc_threshold", "0", "-pix_fmt", "yuv420p", "-c:a", "aac", mkv)
	// MPEG-TS starts its timestamps at 1.4 s: positions still count from the file start.
	ts := filepath.Join(dir, "src.ts")
	run(t, "ffmpeg", "-loglevel", "error", "-i", mkv, "-c", "copy", ts)

	for _, src := range []string{mkv, ts} {
		t.Run(filepath.Ext(src), func(t *testing.T) {
			s := &Session{
				Key:           hls.SessionKey{StreamSessionID: "ss", MediaID: 1, FileID: 1, VideoCopy: true},
				OutputDir:     t.TempDir(),
				InputResolver: func() (string, error) { return src, nil },
				AudioTracks:   []model.AudioTrack{{ID: 1, StreamIndex: 1}},
				SegLength:     6,
				TotalDur:      90,
				log:           slog.New(slog.DiscardHandler),
				extinfMap:     make(map[string]map[int]float64),
			}
			defer s.Close()

			// Segment 11 is 66 s; the keyframe before it is at 60 s.
			if err := s.PrimeFromSegment(context.Background(), 11); err != nil {
				t.Fatal(err)
			}
			seg := filepath.Join(s.OutputDir, hls.SegmentFilename(s.Prefix(), "video", 12))
			deadline := time.Now().Add(30 * time.Second)
			for { // segment 11 is complete once segment 12 exists
				if _, err := os.Stat(seg); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("ffmpeg wrote no segments")
				}
				time.Sleep(100 * time.Millisecond)
			}

			// ffmpeg seeks MPEG-TS less exactly and may start at the next keyframe
			// (70 s); what matters is that StartTime names the keyframe it used.
			start, ok := s.StartTime(context.Background())
			if !ok || (math.Abs(start-60) > 0.05 && (src == mkv || math.Abs(start-70) > 0.05)) {
				t.Errorf("StartTime = %v, %v; want the keyframe at 60 s, true", start, ok)
			}

			// The audio starts with the video, and says so in its own timestamps:
			// ExoPlayer takes its time zero from whichever rendition loads first, and
			// ignores the edit list ffmpeg writes without frag_discont.
			audio, err := hls.FirstDecodeTime(
				filepath.Join(s.OutputDir, hls.InitFilename(s.Prefix(), "audio0")),
				filepath.Join(s.OutputDir, hls.SegmentFilename(s.Prefix(), "audio0", 11)),
			)
			// MPEG-TS has no seek index: ffmpeg lands between keyframes, and the copied
			// video waits for the next one while the audio starts right away.
			if src == ts {
				return
			}
			// Interleaved audio packets may start a few frames before the keyframe.
			if err != nil || math.Abs(audio-s.sourceStart-start) > 0.15 {
				t.Errorf("audio starts at %v (err %v); want %v, with the video", audio-s.sourceStart, err, start)
			}
		})
	}
}

func TestSessionStartTimeTranscoded(t *testing.T) {
	s := newTestSession(t)
	s.startSegment = 11
	if start, ok := s.StartTime(context.Background()); !ok || start != 66 {
		t.Errorf("StartTime = %v, %v; want 66, true", start, ok)
	}
}

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
}
