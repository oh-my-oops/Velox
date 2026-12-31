package service

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

var audioContentTypes = map[string]string{
	".flac": "audio/flac",
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".aac":  "audio/aac",
	".ogg":  "audio/ogg",
	".oga":  "audio/ogg",
	".opus": "audio/ogg",
	".wav":  "audio/wav",
	".aif":  "audio/aiff",
	".aiff": "audio/aiff",
	".ape":  "audio/x-ape",
	".wv":   "audio/x-wavpack",
	".dsf":  "audio/x-dsf",
	".dff":  "audio/x-dff",
	".wma":  "audio/x-ms-wma",
	".tta":  "audio/x-tta",
}

// AudioContentType is the MIME type of an audio file, from its extension.
func AudioContentType(path string) string {
	if ct := audioContentTypes[strings.ToLower(filepath.Ext(path))]; ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// StreamFile returns the path and content type to serve for a track: the
// original file, or for format "flac" a cached FLAC copy for clients that
// can't decode the original (ALAC in Chrome, APE, WavPack, DSD…). Both are
// plain files, so clients can seek and preload with Range requests.
func (s *MusicService) StreamFile(ctx context.Context, id int64, format string) (string, string, error) {
	t, err := s.repo.GetTrack(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}

	switch format {
	case "":
		return t.FilePath, AudioContentType(t.FilePath), nil
	case "flac":
		path, err := s.flacCopy(t)
		return path, "audio/flac", err
	default:
		return "", "", musicerr.UnsupportedAudioFormat()
	}
}

// flacCopy returns a FLAC version of the track, encoding it on first use.
// The cache name includes size and mtime, so an edited file gets a new copy.
func (s *MusicService) flacCopy(t *model.MusicTrack) (string, error) {
	info, err := os.Stat(t.FilePath)
	if errors.Is(err, os.ErrNotExist) {
		return "", musicerr.FileNotFound()
	}
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", t.FilePath, err)
	}
	out := filepath.Join(s.cacheDir, fmt.Sprintf("%d-%d-%d.flac", t.ID, info.Size(), info.ModTime().Unix()))

	lock := s.transcodeLock(out)
	lock.Lock()
	defer lock.Unlock()

	now := time.Now()
	if err := os.Chtimes(out, now, now); err == nil {
		return out, nil // cached; the fresh mtime keeps it from CleanCache
	}
	if err := os.MkdirAll(s.cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("create music cache dir: %w", err)
	}

	args := []string{"-v", "error", "-y", "-i", t.FilePath, "-map", "0:a:0", "-map_metadata", "-1"}
	if t.SampleRate > 192000 {
		// DSD decodes to 352.8 kHz and up, which few FLAC decoders accept.
		rate := "192000"
		if t.SampleRate%44100 == 0 {
			rate = "176400"
		}
		args = append(args, "-ar", rate)
	}
	if t.BitDepth > 16 || strings.HasPrefix(t.Codec, "dsd") {
		args = append(args, "-sample_fmt", "s32", "-bits_per_raw_sample", "24")
	} else {
		args = append(args, "-sample_fmt", "s16")
	}
	tmp := out + ".part"
	args = append(args, "-c:a", "flac", "-f", "flac", tmp)

	// Not tied to the request: if the client gives up halfway, the next
	// request still finds the finished file.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if msg, err := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), args...).CombinedOutput(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("transcode track %d to flac: %w: %s", t.ID, err, strings.TrimSpace(string(msg)))
	}
	if err := os.Rename(tmp, out); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("store flac copy: %w", err)
	}
	return out, nil
}

func (s *MusicService) transcodeLock(key string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &s.transcodeLocks[h.Sum32()%uint32(len(s.transcodeLocks))]
}

// CleanCache deletes FLAC copies that haven't been streamed for maxAge.
func (s *MusicService) CleanCache(maxAge time.Duration) error {
	entries, err := os.ReadDir(s.cacheDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read music cache: %w", err)
	}
	cutoff := time.Now().Add(-maxAge)
	for _, e := range entries {
		info, err := e.Info()
		if err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(s.cacheDir, e.Name()))
		}
	}
	return nil
}
