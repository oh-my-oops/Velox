package subtitle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

// makeVideoWithSubtitle writes a 2-second MKV whose stream 1 is an SRT track.
func makeVideoWithSubtitle(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath(ffmpegbin.FFmpeg()); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	srt := filepath.Join(dir, "in.srt")
	if err := os.WriteFile(srt, []byte("1\n00:00:00,500 --> 00:00:01,500\nXin chào\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	video := filepath.Join(dir, "in.mkv")
	out, err := exec.Command(ffmpegbin.FFmpeg(), "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=black:s=64x64:d=2", "-i", srt,
		"-map", "0:v", "-map", "1:s", "-c:v", "ffv1", "-c:s", "srt", "-y", video).CombinedOutput()
	if err != nil {
		t.Fatalf("making test video: %v: %s", err, out)
	}
	return video
}

func TestExtractSubtitle(t *testing.T) {
	tests := []struct {
		name   string
		cached string // content of a .vtt already in the cache dir; "-" = none
	}{
		{"no cache", "-"},
		// An empty file is what an interrupted or still-running FFmpeg leaves.
		{"empty cached file is redone", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			video := makeVideoWithSubtitle(t)
			cacheDir := t.TempDir()
			if tt.cached != "-" {
				if err := os.WriteFile(filepath.Join(cacheDir, "1.vtt"), []byte(tt.cached), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			got, err := ExtractSubtitle(video, 1, cacheDir)
			if err != nil {
				t.Fatalf("ExtractSubtitle: %v", err)
			}
			data, _ := os.ReadFile(got)
			if !strings.Contains(string(data), "Xin chào") {
				t.Fatalf("extracted subtitle = %q, want the cue text", data)
			}
		})
	}
}

// A request that arrives while FFmpeg is still reading a slow source (a cloud
// file) must wait for it, not get its half-written output.
func TestExtractSubtitleCallDuringSlowExtractionGetsFullFile(t *testing.T) {
	video, err := os.ReadFile(makeVideoWithSubtitle(t))
	if err != nil {
		t.Fatal(err)
	}
	slow := filepath.Join(t.TempDir(), "slow.mkv")
	if err = syscall.Mkfifo(slow, 0o644); err != nil {
		t.Fatal(err)
	}
	cacheDir := t.TempDir()

	halfSent := make(chan struct{})
	go func() {
		f, err := os.OpenFile(slow, os.O_WRONLY, 0)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = f.Write(video[:len(video)/2])
		close(halfSent)
		time.Sleep(500 * time.Millisecond)
		_, _ = f.Write(video[len(video)/2:])
	}()

	var wg sync.WaitGroup
	results := make([]string, 2)
	extract := func(i int) {
		defer wg.Done()
		got, err := ExtractSubtitle(slow, 1, cacheDir)
		if err != nil {
			results[i] = "error: " + err.Error()
			return
		}
		data, _ := os.ReadFile(got)
		results[i] = string(data)
	}
	wg.Add(1)
	go extract(0)
	<-halfSent
	time.Sleep(100 * time.Millisecond)
	wg.Add(1)
	go extract(1)
	wg.Wait()

	for i, r := range results {
		if !strings.Contains(r, "Xin chào") {
			t.Errorf("call %d got %q, want the full subtitle", i, r)
		}
	}
}
