package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/pkg/bsplayer"
	"github.com/oh-my-oops/velox/pkg/opensubs"
	"github.com/oh-my-oops/velox/pkg/opensubslegacy"
	"github.com/oh-my-oops/velox/pkg/podnapisi"
	"github.com/oh-my-oops/velox/pkg/subprovider"
	"github.com/oh-my-oops/velox/pkg/subscene"
)

// SubtitleSearchService orchestrates subtitle search across external providers.
type SubtitleSearchService struct {
	mediaRepo       *repository.MediaRepo
	mfRepo          *repository.MediaFileRepo
	subtitleRepo    *repository.SubtitleRepo
	settingsRepo    *repository.AppSettingsRepo
	prefsRepo       *repository.UserPreferencesRepo
	episodeRepo     *repository.EpisodeRepo
	seasonRepo      *repository.SeasonRepo
	seriesRepo      *repository.SeriesRepo
	downloadDir     string // e.g. ~/.velox/subtitles/downloaded
	builtinSubdlKey string // VELOX_SUBDL_API_KEY from env (optional)
	notificationSvc *NotificationService
}

// NewSubtitleSearchService creates a new subtitle search service.
func NewSubtitleSearchService(
	mediaRepo *repository.MediaRepo,
	mfRepo *repository.MediaFileRepo,
	subtitleRepo *repository.SubtitleRepo,
	settingsRepo *repository.AppSettingsRepo,
	prefsRepo *repository.UserPreferencesRepo,
	episodeRepo *repository.EpisodeRepo,
	seasonRepo *repository.SeasonRepo,
	seriesRepo *repository.SeriesRepo,
	downloadDir string,
) *SubtitleSearchService {
	return &SubtitleSearchService{
		mediaRepo:    mediaRepo,
		mfRepo:       mfRepo,
		subtitleRepo: subtitleRepo,
		settingsRepo: settingsRepo,
		prefsRepo:    prefsRepo,
		episodeRepo:  episodeRepo,
		seasonRepo:   seasonRepo,
		seriesRepo:   seriesRepo,
		downloadDir:  downloadDir,
	}
}

// SetBuiltinSubdlKey sets the built-in Subdl API key from env (optional).
// This allows open-source distributions to provide a default key.
func (s *SubtitleSearchService) SetBuiltinSubdlKey(key string) {
	s.builtinSubdlKey = key
}

// SetNotificationService sets the optional notification service for subtitle events.
func (s *SubtitleSearchService) SetNotificationService(svc *NotificationService) {
	s.notificationSvc = svc
}

// episodeInfo holds series-level metadata resolved from an episode media item.
type episodeInfo struct {
	seriesTitle   string
	seriesTmdbID  int
	seriesImdbID  string
	seasonNumber  int
	episodeNumber int
}

// resolveEpisodeInfo looks up series-level metadata for an episode media item.
// Returns nil if the media is not an episode or lookup fails.
func (s *SubtitleSearchService) resolveEpisodeInfo(ctx context.Context, mediaID int64) *episodeInfo {
	ep, err := s.episodeRepo.GetByMediaID(ctx, mediaID)
	if err != nil {
		return nil
	}

	season, err := s.seasonRepo.GetByID(ctx, ep.SeasonID)
	if err != nil {
		return nil
	}

	series, err := s.seriesRepo.GetByID(ctx, ep.SeriesID)
	if err != nil {
		return nil
	}

	info := &episodeInfo{
		seriesTitle:   series.Title,
		seasonNumber:  season.SeasonNumber,
		episodeNumber: ep.EpisodeNumber,
	}
	if series.TmdbID != nil && *series.TmdbID > 0 {
		info.seriesTmdbID = int(*series.TmdbID)
	}
	if series.ImdbID != nil && *series.ImdbID != "" {
		info.seriesImdbID = *series.ImdbID
	}
	return info
}

// Search queries all providers for subtitles matching the given media and language.
// Uses the original video filename (without extension) as the search query — providers
// match best on release names which are closer to the filename than the parsed title.
// For episodes, resolves series-level tmdb_id and passes season/episode numbers.
// Search finds subtitles for a media item. userQuery is optional: when empty the
// query is derived from the media's own metadata, and when set it replaces both
// the query and every metadata-derived filter (see below).
func (s *SubtitleSearchService) Search(ctx context.Context, mediaID int64, lang, userQuery string) ([]subprovider.Result, error) {
	media, err := s.mediaRepo.GetByID(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("loading media %d: %w", mediaID, err)
	}

	// Prefer original video filename over parsed title for search accuracy
	query := media.Title
	mf, err := s.mfRepo.GetPrimaryByMediaID(ctx, mediaID)
	if err == nil && mf != nil {
		base := filepath.Base(mf.FilePath)
		query = strings.TrimSuffix(base, filepath.Ext(base))
	}

	// A typed query means our stored metadata is wrong or unwanted, so it must
	// also suppress the imdb/tmdb/season filters built from that same metadata:
	// every provider ranks an id match above free text, so leaving them in would
	// quietly return the same results no matter what the user typed.
	manual := strings.TrimSpace(userQuery) != ""
	if manual {
		query = strings.TrimSpace(userQuery)
	}

	// For episodes, resolve series-level metadata (series tmdb_id, season/episode numbers).
	// Left nil for manual queries, which also disables the exact-episode result filter.
	var epInfo *episodeInfo
	if media.MediaType == "episode" && !manual {
		epInfo = s.resolveEpisodeInfo(ctx, mediaID)
	}

	var results []subprovider.Result

	// OpenSubtitles — use REST v2 if user configured API key, otherwise use legacy API (no key needed)
	osClient, osErr := s.buildOpenSubsClient(ctx)
	if osErr == nil && osClient != nil {
		// REST v2 (user has configured API key + credentials)
		osParams := opensubs.SearchParams{Query: query, Language: lang}
		if !manual {
			if media.ImdbID != nil && *media.ImdbID != "" {
				osParams.ImdbID = *media.ImdbID
			}
			if media.TmdbID != nil && *media.TmdbID > 0 {
				osParams.TmdbID = int(*media.TmdbID)
			}
			if year := extractYear(media.ReleaseDate); year > 0 {
				osParams.Year = year
			}
		}
		osResults, searchErr := osClient.Search(ctx, osParams)
		if searchErr != nil {
			log.Printf("opensubtitles v2 search error: %v", searchErr)
		} else {
			results = append(results, osResults...)
		}
	} else if !manual {
		// Legacy API (no key needed, search by IMDB ID). It has no free-text
		// parameter at all, so a manual query cannot be honored here.
		imdbID := ""
		if media.ImdbID != nil {
			imdbID = *media.ImdbID
		}
		if epInfo != nil && epInfo.seriesImdbID != "" {
			imdbID = epInfo.seriesImdbID
		}
		if imdbID != "" {
			legacyParams := opensubslegacy.SearchParams{
				ImdbID:   imdbID,
				Language: lang,
			}
			if epInfo != nil {
				legacyParams.SeasonNumber = epInfo.seasonNumber
				legacyParams.EpisodeNumber = epInfo.episodeNumber
			}
			legacyResults, legacyErr := opensubslegacy.New().Search(ctx, legacyParams)
			if legacyErr != nil {
				log.Printf("opensubtitles legacy search error: %v", legacyErr)
			} else {
				results = append(results, legacyResults...)
			}
		}
	}

	// Subdl (if configured)
	subdlClient, err := s.buildSubdlClient(ctx)
	if err != nil {
		log.Printf("subdl not configured: %v", err)
	} else {
		log.Printf("subdl client ready (key present)")
	}
	if subdlClient != nil {
		sdParams := buildSubdlSearchParams(media, epInfo, lang, "")
		if manual {
			sdParams.FilmName = query
			sdParams.ImdbID = ""
			sdParams.TmdbID = 0
			sdParams.Year = 0
		}
		sdResults, sdErr := subdlClient.Search(ctx, sdParams)
		if sdErr != nil {
			log.Printf("subdl search error: %v", sdErr)
		}
		if !manual && len(sdResults) == 0 && shouldFallbackToSubdlFileNameSearch(media, epInfo) {
			fallbackParams := buildSubdlSearchParams(media, epInfo, lang, query)
			fallbackResults, fallbackErr := subdlClient.Search(ctx, fallbackParams)
			if fallbackErr != nil {
				log.Printf("subdl fallback search error: %v", fallbackErr)
			} else {
				sdResults = fallbackResults
			}
		}
		if len(sdResults) > 0 {
			results = append(results, sdResults...)
		}
	}

	// Podnapisi (no API key needed)
	podClient := podnapisi.New()
	podParams := podnapisi.SearchParams{
		Keywords: query,
		Language: lang,
	}
	if year := extractYear(media.ReleaseDate); year > 0 && !manual {
		podParams.Year = year
	}
	if epInfo != nil {
		podParams.Season = epInfo.seasonNumber
		podParams.Episode = epInfo.episodeNumber
		podParams.Keywords = epInfo.seriesTitle
	}
	podResults, err := podClient.Search(ctx, podParams)
	if err != nil {
		log.Printf("podnapisi search error: %v", err)
	} else {
		results = append(results, podResults...)
	}

	// BSPlayer (no API key needed, searches by IMDB ID — no free-text parameter,
	// so it sits out manual queries for the same reason as the legacy API)
	if !manual && media.ImdbID != nil && *media.ImdbID != "" {
		bsClient := bsplayer.New()
		bsParams := bsplayer.SearchParams{
			ImdbID:   *media.ImdbID,
			Language: lang,
		}
		if epInfo != nil && epInfo.seriesImdbID != "" {
			bsParams.ImdbID = epInfo.seriesImdbID
		}
		if mf != nil {
			bsParams.FileSize = mf.FileSize
		}
		bsResults, err := bsClient.Search(ctx, bsParams)
		if err != nil {
			log.Printf("bsplayer search error: %v", err)
		} else {
			results = append(results, bsResults...)
		}
	}

	if results == nil {
		results = []subprovider.Result{}
	}
	results = filterAndRankSubtitleSearchResults(results, epInfo, query)
	return results, nil
}

// Download fetches a subtitle from the given provider and saves it to disk + DB.
// If language is non-empty, it is stored on the subtitle record.
// A provider that fails to hand the subtitle over gives subtitleerr.DownloadFailed.
func (s *SubtitleSearchService) Download(ctx context.Context, mediaID int64, provider, externalID, language string) (*model.Subtitle, error) {
	// Get primary file for this media
	mf, err := s.mfRepo.GetPrimaryByMediaID(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("getting primary file for media %d: %w", mediaID, err)
	}

	var data []byte
	var filename string

	switch provider {
	case "opensubtitles":
		// Try REST v2 first (if configured), fall back to legacy API
		osClient, osErr := s.buildOpenSubsClient(ctx)
		if osErr == nil && osClient != nil {
			data, filename, err = osClient.Download(ctx, externalID)
		} else {
			data, filename, err = opensubslegacy.New().Download(ctx, externalID)
		}
		if err != nil {
			return nil, fmt.Errorf("downloading from opensubtitles: %w: %w", subtitleerr.DownloadFailed(), err)
		}

	case "subdl":
		sdClient, sdErr := s.buildSubdlClient(ctx)
		if sdErr != nil {
			return nil, fmt.Errorf("subdl not configured: %w: %w", subtitleerr.DownloadFailed(), sdErr)
		}
		data, filename, err = sdClient.Download(ctx, externalID)
		if err != nil {
			return nil, fmt.Errorf("downloading from subdl: %w: %w", subtitleerr.DownloadFailed(), err)
		}

	case "podnapisi":
		podClient := podnapisi.New()
		data, filename, err = podClient.Download(ctx, externalID)
		if err != nil {
			return nil, fmt.Errorf("downloading from podnapisi: %w: %w", subtitleerr.DownloadFailed(), err)
		}

	case "bsplayer":
		bsClient := bsplayer.New()
		data, filename, err = bsClient.Download(ctx, externalID)
		if err != nil {
			return nil, fmt.Errorf("downloading from bsplayer: %w: %w", subtitleerr.DownloadFailed(), err)
		}

	case "subscene":
		scScraper := subscene.New()
		data, filename, err = scScraper.Download(ctx, externalID)
		if err != nil {
			return nil, fmt.Errorf("downloading from subscene: %w: %w", subtitleerr.DownloadFailed(), err)
		}

	default:
		return nil, apperror.Validation("provider", "unknown provider")
	}

	// Determine format from filename
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		ext = ".srt"
	}
	codec := strings.TrimPrefix(ext, ".")

	// Save file to disk
	dir := filepath.Join(s.downloadDir, strconv.FormatInt(mediaID, 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating download dir: %w", err)
	}

	// Sanitize externalID for use as filename (may contain slashes or .zip suffix)
	safeID := strings.ReplaceAll(externalID, "/", "_")
	safeID = strings.TrimSuffix(safeID, ".zip")
	saveName := fmt.Sprintf("%s_%s%s", provider, safeID, ext)
	savePath := filepath.Join(dir, saveName)
	if err := os.WriteFile(savePath, data, 0644); err != nil {
		return nil, fmt.Errorf("writing subtitle file: %w", err)
	}

	// Create DB record
	sub := &model.Subtitle{
		MediaFileID: mf.ID,
		Language:    language,
		Codec:       codec,
		Title:       subtitleTitle(language, provider),
		IsEmbedded:  false,
		StreamIndex: -1,
		FilePath:    savePath,
		IsForced:    false,
		IsDefault:   false,
		IsSDH:       false,
	}

	if err := s.subtitleRepo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("creating subtitle record: %w", err)
	}

	return sub, nil
}

// AutoDownloadBestMatch searches for subtitles matching the given language and
// downloads the highest-ranked result for an explicit user request.
func (s *SubtitleSearchService) AutoDownloadBestMatch(ctx context.Context, mediaID int64, language string) (*model.Subtitle, error) {
	// First search for available subtitles
	results, err := s.Search(ctx, mediaID, language, "")
	if err != nil {
		return nil, fmt.Errorf("searching subtitles: %w", err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no %s subtitles found for media %d: %w", language, mediaID, subtitleerr.NoMatch())
	}

	// Results are already ranked, so taking the first one yields the best match
	bestMatch := results[0]

	// Download the best match
	sub, err := s.Download(ctx, mediaID, bestMatch.Provider, bestMatch.ExternalID, language)
	if err != nil {
		return nil, fmt.Errorf("downloading best subtitle (provider: %s, external_id: %s): %w", bestMatch.Provider, bestMatch.ExternalID, err)
	}

	return sub, nil
}

// AutoDownloadForLanguages searches and downloads the best match for each requested language.
func (s *SubtitleSearchService) AutoDownloadForLanguages(ctx context.Context, mediaID int64, languages []string) ([]*model.Subtitle, error) {
	var downloaded []*model.Subtitle
	var firstErr error

	for _, lang := range languages {
		lang = strings.TrimSpace(lang)
		if lang == "" {
			continue
		}
		sub, err := s.AutoDownloadBestMatch(ctx, mediaID, lang)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			log.Printf("failed to auto download %s for media %d: %v", lang, mediaID, err)
		} else {
			downloaded = append(downloaded, sub)
		}
	}

	if len(downloaded) == 0 && firstErr != nil {
		return nil, firstErr
	}

	return downloaded, nil
}

// AutoDownloadForUser uses the user's configured subtitle preferences to download subtitles.
func (s *SubtitleSearchService) AutoDownloadForUser(ctx context.Context, mediaID int64, userID int64) ([]*model.Subtitle, error) {
	prefs, err := s.prefsRepo.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting preferences: %w", err)
	}

	var langs []string
	if prefs.SubtitleLanguage != "" {
		langs = strings.Split(prefs.SubtitleLanguage, ",")
	}
	if len(langs) == 0 {
		langs = []string{"vi", "en"} // Default to common if nothing configured
	}

	return s.AutoDownloadForLanguages(ctx, mediaID, langs)
}
