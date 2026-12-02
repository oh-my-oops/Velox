package service

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

var (
	// [mm:ss], [mm:ss.xx] or [mm:ss:xx] at the start of an LRC line.
	lrcTimeRe = regexp.MustCompile(`^\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	// Enhanced LRC word timings inside a line: <mm:ss.xx>.
	lrcWordTimeRe = regexp.MustCompile(`<\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?>`)
	// ID tags such as [ar:Artist], [ti:Title], [offset:+100].
	lrcTagRe = regexp.MustCompile(`^\[[a-zA-Z#]+:.*\]$`)
)

// Lyrics returns a track's lyrics, or nil when there are none. Sources, in
// order: an .lrc file next to the track, lyrics embedded in its tags, then
// LRCLIB (looked up once per track). Time-synced lyrics win over plain ones.
// When LRCLIB fails and the track has nothing else, it returns
// musicerr.LyricsUnavailable.
func (s *MusicService) Lyrics(ctx context.Context, id int64) (*model.MusicLyrics, error) {
	t, err := s.repo.GetTrack(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if l := parseLyrics(readLRCFile(t.FilePath), "file"); l != nil {
		return l, nil
	}

	stored, err := s.repo.GetTrackLyrics(ctx, id)
	if err != nil {
		return nil, err
	}
	embedded := parseLyrics(stored.Embedded, "embedded")
	if embedded != nil && embedded.Synced {
		return embedded, nil
	}

	lookupFailed := false
	if stored.FetchedAt == nil && s.lyrics != nil && t.ArtistName != model.UnknownArtist {
		text, err := s.lyrics.Get(ctx, t.ArtistName, t.Title, t.AlbumTitle, t.Duration)
		if err != nil {
			// Not recorded, so the lookup is retried next time.
			log.Printf("music: lyrics lookup for track %d: %v", id, err)
			lookupFailed = true
		} else {
			if err := s.repo.SaveFetchedLyrics(ctx, id, text); err != nil {
				return nil, err
			}
			stored.Fetched = text
		}
	}

	if fetched := parseLyrics(stored.Fetched, "lrclib"); fetched != nil && (fetched.Synced || embedded == nil) {
		return fetched, nil
	}
	if embedded == nil && lookupFailed {
		// Not "no lyrics": the client offers to try again.
		return nil, musicerr.LyricsUnavailable()
	}
	return embedded, nil
}

// readLRCFile returns the .lrc file next to an audio file, or "".
func readLRCFile(audioPath string) string {
	base := strings.TrimSuffix(audioPath, filepath.Ext(audioPath))
	for _, ext := range []string{".lrc", ".LRC"} {
		if data, err := os.ReadFile(base + ext); err == nil {
			return string(data)
		}
	}
	return ""
}

// parseLyrics turns LRC or plain text into lines. It returns nil for empty
// text. A line may carry several timestamps ("[00:12.00][01:30.00]chorus").
func parseLyrics(text, source string) *model.MusicLyrics {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}

	var synced, plain []model.LyricsLine
	for _, line := range strings.Split(text, "\n") {
		rest := strings.TrimSpace(line)
		var times []float64
		for {
			m := lrcTimeRe.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			times = append(times, lrcSeconds(m[1], m[2], m[3]))
			rest = rest[len(m[0]):]
		}
		if len(times) > 0 {
			words := strings.TrimSpace(lrcWordTimeRe.ReplaceAllString(rest, ""))
			for _, t := range times {
				synced = append(synced, model.LyricsLine{Time: t, Text: words})
			}
			continue
		}
		if lrcTagRe.MatchString(rest) {
			continue
		}
		plain = append(plain, model.LyricsLine{Text: rest})
	}

	if len(synced) > 0 {
		sort.SliceStable(synced, func(i, j int) bool { return synced[i].Time < synced[j].Time })
		return &model.MusicLyrics{Source: source, Synced: true, Lines: synced}
	}

	// Trim blank lines around the text; blank lines inside separate verses.
	for len(plain) > 0 && plain[0].Text == "" {
		plain = plain[1:]
	}
	for len(plain) > 0 && plain[len(plain)-1].Text == "" {
		plain = plain[:len(plain)-1]
	}
	if len(plain) == 0 {
		return nil
	}
	return &model.MusicLyrics{Source: source, Lines: plain}
}

// lrcSeconds converts LRC minute, second and fraction fields to seconds.
// The fraction is read as decimal digits: "5" = 0.5 s, "05" = 0.05 s.
func lrcSeconds(mins, secs, frac string) float64 {
	m, _ := strconv.Atoi(mins)
	s, _ := strconv.Atoi(secs)
	total := float64(m*60 + s)
	if frac != "" {
		f, _ := strconv.Atoi(frac)
		div := 1.0
		for range len(frac) {
			div *= 10
		}
		total += float64(f) / div
	}
	return total
}
