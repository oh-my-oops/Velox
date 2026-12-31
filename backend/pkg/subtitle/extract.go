// Package subtitle provides subtitle extraction and conversion utilities.
package subtitle

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

// extractLocks holds one mutex per output path, so a request that arrives
// while FFmpeg is still writing that file waits for it instead of starting a
// second FFmpeg. Reading a cloud file to its end can take minutes.
var extractLocks sync.Map

// ExtractSubtitle extracts an embedded subtitle stream from a video file and
// writes it as a WebVTT file. Results are cached on disk: if the output file
// already exists it is returned immediately without re-running FFmpeg.
//
// videoPath:   absolute path to the source video file
// streamIndex: absolute FFprobe stream index (e.g. 2 for the third stream in
//
//	the container — same value stored in model.Subtitle.StreamIndex)
//
// outputDir:   directory where the .vtt file will be written (created if needed)
//
// Returns the path to the extracted .vtt file.
func ExtractSubtitle(videoPath string, streamIndex int, outputDir string) (string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("creating subtitle cache dir: %w", err)
	}

	outputPath := filepath.Join(outputDir, strconv.Itoa(streamIndex)+".vtt")

	v, _ := extractLocks.LoadOrStore(outputPath, &sync.Mutex{})
	mu, _ := v.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	// Cache hit: skip FFmpeg if the file already exists. A valid WebVTT file
	// is never empty; an empty one was left by an interrupted run.
	if info, err := os.Stat(outputPath); err == nil && info.Size() > 0 {
		return outputPath, nil
	}

	// FFmpeg writes to a temporary name; only a finished file gets the cached
	// name, so a half-written file is never served.
	partPath := outputPath + ".part"

	// Use absolute stream index (-map 0:N) — consistent with how AudioTrack and
	// Subtitle rows are populated by the scanner (absolute FFprobe stream index).
	cmd := exec.Command(ffmpegbin.FFmpeg(),
		"-i", videoPath,
		"-map", fmt.Sprintf("0:%d", streamIndex),
		"-c:s", "webvtt",
		"-f", "webvtt",
		"-y",
		partPath,
	)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// Remove any partial file so a retry can succeed.
		os.Remove(partPath)
		return "", fmt.Errorf("extracting subtitle stream %d from %q: %w", streamIndex, videoPath, err)
	}
	if err := os.Rename(partPath, outputPath); err != nil {
		os.Remove(partPath)
		return "", fmt.Errorf("saving extracted subtitle: %w", err)
	}

	return outputPath, nil
}
