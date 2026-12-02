package scanner

import (
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/model"
)

const unknownAlbum = "Unknown Album"

var (
	yearRe       = regexp.MustCompile(`\d{4}`)
	mbidRe       = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	discFolderRe = regexp.MustCompile(`(?i)^(cd|disc|disk)\s*\d+$`)
)

// audioTags is the subset of file tags the music scanner uses. ffprobe keys
// differ per container (Vorbis comments, ID3 frames, MP4 atoms), so each field
// checks every spelling seen in practice.
type audioTags struct {
	Title, Artist, AlbumArtist, Album, Genre string
	Track, Disc, Year                        int
	Compilation                              bool
	AlbumMBID, ArtistMBID, AlbumArtistMBID   string
	Lyrics                                   string
	ReplayGain                               model.ReplayGainTags
}

func parseAudioTags(raw map[string]string) audioTags {
	first := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(raw[k]); v != "" {
				return v
			}
		}
		return ""
	}

	t := audioTags{
		Title:           first("title"),
		Artist:          first("artist"),
		AlbumArtist:     first("album_artist", "albumartist", "album artist"),
		Album:           first("album"),
		Genre:           first("genre"),
		Track:           leadingInt(first("track", "tracknumber")),
		Disc:            leadingInt(first("disc", "discnumber")),
		Year:            parseYear(first("date", "year", "originaldate", "original_year")),
		Compilation:     first("compilation", "itunescompilation") == "1",
		AlbumMBID:       firstMBID(first("musicbrainz_albumid", "musicbrainz album id")),
		ArtistMBID:      firstMBID(first("musicbrainz_artistid", "musicbrainz artist id")),
		AlbumArtistMBID: firstMBID(first("musicbrainz_albumartistid", "musicbrainz album artist id")),
		Lyrics:          first("lyrics", "unsyncedlyrics", "unsynced lyrics"),
		ReplayGain:      parseReplayGain(raw),
	}
	if t.Lyrics == "" {
		// ID3 USLT frames come through as "lyrics-<language>".
		for k, v := range raw {
			if strings.HasPrefix(k, "lyrics-") && strings.TrimSpace(v) != "" {
				t.Lyrics = strings.TrimSpace(v)
				break
			}
		}
	}
	return t
}

// parseReplayGain reads the ReplayGain tags, which taggers write the same way
// in every container (ID3 TXXX frames, Vorbis comments, MP4 freeform atoms).
// Opus files carry R128 gains instead.
func parseReplayGain(raw map[string]string) model.ReplayGainTags {
	rg := model.ReplayGainTags{
		TrackGain: parseGain(raw["replaygain_track_gain"]),
		TrackPeak: parsePeak(raw["replaygain_track_peak"]),
		AlbumGain: parseGain(raw["replaygain_album_gain"]),
		AlbumPeak: parsePeak(raw["replaygain_album_peak"]),
	}
	if rg.TrackGain == nil {
		rg.TrackGain = parseR128(raw["r128_track_gain"])
	}
	if rg.AlbumGain == nil {
		rg.AlbumGain = parseR128(raw["r128_album_gain"])
	}
	return rg
}

// maxGain bounds believable gains: anything beyond is a broken tag.
const maxGain = 60

// parseGain reads "-7.89 dB".
func parseGain(s string) *float64 {
	s = strings.TrimSpace(s)
	if len(s) > 2 && strings.EqualFold(s[len(s)-2:], "db") {
		s = strings.TrimSpace(s[:len(s)-2])
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.Abs(v) > maxGain {
		return nil
	}
	return &v
}

// parsePeak reads a linear peak, 1.0 being full scale.
func parsePeak(s string) *float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || v <= 0 || v > maxGain {
		return nil
	}
	return &v
}

// parseR128 reads an Opus R128 gain: a Q7.8 fixed-point number of dB that
// aims at -23 LUFS, 5 dB below ReplayGain's -18.
func parseR128(s string) *float64 {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	v := float64(n)/256 + 5
	if math.Abs(v) > maxGain {
		return nil
	}
	return &v
}

// trackNames are the display names and album grouping key of one track,
// with fallbacks applied for missing tags.
type trackNames struct {
	Title, Artist, AlbumArtist, Album string
	AlbumKey                          string
}

func resolveTrackNames(t audioTags, path string) trackNames {
	n := trackNames{Title: t.Title, Artist: t.Artist, Album: t.Album}
	if n.Title == "" {
		n.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if n.Artist == "" {
		n.Artist = t.AlbumArtist
	}
	if n.Artist == "" {
		n.Artist = model.UnknownArtist
	}
	if n.Album == "" {
		n.Album = filepath.Base(albumDir(path))
		if n.Album == "." || n.Album == string(filepath.Separator) {
			n.Album = unknownAlbum
		}
	}

	switch {
	case t.AlbumArtist != "":
		n.AlbumArtist = t.AlbumArtist
	case t.Compilation:
		n.AlbumArtist = model.VariousArtists
	default:
		n.AlbumArtist = n.Artist
	}

	switch {
	case t.AlbumMBID != "":
		n.AlbumKey = "mb:" + t.AlbumMBID
	case t.AlbumArtist != "" || t.Compilation:
		n.AlbumKey = nameKey(n.AlbumArtist) + "|" + nameKey(n.Album)
	default:
		// Without an album artist tag, group by folder: a compilation whose
		// tracks each name a different artist still becomes one album, and is
		// switched to Various Artists after the scan (MarkFolderCompilations).
		n.AlbumKey = "dir:" + albumDir(path) + "|" + nameKey(n.Album)
	}
	return n
}

// albumDir is the folder an album lives in, stepping out of CD1/Disc 2
// subfolders so multi-disc albums stay together.
func albumDir(path string) string {
	dir := filepath.Dir(path)
	if discFolderRe.MatchString(filepath.Base(dir)) {
		return filepath.Dir(dir)
	}
	return dir
}

// nameKey normalizes a name for grouping: case and repeated spaces don't matter.
func nameKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// leadingInt parses "3", "03" and "3/12" as 3; anything else is 0.
func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}

func parseYear(s string) int {
	y, _ := strconv.Atoi(yearRe.FindString(s))
	return y
}

// firstMBID returns the first MusicBrainz id in a tag that may hold several
// ("id1/id2" for multi-artist tracks).
func firstMBID(s string) string {
	return strings.ToLower(mbidRe.FindString(s))
}
