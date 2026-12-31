package model

import "time"

// Artist names the music scanner assigns when tags don't name one.
const (
	UnknownArtist  = "Unknown Artist"
	VariousArtists = "Various Artists"
)

// MusicArtist is an artist inside one music library. Album artists and track
// artists share this table; list endpoints only show artists that own albums.
type MusicArtist struct {
	ID         int64          `json:"id"`
	LibraryID  int64          `json:"library_id"`
	Name       string         `json:"name"`
	Overview   string         `json:"overview"`
	AlbumCount int            `json:"album_count"`
	TrackCount int            `json:"track_count"`
	Image      *ImageResource `json:"image"`

	MusicBrainzID string `json:"-"`
	ImagePath     string `json:"-"` // raw local:// path
}

// MusicAlbum groups tracks that share an album key (see the music scanner).
type MusicAlbum struct {
	ID         int64          `json:"id"`
	LibraryID  int64          `json:"library_id"`
	Title      string         `json:"title"`
	ArtistID   *int64         `json:"artist_id"`
	ArtistName string         `json:"artist_name"`
	Year       int            `json:"year"`
	Genre      string         `json:"genre"`
	TrackCount int            `json:"track_count"`
	Duration   float64        `json:"duration"`
	Quality    string         `json:"quality"` // hires | lossless | "": the best of its tracks
	Cover      *ImageResource `json:"cover"`
	CreatedAt  time.Time      `json:"created_at"`

	MusicBrainzID string `json:"-"`
	CoverPath     string `json:"-"` // raw local:// path
}

// MusicTrack is one audio file in a music library.
type MusicTrack struct {
	ID              int64          `json:"id"`
	LibraryID       int64          `json:"library_id"`
	Title           string         `json:"title"`
	ArtistID        *int64         `json:"artist_id"`
	ArtistName      string         `json:"artist_name"`
	AlbumID         int64          `json:"album_id"`
	AlbumTitle      string         `json:"album_title"`
	AlbumArtistName string         `json:"album_artist_name"`
	TrackNumber     int            `json:"track_number"`
	DiscNumber      int            `json:"disc_number"`
	Duration        float64        `json:"duration"`
	Year            int            `json:"year"`
	Genre           string         `json:"genre"`
	Container       string         `json:"container"`
	Codec           string         `json:"codec"`
	Bitrate         int64          `json:"bitrate"`
	SampleRate      int            `json:"sample_rate"`
	BitDepth        int            `json:"bit_depth"`
	Channels        int            `json:"channels"`
	FileSize        int64          `json:"file_size"`
	Cover           *ImageResource `json:"cover"`
	ReplayGain      *ReplayGain    `json:"replaygain"` // nil: not known (yet)
	CreatedAt       time.Time      `json:"created_at"`

	// The signed-in user's plays: set by the listening history lists (sort
	// recent / most_played) and the album and playlist pages.
	PlayCount    int        `json:"play_count,omitempty"`
	LastPlayedAt *time.Time `json:"last_played_at,omitempty"`

	FilePath       string         `json:"-"`
	FileMtime      int64          `json:"-"`
	CoverPath      string         `json:"-"` // album cover, raw local:// path
	EmbeddedLyrics string         `json:"-"`
	ReplayGainTags ReplayGainTags `json:"-"` // scanner input
}

// ReplayGain is the volume change that plays a track as loud as any other
// (ReplayGain 2.0 aims at -18 LUFS), for the track alone or as part of its
// album. Gains in dB; peaks linear, 1.0 = full scale, 0 = unknown.
type ReplayGain struct {
	TrackGain float64 `json:"track_gain"`
	TrackPeak float64 `json:"track_peak"`
	AlbumGain float64 `json:"album_gain"`
	AlbumPeak float64 `json:"album_peak"`
}

// ReplayGainTags are the ReplayGain tags of an audio file; nil when absent.
type ReplayGainTags struct {
	TrackGain, TrackPeak, AlbumGain, AlbumPeak *float64
}

type MusicAlbumDetail struct {
	MusicAlbum
	Tracks []MusicTrack `json:"tracks"`
}

type MusicArtistDetail struct {
	MusicArtist
	Albums    []MusicAlbum `json:"albums"`
	AppearsOn []MusicAlbum `json:"appears_on"`
}

// MusicPlaylist is a user-owned, ordered list of tracks.
type MusicPlaylist struct {
	ID         int64            `json:"id"`
	Name       string           `json:"name"`
	TrackCount int              `json:"track_count"`
	Duration   float64          `json:"duration"`
	Covers     []*ImageResource `json:"covers"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`

	UserID     int64    `json:"-"`
	CoverPaths []string `json:"-"` // up to 4 distinct album covers, playlist order
}

// MusicPlaylistItem is a track at one position of a playlist. ItemID tells
// duplicates of the same track apart when removing or reordering.
type MusicPlaylistItem struct {
	ItemID int64 `json:"item_id"`
	MusicTrack
}

type MusicPlaylistDetail struct {
	MusicPlaylist
	Tracks []MusicPlaylistItem `json:"tracks"`
}

// MusicLyrics is the lyrics of one track, parsed into lines.
type MusicLyrics struct {
	Source string       `json:"source"` // "file" | "embedded" | "lrclib"
	Synced bool         `json:"synced"`
	Lines  []LyricsLine `json:"lines"`
}

type LyricsLine struct {
	Time float64 `json:"time"` // seconds from track start; 0 when not synced
	Text string  `json:"text"`
}

// MusicGenre is a track genre with how many tracks and albums carry it.
type MusicGenre struct {
	Name       string
	TrackCount int
	AlbumCount int
}
