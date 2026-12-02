package scanner

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
	"github.com/oh-my-oops/velox/pkg/ffprobe"
)

// loudnessBatch is how many tracks LoudnessAnalyzer lists at a time.
const loudnessBatch = 100

// LoudnessAnalyzer fills in ReplayGain in the background. It reads the gain
// tags of tracks scanned before Velox read them, and has ffmpeg measure the
// loudness of files without tags (EBU R128, which ReplayGain 2.0 is based
// on). One file at a time, on one core, at the lowest CPU priority: a large
// library takes hours on a NAS, and playback must not suffer.
type LoudnessAnalyzer struct {
	repo *repository.MusicRepo

	mu      sync.Mutex
	running bool
	again   bool
}

func NewLoudnessAnalyzer(repo *repository.MusicRepo) *LoudnessAnalyzer {
	return &LoudnessAnalyzer{repo: repo}
}

// Run analyzes every track that needs it. Called while a run is going (after
// another scan), it has that run go round once more instead.
func (a *LoudnessAnalyzer) Run(ctx context.Context) {
	a.mu.Lock()
	if a.running {
		a.again = true
		a.mu.Unlock()
		return
	}
	a.running = true
	a.mu.Unlock()

	for {
		if err := a.runOnce(ctx); err != nil {
			log.Printf("music loudness: %v", err)
		}
		a.mu.Lock()
		again := a.again && ctx.Err() == nil
		a.again = false
		a.running = again
		a.mu.Unlock()
		if !again {
			return
		}
	}
}

func (a *LoudnessAnalyzer) runOnce(ctx context.Context) error {
	// Without them every file would be marked as failed.
	for _, tool := range []string{"nice", ffmpegbin.FFmpeg(), ffmpegbin.FFprobe()} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	var last repository.TrackToAnalyze
	for {
		tracks, err := a.repo.ListTracksToAnalyze(ctx, last, loudnessBatch)
		if err != nil {
			return err
		}
		if len(tracks) == 0 {
			break
		}
		last = tracks[len(tracks)-1]
		for i, t := range tracks {
			if err := a.analyze(ctx, t); err != nil {
				return err
			}
			// An album gets its gain as soon as its tracks are done.
			if i == len(tracks)-1 || tracks[i+1].AlbumID != t.AlbumID {
				if err := a.repo.RefreshAlbumLoudness(ctx, t.AlbumID); err != nil {
					return err
				}
			}
		}
	}
	// Albums whose tracks were tagged, moved or removed since.
	return a.repo.RefreshAlbumLoudness(ctx, 0)
}

// analyze reads the gain tags of one track's file, or measures it. A file
// that can't be read or measured is marked as analyzed all the same, and
// tried again only once it changes. A missing file is left for the next run:
// it may be on a share that is offline for now.
func (a *LoudnessAnalyzer) analyze(ctx context.Context, t repository.TrackToAnalyze) error {
	if _, err := os.Stat(t.FilePath); err != nil {
		return nil
	}
	var tags model.ReplayGainTags
	var l loudness
	probeCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	probe, err := ffprobe.ProbeAudio(probeCtx, t.FilePath)
	cancel()
	if err == nil {
		tags = parseReplayGain(probe.Tags)
		if tags.TrackGain == nil {
			l, err = measureLoudness(ctx, t.FilePath)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		log.Printf("music loudness %s: %v", t.FilePath, err)
	}
	return a.repo.SaveLoudness(ctx, t, tags, l.lufs, l.peak)
}

// loudness is what ffmpeg measured: integrated loudness in LUFS and sample
// peak (linear). Nil for silence.
type loudness struct {
	lufs, peak *float64
}

func measureLoudness(ctx context.Context, path string) (loudness, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	// Per-frame lines go to the verbose log level, which isn't printed:
	// only the summary is.
	out, err := exec.CommandContext(ctx, "nice", "-n", "19", ffmpegbin.FFmpeg(),
		"-hide_banner", "-nostdin", "-nostats", "-threads", "1", "-filter_threads", "1",
		"-i", path, "-map", "0:a:0", "-af", "ebur128=peak=sample:framelog=verbose", "-f", "null", "-",
	).CombinedOutput()
	if err != nil {
		return loudness{}, fmt.Errorf("ffmpeg: %w: %s", err, lastLine(out))
	}
	return parseEBUR128(string(out))
}

var (
	ebur128Loudness = regexp.MustCompile(`\bI:\s+(-?[\d.]+) LUFS`)
	ebur128Peak     = regexp.MustCompile(`\bPeak:\s+(-?[\d.]+|-inf) dBFS`)
)

// ebur128Silence is the floor of the ebur128 filter: what it reports for
// silence.
const ebur128Silence = -70

// parseEBUR128 reads the summary the ebur128 filter prints when done.
func parseEBUR128(out string) (loudness, error) {
	i := strings.LastIndex(out, "Summary:")
	if i < 0 {
		return loudness{}, errors.New("no ebur128 summary")
	}
	summary := out[i:]
	m := ebur128Loudness.FindStringSubmatch(summary)
	if m == nil {
		return loudness{}, errors.New("no integrated loudness in the ebur128 summary")
	}
	var l loudness
	if lufs, err := strconv.ParseFloat(m[1], 64); err == nil && lufs > ebur128Silence {
		l.lufs = &lufs
	}
	if m := ebur128Peak.FindStringSubmatch(summary); m != nil && m[1] != "-inf" {
		if db, err := strconv.ParseFloat(m[1], 64); err == nil {
			peak := math.Round(math.Pow(10, db/20)*1e6) / 1e6
			l.peak = &peak
		}
	}
	return l, nil
}

func lastLine(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return lines[len(lines)-1]
}
