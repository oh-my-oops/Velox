package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/oh-my-oops/velox/internal/apperror/metadataerr"
	"github.com/oh-my-oops/velox/internal/metadata"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/pkg/anilist"
	"github.com/oh-my-oops/velox/pkg/fanart"
	"github.com/oh-my-oops/velox/pkg/nameparser"
	"github.com/oh-my-oops/velox/pkg/omdb"
	"github.com/oh-my-oops/velox/pkg/thetvdb"
	"github.com/oh-my-oops/velox/pkg/tmdb"
	"github.com/oh-my-oops/velox/pkg/tvmaze"
)

// MetadataService orchestrates metadata matching and persistence.
type MetadataService struct {
	tmdbClient      *tmdb.Client
	anilistClient   *anilist.Client
	omdbClient      *omdb.Client
	tvdbClient      *thetvdb.Client
	fanartClient    *fanart.Client
	tvmazeClient    *tvmaze.Client
	matcher         *metadata.Matcher
	libraryRepo     *repository.LibraryRepo
	mediaRepo       *repository.MediaRepo
	mediaFileRepo   *repository.MediaFileRepo
	seriesRepo      *repository.SeriesRepo
	seasonRepo      *repository.SeasonRepo
	episodeRepo     *repository.EpisodeRepo
	genreRepo       *repository.GenreRepo
	personRepo      *repository.PersonRepo
	notificationSvc *NotificationService
	imagemetaSvc    imagemetaProcessor

	// Mutexes protecting find-or-create operations against concurrent duplicate
	// creation when the scanner processes multiple episodes in parallel.
	seriesCreateMu sync.Mutex
	seasonCreateMu sync.Mutex
}

// imagemetaProcessor defines the interface for async image metadata processing.
type imagemetaProcessor interface {
	Enqueue(path string)
	SaveManual(ctx context.Context, meta *model.ImageMetadata) error
}

// SetImageMetaService sets the optional image meta service.
func (s *MetadataService) SetImageMetaService(svc imagemetaProcessor) {
	if isNilInterface(svc) {
		s.imagemetaSvc = nil
		return
	}
	s.imagemetaSvc = svc
}

// enqueueImageForCompute queues an image path for async blurhash calculation.
func (s *MetadataService) enqueueImageForCompute(path string) {
	if s.imagemetaSvc != nil && path != "" {
		s.imagemetaSvc.Enqueue(path)
	}
}

// SaveImageMeta directly upserts a computed blurhash for an image.
func (s *MetadataService) SaveImageMeta(ctx context.Context, path string, blurhash string, width int, height int) {
	if s.imagemetaSvc == nil {
		return
	}
	_ = s.imagemetaSvc.SaveManual(ctx, &model.ImageMetadata{
		Path:     path,
		Blurhash: blurhash,
		Width:    width,
		Height:   height,
	})
}

// SetNotificationService sets the optional notification service for identify events.
func (s *MetadataService) SetNotificationService(svc *NotificationService) {
	s.notificationSvc = svc
}

// SetOMDbClient sets an optional OMDb client for rating enrichment.
func (s *MetadataService) SetOMDbClient(client *omdb.Client) {
	s.omdbClient = client
}

// SetTVDBClient sets an optional TheTVDB client for additional metadata.
func (s *MetadataService) SetTVDBClient(client *thetvdb.Client) {
	s.tvdbClient = client
}

// SetFanartClient sets an optional fanart.tv client for artwork enrichment.
func (s *MetadataService) SetFanartClient(client *fanart.Client) {
	s.fanartClient = client
}

// SetTVmazeClient sets an optional TVmaze client for TV schedule/network data.
func (s *MetadataService) SetTVmazeClient(client *tvmaze.Client) {
	s.tvmazeClient = client
}

// NewMetadataService creates a new metadata service.
func NewMetadataService(
	tmdbClient *tmdb.Client,
	anilistClient *anilist.Client,
	libraryRepo *repository.LibraryRepo,
	mediaRepo *repository.MediaRepo,
	mediaFileRepo *repository.MediaFileRepo,
	seriesRepo *repository.SeriesRepo,
	seasonRepo *repository.SeasonRepo,
	episodeRepo *repository.EpisodeRepo,
	genreRepo *repository.GenreRepo,
	personRepo *repository.PersonRepo,
) *MetadataService {
	var matcher *metadata.Matcher
	if tmdbClient != nil {
		matcher = metadata.NewMatcher(tmdbClient)
	}
	return &MetadataService{
		tmdbClient:    tmdbClient,
		anilistClient: anilistClient,
		matcher:       matcher,
		libraryRepo:   libraryRepo,
		mediaRepo:     mediaRepo,
		mediaFileRepo: mediaFileRepo,
		seriesRepo:    seriesRepo,
		seasonRepo:    seasonRepo,
		episodeRepo:   episodeRepo,
		genreRepo:     genreRepo,
		personRepo:    personRepo,
	}
}

// MatchAndPersistMovie matches a movie against TMDb and saves metadata.
// Skips if media already has a tmdb_id (unless force is true).
// Skips if metadata is locked (admin manual edit protected from rescan override).
func (s *MetadataService) MatchAndPersistMovie(ctx context.Context, media *model.Media, parsed nameparser.ParsedMedia, filePath string, force bool) error {
	if s.matcher == nil || s.tmdbClient == nil {
		return nil
	}
	if !force && media.MetadataLocked {
		return nil // Respect manual edits
	}
	if !force && media.TmdbID != nil {
		return nil // Already matched
	}

	result, err := s.matcher.MatchMovie(ctx, parsed, filePath)
	if err != nil {
		return fmt.Errorf("match movie: %w: %w", metadataerr.ProviderUnavailable(), err)
	}

	// Fallback: if no movie match, try TV series search.
	// BBC documentaries and similar content often live in movie libraries
	// but only match as TV series on TMDb (e.g. "Frozen Planet", "Africa").
	if !result.Found {
		return s.fallbackMatchAsTVSeries(ctx, media, parsed, filePath)
	}

	// Update media with TMDb metadata
	tmdbID := int64(result.TMDbID)
	media.TmdbID = &tmdbID
	if result.IMDbID != "" {
		media.ImdbID = &result.IMDbID
	}
	media.Title = result.Title
	media.SortTitle = result.Title
	media.Overview = result.Overview
	media.ReleaseDate = result.ReleaseDate
	media.Rating = result.Rating
	media.PosterPath = model.PosterPath(result.PosterPath)
	media.BackdropPath = model.BackdropPath(result.BackdropPath)
	s.enqueueImageForCompute(result.PosterPath)
	s.enqueueImageForCompute(result.BackdropPath)

	if err := s.mediaRepo.Update(ctx, media); err != nil {
		return err
	}

	// Sync genres and credits
	s.syncMediaGenres(ctx, media.ID, result.Genres)
	s.syncMediaCredits(ctx, media.ID, result.Cast, result.Crew)

	// Enrich with OMDb ratings (IMDb, RT, Metacritic)
	s.enrichOMDbRatings(ctx, media)

	// Enrich with fanart.tv artwork (logo, thumb)
	s.enrichFanartMovie(ctx, media)

	return nil
}

// fallbackMatchAsTVSeries tries TMDb TV search when movie search fails.
// Applies series-level metadata (poster, overview, genres) to the media item
// so it's not left blank. Common for BBC documentaries in movie libraries.
func (s *MetadataService) fallbackMatchAsTVSeries(ctx context.Context, media *model.Media, parsed nameparser.ParsedMedia, filePath string) error {
	tvResult, err := s.matcher.MatchTVShow(ctx, parsed, filePath)
	if err != nil || !tvResult.Found {
		return nil
	}

	log.Printf("metadata: movie fallback → TV series match for %q → %q (tmdb:%d)", media.Title, tvResult.SeriesTitle, tvResult.SeriesID)

	seriesTitle := tvResult.SeriesTitle
	if seriesTitle == "" {
		seriesTitle = tvResult.Title
	}
	overview := tvResult.SeriesOverview
	if overview == "" {
		overview = tvResult.Overview
	}
	poster := tvResult.SeriesPoster
	if poster == "" {
		poster = tvResult.PosterPath
	}

	tmdbID := int64(tvResult.SeriesID)
	media.TmdbID = &tmdbID
	media.Overview = overview
	media.PosterPath = model.PosterPath(poster)
	media.BackdropPath = model.BackdropPath(tvResult.BackdropPath)
	media.Rating = tvResult.Rating
	if tvResult.SeriesAirDate != "" {
		media.ReleaseDate = tvResult.SeriesAirDate
	}
	s.enqueueImageForCompute(poster)
	s.enqueueImageForCompute(tvResult.BackdropPath)

	if err := s.mediaRepo.Update(ctx, media); err != nil {
		return err
	}

	s.syncMediaGenres(ctx, media.ID, tvResult.Genres)
	s.syncMediaCredits(ctx, media.ID, tvResult.Cast, tvResult.Crew)

	return nil
}

// MatchAndPersistEpisode matches a TV episode against TMDb and saves metadata.
// Skips if metadata is locked (admin manual edit protected from rescan override).
func (s *MetadataService) MatchAndPersistEpisode(ctx context.Context, media *model.Media, parsed nameparser.ParsedMedia, filePath string, libraryID int64, force bool) error {
	if s.matcher == nil || s.tmdbClient == nil {
		return nil
	}
	if !force && media.MetadataLocked {
		return nil // Respect manual edits
	}
	if !force && media.TmdbID != nil {
		return nil
	}

	result, err := s.matcher.MatchTVShow(ctx, parsed, filePath)
	if err != nil {
		return fmt.Errorf("match episode: %w: %w", metadataerr.ProviderUnavailable(), err)
	}
	if !result.Found {
		return nil
	}

	// Find or create series
	series, err := s.findOrCreateSeries(ctx, result, libraryID)
	if err != nil {
		return err
	}

	// Find or create season
	season, err := s.findOrCreateSeason(ctx, series.ID, result.SeasonNumber)
	if err != nil {
		return err
	}

	// Update the media (episode) with TMDb data
	if result.TMDbID > 0 {
		tmdbID := int64(result.TMDbID)
		media.TmdbID = &tmdbID
	}
	if result.TvdbID > 0 {
		tvdbID := int64(result.TvdbID)
		media.TvdbID = &tvdbID
	}
	media.Title = result.EpisodeTitle
	if media.Title == "" {
		media.Title = result.Title
	}
	media.SortTitle = media.Title
	media.Overview = result.Overview
	media.ReleaseDate = result.ReleaseDate
	media.Rating = result.Rating
	if result.StillPath != "" {
		media.PosterPath = model.PosterPath(result.StillPath)
	} else {
		media.PosterPath = model.PosterPath(result.PosterPath)
	}
	media.BackdropPath = model.BackdropPath(result.BackdropPath)
	s.enqueueImageForCompute(string(media.PosterPath))
	s.enqueueImageForCompute(string(media.BackdropPath))

	if err := s.mediaRepo.Update(ctx, media); err != nil {
		return err
	}

	// Link episode to series/season
	s.linkEpisode(ctx, media.ID, series.ID, season.ID, result.EpisodeNumber, media.Title, media.Overview, string(media.PosterPath))

	return nil
}

// findOrCreateSeries looks up a series by TMDb ID, or creates one.
// The DB check+create is protected by seriesCreateMu to prevent duplicate rows
// when multiple scanner workers process episodes from the same series in parallel.
// HTTP enrichment happens outside the lock so it doesn't stall other workers.
func (s *MetadataService) findOrCreateSeries(ctx context.Context, result *metadata.TVMatchResult, libraryID int64) (*model.Series, error) {
	series, isNew, err := s.ensureSeries(ctx, result, libraryID)
	if err != nil || !isNew {
		return series, err
	}

	// Enrichment for newly created series only — safe outside the lock because
	// series.ID is now stable and no other worker will create the same row.
	s.syncSeriesGenres(ctx, series.ID, result.Genres)
	s.syncSeriesCredits(ctx, series.ID, result.Cast, result.Crew)
	s.enrichTVDBSeries(ctx, series)
	s.enrichFanartShow(ctx, series)
	s.enrichTVmazeSeries(ctx, series)

	return series, nil
}

// ensureSeries performs the find-or-create under a mutex to prevent TOCTOU races
// when parallel workers process episodes from the same series simultaneously.
// Returns (series, isNew, err).
func (s *MetadataService) ensureSeries(ctx context.Context, result *metadata.TVMatchResult, libraryID int64) (*model.Series, bool, error) {
	s.seriesCreateMu.Lock()
	defer s.seriesCreateMu.Unlock()

	if result.SeriesID > 0 {
		tmdbID := int64(result.SeriesID)
		existing, err := s.seriesRepo.GetByTmdbID(ctx, libraryID, tmdbID)
		if err == nil && existing != nil {
			return existing, false, nil
		}
		if err != nil && !errors.Is(err, repository.ErrNotFound) && !errors.Is(err, sql.ErrNoRows) {
			return nil, false, err
		}
	}

	seriesTitle := result.SeriesTitle
	if seriesTitle == "" {
		seriesTitle = result.Title
	}
	seriesOverview := result.SeriesOverview
	if seriesOverview == "" {
		seriesOverview = result.Overview
	}
	series := &model.Series{
		LibraryID:    libraryID,
		Title:        seriesTitle,
		SortTitle:    seriesTitle,
		Overview:     seriesOverview,
		FirstAirDate: result.SeriesAirDate,
		PosterPath:   model.PosterPath(result.SeriesPoster),
		BackdropPath: model.BackdropPath(result.BackdropPath),
	}
	if result.SeriesID > 0 {
		tmdbID := int64(result.SeriesID)
		series.TmdbID = &tmdbID
	}
	if result.TvdbID > 0 {
		tvdbID := int64(result.TvdbID)
		series.TvdbID = &tvdbID
	}

	if err := s.seriesRepo.Create(ctx, series); err != nil {
		return nil, false, err
	}

	s.enqueueImageForCompute(string(series.PosterPath))
	s.enqueueImageForCompute(string(series.BackdropPath))

	return series, true, nil
}

// findOrCreateSeason looks up or creates a season for a series.
// Protected by seasonCreateMu to prevent duplicate rows when parallel workers
// process episodes from the same season simultaneously.
func (s *MetadataService) findOrCreateSeason(ctx context.Context, seriesID int64, seasonNumber int) (*model.Season, error) {
	if seasonNumber <= 0 {
		seasonNumber = 1
	}

	s.seasonCreateMu.Lock()
	defer s.seasonCreateMu.Unlock()

	existing, err := s.seasonRepo.GetBySeriesAndNumber(ctx, seriesID, seasonNumber)
	if err == nil && existing != nil {
		return existing, nil
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	season := &model.Season{
		SeriesID:     seriesID,
		SeasonNumber: seasonNumber,
		Title:        "",
	}
	if err := s.seasonRepo.Create(ctx, season); err != nil {
		return nil, err
	}
	return season, nil
}

// linkEpisode creates or updates the episode record linking media to series/season.
func (s *MetadataService) linkEpisode(ctx context.Context, mediaID, seriesID, seasonID int64, episodeNumber int, title, overview, stillPath string) {
	if episodeNumber <= 0 {
		return
	}

	existing, err := s.episodeRepo.GetByMediaID(ctx, mediaID)
	if err == nil && existing != nil {
		// Update metadata if missing
		if (existing.Title == "" && title != "") || (existing.StillPath == "" && stillPath != "") || (existing.Overview == "" && overview != "") {
			existing.Title = title
			existing.Overview = overview
			existing.StillPath = model.StillPath(stillPath)
			if updateErr := s.episodeRepo.Update(ctx, existing); updateErr != nil {
				log.Printf("Failed to update episode metadata: %v", updateErr)
			}
		}
		return
	}

	ep := &model.Episode{
		SeriesID:      seriesID,
		SeasonID:      seasonID,
		MediaID:       mediaID,
		EpisodeNumber: episodeNumber,
		Title:         title,
		Overview:      overview,
		StillPath:     model.StillPath(stillPath),
	}
	if err := s.episodeRepo.Create(ctx, ep); err != nil {
		log.Printf("Failed to link episode: %v", err)
	}
}

// updateEpisodeLink updates an existing episode record with the correct season/episode.
func (s *MetadataService) updateEpisodeLink(ctx context.Context, episode *model.Episode, seasonNum, episodeNum int, media *model.Media) {
	if seasonNum <= 0 || episodeNum <= 0 {
		return
	}

	// Find or create the correct season
	season, err := s.findOrCreateSeason(ctx, episode.SeriesID, seasonNum)
	if err != nil {
		log.Printf("Failed to find/create season %d for series %d: %v", seasonNum, episode.SeriesID, err)
		return
	}

	// Update the episode record with correct season and number
	episode.SeasonID = season.ID
	episode.EpisodeNumber = episodeNum
	if err := s.episodeRepo.UpdateSeasonLink(ctx, episode.ID, season.ID, episodeNum); err != nil {
		log.Printf("Failed to update episode link: %v", err)
	}
}

// GetSeries retrieves a series by ID. Returns ErrNotFound if not found.
func (s *MetadataService) GetSeries(ctx context.Context, id int64) (*model.Series, error) {
	series, err := s.seriesRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return series, nil
}
