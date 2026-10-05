package model

// Library represents a media library (one or more folders on disk,
// or a cloud folder via StorageProviderID + SourceURL).
type Library struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	Type              string   `json:"type"`  // "movies" | "tvshows" | "mixed" | "anime" | "music"
	Paths             []string `json:"paths"` // local roots; ignored when cloud-backed
	StorageProviderID *int64   `json:"storage_provider_id,omitempty"`
	SourceURL         *string  `json:"source_url,omitempty"`
	CreatedAt         string   `json:"created_at"`
}

const (
	LibraryTypeMovies  = "movies"
	LibraryTypeTVShows = "tvshows"
	LibraryTypeMixed   = "mixed"
	LibraryTypeAnime   = "anime"
	LibraryTypeMusic   = "music"
)

// IsCloudLibrary reports whether this library is backed by a cloud provider.
func (l *Library) IsCloudLibrary() bool {
	return l.StorageProviderID != nil
}

// Genre represents a media genre
type Genre struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	TmdbID *int64 `json:"tmdb_id,omitempty"`
}

// MediaGenre links media or series to genres
type MediaGenre struct {
	MediaID  *int64 `json:"media_id,omitempty"`
	SeriesID *int64 `json:"series_id,omitempty"`
	GenreID  int64  `json:"genre_id"`
}

// Person represents an actor, director, or writer
type Person struct {
	ID          int64       `json:"id"`
	Name        string      `json:"name"`
	TmdbID      *int64      `json:"tmdb_id,omitempty"`
	ProfilePath ProfilePath `json:"profile_path"`
}

// Credit represents a person's role in media or series
type Credit struct {
	ID           int64  `json:"id"`
	MediaID      *int64 `json:"media_id,omitempty"`
	SeriesID     *int64 `json:"series_id,omitempty"`
	PersonID     int64  `json:"person_id"`
	Character    string `json:"character"` // For cast roles
	Role         string `json:"role"`      // "cast" | "director" | "writer"
	DisplayOrder int    `json:"display_order"`
}

// CreditWithPerson includes person details
type CreditWithPerson struct {
	Credit Credit `json:"credit"`
	Person Person `json:"person"`
}

// ScanJob tracks library scan progress
type ScanJob struct {
	ID           int64   `json:"id"`
	LibraryID    int64   `json:"library_id"`
	Status       string  `json:"status"` // "queued" | "scanning" | "completed" | "failed"
	TotalFiles   int     `json:"total_files"`
	ScannedFiles int     `json:"scanned_files"`
	NewFiles     int     `json:"new_files"`
	Errors       int     `json:"errors"`
	ErrorLog     string  `json:"error_log"`
	StartedAt    *string `json:"started_at,omitempty"`
	FinishedAt   *string `json:"finished_at,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// Subtitle represents a subtitle track (embedded or external)
type Subtitle struct {
	ID          int64  `json:"id"`
	MediaFileID int64  `json:"media_file_id"`
	Language    string `json:"language"` // ISO 639-1: 'en', 'vi'
	Codec       string `json:"codec"`    // subrip, ass, webvtt, etc.
	Title       string `json:"title"`
	IsEmbedded  bool   `json:"is_embedded"`
	StreamIndex int    `json:"stream_index"` // -1 for external
	FilePath    string `json:"file_path"`    // empty for embedded
	IsForced    bool   `json:"is_forced"`
	IsDefault   bool   `json:"is_default"`
	IsSDH       bool   `json:"is_sdh"` // Subtitles for Deaf/Hard of Hearing
	// UploadedBy is nil for system subtitles (embedded, scanned, provider-downloaded)
	// and set for subtitles a user uploaded.
	UploadedBy *int64 `json:"uploaded_by"`
	// IsShared publishes an upload to every user. Ignored when UploadedBy is nil,
	// since system subtitles are visible to everyone already.
	IsShared  bool   `json:"is_shared"`
	CreatedAt string `json:"created_at"` // RFC3339, empty for rows predating migration 047
}

// IsOwnedBy reports whether the subtitle is an upload belonging to userID.
func (s *Subtitle) IsOwnedBy(userID int64) bool {
	return s.UploadedBy != nil && *s.UploadedBy == userID
}

// IsSystemOwned reports whether the subtitle came from the server itself rather
// than from a user. Background jobs key off this rather than off visibility:
// a shared upload is readable by everyone but is still not something the server
// vouches for, so it must not seed an auto-translation or suppress a download.
func (s *Subtitle) IsSystemOwned() bool {
	return s.UploadedBy == nil
}

// IsVisibleTo reports whether userID may see this subtitle.
//
// There is deliberately no admin escape hatch: a private upload is visible to
// its owner and to nobody else. Being an administrator of the server is not a
// reason to read what someone chose not to publish.
func (s *Subtitle) IsVisibleTo(userID int64) bool {
	return s.IsSystemOwned() || s.IsShared || s.IsOwnedBy(userID)
}

// CanBeDeletedBy reports whether userID may remove this subtitle.
//
// Anyone may remove their own upload. An admin may additionally remove what the
// server itself produced and what a user published to everyone — but never
// another user's private upload, which they cannot even see.
//
// This is what the endpoint enforces. It is wider than what the clients offer:
// they show a delete control only for the caller's own uploads, so an admin
// clearing out a shared subtitle is a considered act, not a stray tap.
func (s *Subtitle) CanBeDeletedBy(userID int64, isAdmin bool) bool {
	if s.IsOwnedBy(userID) {
		return true
	}
	return isAdmin && (s.IsSystemOwned() || s.IsShared)
}

// AudioTrack represents an audio track in a media file
type AudioTrack struct {
	ID            int64  `json:"id"`
	MediaFileID   int64  `json:"media_file_id"`
	StreamIndex   int    `json:"stream_index"`
	Codec         string `json:"codec"`          // aac, ac3, dts, etc.
	Language      string `json:"language"`       // ISO 639-1
	Channels      int    `json:"channels"`       // 2=stereo, 6=5.1, 8=7.1
	ChannelLayout string `json:"channel_layout"` // "stereo", "5.1"
	Bitrate       int    `json:"bitrate"`
	SampleRate    int    `json:"sample_rate,omitempty"`
	Title         string `json:"title"`
	IsDefault     bool   `json:"is_default"`
}

// SearchResult returns movies and series in separate arrays.
type SearchResult struct {
	Movies []MediaListItem  `json:"movies"`
	Series []SeriesListItem `json:"series"`
}
