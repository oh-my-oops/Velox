package model

// Series represents a TV show
type Series struct {
	ID           int64        `json:"id"`
	LibraryID    int64        `json:"library_id"`
	Title        string       `json:"title"`
	SortTitle    string       `json:"sort_title"`
	TmdbID       *int64       `json:"tmdb_id,omitempty"`
	ImdbID       *string      `json:"imdb_id,omitempty"`
	TvdbID       *int64       `json:"tvdb_id,omitempty"`
	AnilistID    *int64       `json:"anilist_id,omitempty"`
	RomajiTitle  string       `json:"romaji_title"`
	Studio       string       `json:"studio"`
	Overview     string       `json:"overview"`
	Status       string       `json:"status"`         // "Returning Series" | "Ended" | "Canceled"
	Network      string       `json:"network"`        // "CBS", "Netflix", etc.
	FirstAirDate string       `json:"first_air_date"` // YYYY-MM-DD
	PosterPath   PosterPath   `json:"-"`
	BackdropPath BackdropPath `json:"-"`
	LogoPath     LogoPath     `json:"-"`
	ThumbPath    BackdropPath `json:"-"`

	Poster   *ImageResource `json:"poster,omitempty"`
	Backdrop *ImageResource `json:"backdrop,omitempty"`
	Logo     *ImageResource `json:"logo,omitempty"`
	Thumb    *ImageResource `json:"thumb,omitempty"`

	MetadataLocked bool   `json:"metadata_locked"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// SeriesMetadataEditRequest represents a partial metadata edit for series.
type SeriesMetadataEditRequest struct {
	Title          *string       `json:"title"`
	SortTitle      *string       `json:"sort_title"`
	Overview       *string       `json:"overview"`
	Status         *string       `json:"status"`
	Network        *string       `json:"network"`
	FirstAirDate   *string       `json:"first_air_date"`
	Genres         []string      `json:"genres"`
	Credits        []CreditInput `json:"credits"`
	SaveNFO        bool          `json:"save_nfo"`
	MetadataLocked *bool         `json:"metadata_locked"`
}

// Season represents a season of a series
type Season struct {
	ID           int64          `json:"id"`
	SeriesID     int64          `json:"series_id"`
	SeasonNumber int            `json:"season_number"`
	Title        string         `json:"title"`
	Overview     string         `json:"overview"`
	PosterPath   PosterPath     `json:"-"`
	Poster       *ImageResource `json:"poster,omitempty"`
	EpisodeCount int            `json:"episode_count"`
	CreatedAt    string         `json:"created_at"`
}

// Episode represents a single episode linking to a media item
type Episode struct {
	ID            int64          `json:"id"`
	SeriesID      int64          `json:"series_id"`
	SeasonID      int64          `json:"season_id"`
	MediaID       int64          `json:"media_id"`
	EpisodeNumber int            `json:"episode_number"`
	Title         string         `json:"title"`
	Overview      string         `json:"overview"`
	StillPath     StillPath      `json:"-"`
	Still         *ImageResource `json:"still,omitempty"`
	AirDate       string         `json:"air_date"`           // YYYY-MM-DD
	Duration      float64        `json:"duration,omitempty"` // seconds, from primary media_file
	MediaFiles    []MediaFile    `json:"media_files,omitempty"`
	CreatedAt     string         `json:"created_at"`
}

// EpisodeWithMedia combines episode with its media and media file
type EpisodeWithMedia struct {
	Episode     Episode    `json:"episode"`
	Media       Media      `json:"media"`
	PrimaryFile *MediaFile `json:"primary_file,omitempty"`
}

// EpisodeMetadataEditRequest represents a partial metadata edit for an episode.
type EpisodeMetadataEditRequest struct {
	Title          *string `json:"title"`
	Overview       *string `json:"overview"`
	AirDate        *string `json:"air_date"`
	EpisodeNumber  *int    `json:"episode_number"`
	MetadataLocked *bool   `json:"metadata_locked"` // locks the linked media
}

// SeriesWithSeasons combines series with its seasons
type SeriesWithSeasons struct {
	Series  Series   `json:"series"`
	Seasons []Season `json:"seasons"`
}

// SeriesListItem is a superset of Series — all Series fields + genres, season/episode counts.
// Used by GET /api/series list endpoint. No fields removed vs Series.
type SeriesListItem struct {
	ID           int64        `json:"id"`
	LibraryID    int64        `json:"library_id"`
	Title        string       `json:"title"`
	SortTitle    string       `json:"sort_title"`
	TmdbID       *int64       `json:"tmdb_id,omitempty"`
	ImdbID       *string      `json:"imdb_id,omitempty"`
	TvdbID       *int64       `json:"tvdb_id,omitempty"`
	AnilistID    *int64       `json:"anilist_id,omitempty"`
	RomajiTitle  string       `json:"romaji_title"`
	Studio       string       `json:"studio"`
	Overview     string       `json:"overview"`
	Status       string       `json:"status"`
	Network      string       `json:"network"`
	FirstAirDate string       `json:"first_air_date"`
	PosterPath   PosterPath   `json:"-"`
	BackdropPath BackdropPath `json:"-"`
	LogoPath     LogoPath     `json:"-"`
	ThumbPath    BackdropPath `json:"-"`

	Poster   *ImageResource `json:"poster,omitempty"`
	Backdrop *ImageResource `json:"backdrop,omitempty"`
	Logo     *ImageResource `json:"logo,omitempty"`
	Thumb    *ImageResource `json:"thumb,omitempty"`

	MetadataLocked bool   `json:"metadata_locked"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	// Extra fields beyond Series
	Genres       []string `json:"genres"`
	SeasonCount  int      `json:"season_count,omitempty"`
	EpisodeCount int      `json:"episode_count,omitempty"`
}

// SeriesListFilter represents filter parameters for series list queries
type SeriesListFilter struct {
	LibraryID    int64
	AccessUserID int64  // non-zero: only the libraries this user may see
	Search       string // LIKE on title + sort_title
	Genre        string // exact match genre name
	Year         string // 4-digit year string from first_air_date
	Sort         string // "newest" | "oldest" | "rating" | "title"
	Limit        int
	Offset       int
	StartChar    string
}
