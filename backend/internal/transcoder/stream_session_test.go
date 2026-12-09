package transcoder

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/hls"
	"github.com/oh-my-oops/velox/internal/model"
)

var errRestarted = errors.New("restarted")

func newTestSession(t *testing.T) *Session {
	t.Helper()
	return &Session{
		Key:       hls.SessionKey{StreamSessionID: "ss", MediaID: 1, FileID: 1},
		OutputDir: t.TempDir(),
		// A restart resolves the input first: failing there starts no ffmpeg.
		InputResolver: func() (string, error) { return "", errRestarted },
		AudioTracks:   []model.AudioTrack{{ID: 1}},
		SegLength:     6,
		log:           slog.New(slog.DiscardHandler),
		extinfMap:     make(map[string]map[int]float64),
	}
}

func TestPrimeFromSegmentAfterFFmpegExited(t *testing.T) {
	tests := []struct {
		name        string
		finished    bool
		segNum      int
		wantRestart bool
	}{
		{name: "finished, first segment", finished: true, segNum: 5, wantRestart: false},
		{name: "finished, later segment", finished: true, segNum: 9, wantRestart: false},
		{name: "finished, segment before the start", finished: true, segNum: 3, wantRestart: true},
		{name: "exited with an error", finished: false, segNum: 9, wantRestart: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestSession(t)
			s.startSegment = 5
			s.finished = tt.finished
			seg := filepath.Join(s.OutputDir, hls.SegmentFilename(s.Prefix(), "video", 9))
			if err := os.WriteFile(seg, []byte("m4s"), 0o644); err != nil {
				t.Fatal(err)
			}

			err := s.PrimeFromSegment(context.Background(), tt.segNum)

			if restarted := errors.Is(err, errRestarted); restarted != tt.wantRestart {
				t.Fatalf("restarted = %v (err %v), want %v", restarted, err, tt.wantRestart)
			}
			if _, statErr := os.Stat(seg); (statErr == nil) == tt.wantRestart {
				t.Errorf("segment kept = %v, want %v", statErr == nil, !tt.wantRestart)
			}
		})
	}
}

func TestMonitorJobOnExit(t *testing.T) {
	tests := []struct {
		name         string
		command      string
		wantFinished bool
	}{
		{name: "ffmpeg reached the end", command: "true", wantFinished: true},
		{name: "ffmpeg failed", command: "false", wantFinished: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestSession(t)
			s.startSegment = 5
			// ffmpeg's last writes, which the 500 ms ticker hasn't read yet.
			for _, kind := range []string{"video", "audio0"} {
				playlist := "#EXTM3U\n" +
					"#EXTINF:6.0,\n" + hls.SegmentFilename(s.Prefix(), kind, 5) + "\n" +
					"#EXTINF:6.0,\n" + hls.SegmentFilename(s.Prefix(), kind, 6) + "\n" +
					"#EXTINF:2.5,\n" + hls.SegmentFilename(s.Prefix(), kind, 7) + "\n" +
					"#EXT-X-ENDLIST\n"
				path := filepath.Join(s.OutputDir, hls.MediaPlaylistFilename(s.Prefix(), kind))
				if err := os.WriteFile(path, []byte(playlist), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(tt.command)
			if err := cmd.Start(); err != nil {
				t.Skipf("no %q command: %v", tt.command, err)
			}
			s.cmd = cmd

			s.monitorJob(context.Background(), cmd)

			if s.cmd != nil {
				t.Error("cmd should be cleared after the exit")
			}
			if s.finished != tt.wantFinished {
				t.Errorf("finished = %v, want %v", s.finished, tt.wantFinished)
			}
			if tt.wantFinished {
				for _, kind := range []string{"video", "audio0"} {
					if got := s.currentSegmentOnDisk(kind); got != 7 {
						t.Errorf("%s: last segment = %d, want 7", kind, got)
					}
				}
			}
		})
	}
}

func TestCloseRemovesOnlyItsOwnFiles(t *testing.T) {
	s := newTestSession(t)
	other := hls.BuildPrefix(hls.SessionKey{StreamSessionID: "other", MediaID: 1, FileID: 1})
	mine := []string{
		hls.SegmentFilename(s.Prefix(), "video", 0),
		s.Prefix() + "video.m3u8",
	}
	theirs := hls.SegmentFilename(other, "video", 0)
	for _, name := range append(mine, theirs) {
		if err := os.WriteFile(filepath.Join(s.OutputDir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s.Close()

	for _, name := range mine {
		if _, err := os.Stat(filepath.Join(s.OutputDir, name)); !os.IsNotExist(err) {
			t.Errorf("%s still exists after Close", name)
		}
	}
	if _, err := os.Stat(filepath.Join(s.OutputDir, theirs)); err != nil {
		t.Errorf("another session's file was removed: %v", err)
	}
}

func TestNewManagerRemovesStaleOutput(t *testing.T) {
	base := t.TempDir()
	stale := filepath.Join(base, "1371")
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stale, "v2_ss_old.m4s"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	NewManager(base, "", false)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale folder still exists: %v", err)
	}
	if _, err := os.Stat(base); err != nil {
		t.Errorf("base folder removed: %v", err)
	}
}
