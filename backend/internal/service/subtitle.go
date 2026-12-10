package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/scanner"
	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
	"github.com/oh-my-oops/velox/pkg/ffprobe"
	subtitlepkg "github.com/oh-my-oops/velox/pkg/subtitle"
	"github.com/oh-my-oops/velox/pkg/translate"
)

// SubtitleService handles subtitle business logic
type SubtitleService struct {
	db            *sql.DB
	subtitleRepo  *repository.SubtitleRepo
	mediaFileRepo *repository.MediaFileRepo
	mediaRepo     *repository.MediaRepo
	genreRepo     *repository.GenreRepo
	settingsRepo  *repository.AppSettingsRepo
	subtitleCache string

	cloudResolver func(context.Context, int64, *model.MediaFile) (string, error)
}

func NewSubtitleService(
	db *sql.DB,
	subtitleRepo *repository.SubtitleRepo,
	mediaFileRepo *repository.MediaFileRepo,
	mediaRepo *repository.MediaRepo,
	genreRepo *repository.GenreRepo,
) *SubtitleService {
	return &SubtitleService{
		db:            db,
		subtitleRepo:  subtitleRepo,
		mediaFileRepo: mediaFileRepo,
		mediaRepo:     mediaRepo,
		genreRepo:     genreRepo,
	}
}

// SetSettingsRepo configures app settings access used by subtitle translation.
func (s *SubtitleService) SetSettingsRepo(settingsRepo *repository.AppSettingsRepo) {
	s.settingsRepo = settingsRepo
}

// SetCacheDir configures the subtitle extraction/translation cache directory.
func (s *SubtitleService) SetCacheDir(subtitleCache string) {
	s.subtitleCache = subtitleCache
}

// SetCloudResolver injects a function that translates cloud native paths into HTTP URLs.
func (s *SubtitleService) SetCloudResolver(resolver func(context.Context, int64, *model.MediaFile) (string, error)) {
	s.cloudResolver = resolver
}

// resolveFilePath returns the effective file path for FFmpeg, resolving cloud paths to HTTP URLs.
func (s *SubtitleService) resolveFilePath(ctx context.Context, mf *model.MediaFile) (string, error) {
	if s.cloudResolver == nil || !scanner.IsCloudPath(mf.FilePath) {
		return mf.FilePath, nil
	}
	return s.cloudResolver(ctx, mf.MediaID, mf)
}

// ListByMediaFile returns the subtitles for a media file that the requesting
// user is allowed to see: public subtitles plus their own uploads. Admins see
// every upload.
//
// The userID/isAdmin parameters are deliberately required rather than optional:
// this is one of the three places private uploads could leak, and making the
// signature explicit forces every call site to state who is asking.
func (s *SubtitleService) ListByMediaFile(ctx context.Context, mediaFileID, userID int64) ([]model.Subtitle, error) {
	subtitles, err := s.subtitleRepo.ListByMediaFileID(ctx, mediaFileID, userID)
	if err != nil {
		return nil, err
	}
	subtitles = filterMalformedExternalSubtitles(subtitles)
	if s.mediaFileRepo == nil || len(subtitles) < 2 {
		return subtitles, nil
	}

	mediaFile, err := s.mediaFileRepo.GetByID(ctx, mediaFileID)
	if err != nil {
		return subtitles, nil
	}
	return rankSubtitlesForMediaFile(subtitles, mediaFile), nil
}

// Get returns a subtitle by ID
func (s *SubtitleService) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	sub, err := s.subtitleRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return sub, nil
}

// Create creates a new subtitle
func (s *SubtitleService) Create(ctx context.Context, subtitle *model.Subtitle) error {
	return s.subtitleRepo.Create(ctx, subtitle)
}

// Update updates a subtitle
func (s *SubtitleService) Update(ctx context.Context, subtitle *model.Subtitle) error {
	return s.subtitleRepo.Update(ctx, subtitle)
}

// Delete removes a subtitle the caller is allowed to remove, along with its file
// if that file is one this service wrote.
//
// Permissions follow model.Subtitle.CanBeDeletedBy: anyone may delete their own
// upload; an admin may also delete system subtitles (embedded, scanner-discovered,
// provider-downloaded) and shared uploads, but never another user's private one.
func (s *SubtitleService) Delete(ctx context.Context, id, userID int64, isAdmin bool) error {
	sub, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	switch {
	case sub.CanBeDeletedBy(userID, isAdmin):
		// Allowed: their own upload, or a system or shared subtitle for an admin.
	case sub.IsSystemOwned() || sub.IsShared:
		// Visible but not theirs to remove.
		return ErrForbidden
	default:
		// Someone else's private upload: report it as missing rather than
		// confirming that a subtitle exists at this ID.
		return ErrNotFound
	}

	// Row first: if this fails the file is still referenced and nothing is lost.
	if err := s.subtitleRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("deleting subtitle %d: %w", id, err)
	}

	if err := s.removeUploadedFile(sub); err != nil {
		// The row is already gone, so the subtitle is functionally deleted.
		// Log and continue rather than reporting a failure the caller cannot act on.
		slog.Warn("failed to remove subtitle file after deleting record",
			"subtitle_id", id, "path", sub.FilePath, "error", err)
	}
	return nil
}

// removeUploadedFile deletes the backing file, but only when it lives inside the
// upload directory.
//
// This is the guard that keeps a subtitle row whose file_path points at a real
// library file — a sidecar .srt next to the video, for instance — from taking
// that file with it. Only paths this service created are ever removed.
func (s *SubtitleService) removeUploadedFile(sub *model.Subtitle) error {
	if sub.IsEmbedded || sub.FilePath == "" || s.subtitleCache == "" {
		return nil
	}

	root, err := filepath.Abs(s.uploadDir())
	if err != nil {
		return err
	}
	path, err := filepath.Abs(sub.FilePath)
	if err != nil {
		return err
	}

	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	// Outside the upload root, or escaping it via "..": leave the file alone.
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// DeleteUploadsForUser removes the subtitle files belonging to a user. The rows
// themselves cascade away with the user record; this clears the disk so deleted
// accounts do not leave their uploads behind.
func (s *SubtitleService) DeleteUploadsForUser(ctx context.Context, userID int64) error {
	paths, err := s.subtitleRepo.ListUploadPathsByUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if err := s.removeUploadedFile(&model.Subtitle{FilePath: p}); err != nil {
			slog.Warn("failed to remove uploaded subtitle for deleted user",
				"user_id", userID, "path", p, "error", err)
		}
	}
	return nil
}

// SetDefault sets a subtitle as default (atomic: clear all defaults + set new default in one transaction)
func (s *SubtitleService) SetDefault(ctx context.Context, mediaFileID, subtitleID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Clear all defaults for this media file
	if _, err = tx.ExecContext(ctx, "UPDATE subtitles SET is_default = 0 WHERE media_file_id = ?", mediaFileID); err != nil {
		return fmt.Errorf("clearing default subtitles for media file %d: %w", mediaFileID, err)
	}

	// Set the new default
	res, err := tx.ExecContext(ctx, "UPDATE subtitles SET is_default = 1 WHERE id = ? AND media_file_id = ?", subtitleID, mediaFileID)
	if err != nil {
		return fmt.Errorf("setting default subtitle %d for media file %d: %w", subtitleID, mediaFileID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// ServeContent returns subtitle content as WebVTT-compatible bytes.
//
// A caller that is not allowed to see the subtitle gets ErrNotFound rather than
// a permission error: a distinct 403 would confirm that a subtitle exists at
// that ID, which is itself information about another user's uploads.
func (s *SubtitleService) ServeContent(ctx context.Context, subtitleID, userID int64) ([]byte, error) {
	sub, getErr := s.Get(ctx, subtitleID)
	if getErr != nil {
		return nil, getErr
	}

	if !sub.IsVisibleTo(userID) {
		return nil, ErrNotFound
	}

	if sub.IsEmbedded {
		if s.mediaFileRepo == nil {
			return nil, fmt.Errorf("media file repository not configured")
		}
		if s.subtitleCache == "" {
			return nil, fmt.Errorf("subtitle cache not configured")
		}

		mf, err := s.mediaFileRepo.GetByID(ctx, sub.MediaFileID)
		if err != nil {
			return nil, fmt.Errorf("looking up media file: %w", err)
		}

		inputPath, err := s.resolveFilePath(ctx, mf)
		if err != nil {
			return nil, fmt.Errorf("resolving cloud path for subtitle extraction: %w", err)
		}

		cacheDir := filepath.Join(s.subtitleCache, fmt.Sprintf("%d", sub.MediaFileID))
		vttPath, err := subtitlepkg.ExtractSubtitle(inputPath, sub.StreamIndex, cacheDir)
		if err != nil {
			return nil, fmt.Errorf("extracting subtitle: %w", err)
		}

		data, err := os.ReadFile(vttPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, ErrNotFound
			}
			return nil, fmt.Errorf("reading extracted subtitle: %w", err)
		}

		return data, nil
	}

	if sub.FilePath == "" {
		return nil, ErrNotFound
	}

	data, err := os.ReadFile(sub.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reading subtitle file: %w", err)
	}

	codec := strings.ToLower(sub.Codec)
	if codec == "subrip" || codec == "srt" {
		return subtitlepkg.SRTToVTT(data), nil
	}

	return data, nil
}

// Translate translates a subtitle on behalf of userID using configured provider
// settings.
//
// A caller who cannot see the source gets ErrNotFound, as with ServeContent:
// translating it would otherwise hand them a readable copy.
func (s *SubtitleService) Translate(ctx context.Context, subtitleID, userID int64, targetLang string) (*model.Subtitle, error) {
	source, err := s.Get(ctx, subtitleID)
	if err != nil {
		return nil, err
	}
	if !source.IsVisibleTo(userID) {
		return nil, ErrNotFound
	}
	return s.translate(ctx, subtitleID, targetLang)
}

// translate translates a subtitle using configured provider settings without
// checking who asked. Only background jobs call it directly, and they pick
// system subtitles as their source.
func (s *SubtitleService) translate(ctx context.Context, subtitleID int64, targetLang string) (*model.Subtitle, error) {
	deeplAPIKey := ""
	aiConfig := translate.AIConfig{}
	if s.settingsRepo != nil {
		vals, _ := s.settingsRepo.GetMulti(
			ctx,
			model.SettingDeepLAPIKey,
			model.SettingAITranslationProvider,
			model.SettingAITranslationAPIKey,
			model.SettingAITranslationBaseURL,
			model.SettingAITranslationModel,
		)
		deeplAPIKey = vals[model.SettingDeepLAPIKey]
		aiConfig = translate.AIConfig{
			Provider: translate.AIProvider(vals[model.SettingAITranslationProvider]),
			APIKey:   vals[model.SettingAITranslationAPIKey],
			BaseURL:  vals[model.SettingAITranslationBaseURL],
			Model:    vals[model.SettingAITranslationModel],
		}
	}

	return s.TranslateSubtitle(ctx, subtitleID, targetLang, aiConfig, deeplAPIKey, s.subtitleCache)
}

// TranslateSubtitle translates a subtitle file to the target language.
// Uses the configured AI provider first, then DeepL, then Google Translate fallback.
// Returns the newly created subtitle record.
func (s *SubtitleService) TranslateSubtitle(
	ctx context.Context,
	subtitleID int64,
	targetLang string,
	aiConfig translate.AIConfig,
	deeplAPIKey,
	subtitleDir string,
) (*model.Subtitle, error) {
	// Get source subtitle
	source, err := s.Get(ctx, subtitleID)
	if err != nil {
		return nil, fmt.Errorf("getting source subtitle: %w", err)
	}

	if normalizeSubtitleLanguage(source.Language) == normalizeSubtitleLanguage(targetLang) {
		return nil, subtitleerr.SameLanguage()
	}
	if ffprobe.IsImageBasedSubtitle(source.Codec) {
		return nil, subtitleerr.ImageBased()
	}

	// Read source file content — extract embedded subs via FFmpeg if needed
	var content string
	if source.FilePath != "" && !source.IsEmbedded {
		content, err = readExternalAsSRT(source)
		if err != nil {
			return nil, err
		}
	} else if source.IsEmbedded {
		// Extract embedded subtitle to a temp SRT file
		content, err = s.extractEmbeddedSRT(ctx, source, subtitleDir)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("subtitle has no file path")
	}

	aiConfig.Context = s.buildAITranslationContext(ctx, source.MediaFileID)

	// Choose translator: AI provider first, then DeepL, then Google.
	var translator translate.Translator
	if aiConfig.Provider != "" {
		translator, err = translate.NewAI(aiConfig)
		if err != nil {
			return nil, fmt.Errorf("configuring ai translator: %w", err)
		}
	} else if deeplAPIKey != "" {
		translator = translate.NewDeepL(deeplAPIKey)
	} else {
		translator = translate.NewGoogle()
	}

	slog.Info("translating subtitle",
		"subtitle_id", subtitleID,
		"from", source.Language,
		"to", targetLang,
		"translator", translator.Name(),
		"cues", len(translate.ParseSRT(content)),
	)

	// Translate
	translated, err := translate.TranslateSRT(ctx, translator, content, targetLang)
	if err != nil {
		switch {
		case aiConfig.Provider != "":
			slog.Warn("ai subtitle translation failed", "provider", aiConfig.Provider, "error", err)
			if deeplAPIKey != "" {
				translator = translate.NewDeepL(deeplAPIKey)
				slog.Warn("falling back to deepl after ai failure", "error", err)
				translated, err = translate.TranslateSRT(ctx, translator, content, targetLang)
				if err == nil {
					break
				}
				slog.Warn("deepl fallback failed after ai failure", "error", err)
			}
			translator = translate.NewGoogle()
			slog.Warn("falling back to google after ai failure", "error", err)
			translated, err = translate.TranslateSRT(ctx, translator, content, targetLang)
			if err != nil {
				return nil, fmt.Errorf("translation failed after ai fallback: %w: %w", subtitleerr.TranslationFailed(), err)
			}
		case deeplAPIKey != "":
			slog.Warn("deepl translation failed, falling back to google", "error", err)
			translator = translate.NewGoogle()
			translated, err = translate.TranslateSRT(ctx, translator, content, targetLang)
			if err != nil {
				return nil, fmt.Errorf("translation failed: %w: %w", subtitleerr.TranslationFailed(), err)
			}
		default:
			return nil, fmt.Errorf("translation failed: %w: %w", subtitleerr.TranslationFailed(), err)
		}
	}

	// Save translated file
	dir := filepath.Join(subtitleDir, strconv.FormatInt(source.MediaFileID, 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating subtitle dir: %w", err)
	}

	langNames := map[string]string{
		"en": "English", "vi": "Vietnamese", "fr": "French", "de": "German",
		"es": "Spanish", "pt": "Portuguese", "it": "Italian", "nl": "Dutch",
		"ja": "Japanese", "ko": "Korean", "zh": "Chinese", "ar": "Arabic",
		"ru": "Russian", "th": "Thai", "pl": "Polish", "tr": "Turkish",
	}
	langName := langNames[targetLang]
	if langName == "" {
		langName = strings.ToUpper(targetLang)
	}

	savePath := filepath.Join(dir, fmt.Sprintf("translated_%s_%d.srt", targetLang, subtitleID))

	// Delete existing translated subtitle with same file path if it exists
	if existing, err := s.subtitleRepo.FindByMediaFileIDAndFilePath(ctx, source.MediaFileID, savePath); err == nil {
		slog.Info("deleting existing translated subtitle before re-translating",
			"existing_subtitle_id", existing.ID,
			"media_file_id", source.MediaFileID,
			"file_path", savePath,
		)
		if err := s.subtitleRepo.Delete(ctx, existing.ID); err != nil {
			slog.Warn("failed to delete existing subtitle, will overwrite", "error", err)
		}
		// Also remove the old file
		if _, err := os.Stat(savePath); err == nil {
			os.Remove(savePath)
		}
	}

	if err := os.WriteFile(savePath, []byte(translated), 0644); err != nil {
		return nil, fmt.Errorf("saving translated subtitle: %w", err)
	}

	// Create DB record. The translation takes the source's ownership so it is
	// visible to exactly who can see the source: a private upload's translation
	// stays private to its owner, a shared one stays shared.
	title := fmt.Sprintf("%s (%s auto)", langName, translator.Name())
	sub := &model.Subtitle{
		MediaFileID: source.MediaFileID,
		Language:    targetLang,
		Codec:       "srt",
		Title:       title,
		IsEmbedded:  false,
		StreamIndex: -1,
		FilePath:    savePath,
		UploadedBy:  source.UploadedBy,
		IsShared:    source.IsShared,
	}
	if err := s.subtitleRepo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("saving subtitle record: %w", err)
	}

	slog.Info("subtitle translated",
		"subtitle_id", sub.ID,
		"from", source.Language,
		"to", targetLang,
		"translator", translator.Name(),
		"file", savePath,
	)

	return sub, nil
}

// readExternalAsSRT returns an external subtitle file as SRT text. The
// translator only parses SRT, so ASS, SSA and WebVTT files go through FFmpeg.
// Files the scanner found next to a video have no codec; their extension tells.
func readExternalAsSRT(source *model.Subtitle) (string, error) {
	codec := strings.ToLower(source.Codec)
	if codec == "" {
		codec = strings.TrimPrefix(strings.ToLower(filepath.Ext(source.FilePath)), ".")
	}
	switch codec {
	case "subrip", "srt":
		data, err := os.ReadFile(source.FilePath)
		if err != nil {
			return "", fmt.Errorf("reading subtitle file: %w", err)
		}
		return string(data), nil
	}
	out, err := exec.Command(ffmpegbin.FFmpeg(), "-v", "error",
		"-i", source.FilePath,
		"-c:s", "srt", "-f", "srt", "-",
	).Output()
	if err != nil {
		return "", fmt.Errorf("converting %s subtitle to srt: %w", source.Codec, err)
	}
	return string(out), nil
}

// extractEmbeddedSRT extracts an embedded subtitle stream to an SRT file under
// subtitleDir via FFmpeg and returns its content.
func (s *SubtitleService) extractEmbeddedSRT(ctx context.Context, source *model.Subtitle, subtitleDir string) (string, error) {
	mf, err := s.mediaFileRepo.GetByID(ctx, source.MediaFileID)
	if err != nil {
		return "", fmt.Errorf("getting media file for extraction: %w", err)
	}
	inputPath, err := s.resolveFilePath(ctx, mf)
	if err != nil {
		return "", fmt.Errorf("resolving cloud path for subtitle translation: %w", err)
	}
	extractDir := filepath.Join(subtitleDir, strconv.FormatInt(source.MediaFileID, 10))
	if err = os.MkdirAll(extractDir, 0755); err != nil {
		return "", fmt.Errorf("creating extract dir: %w", err)
	}
	extractPath := filepath.Join(extractDir, fmt.Sprintf("extracted_%d.srt", source.StreamIndex))
	// CommandContext: for a cloud video FFmpeg downloads the whole file, so it
	// must stop when the caller gives up.
	cmd := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), "-y",
		"-i", inputPath,
		"-map", fmt.Sprintf("0:%d", source.StreamIndex),
		"-c:s", "srt",
		extractPath,
	)
	if err = cmd.Run(); err != nil {
		return "", fmt.Errorf("extracting embedded subtitle: %w", err)
	}
	data, err := os.ReadFile(extractPath)
	if err != nil {
		return "", fmt.Errorf("reading extracted subtitle: %w", err)
	}
	return string(data), nil
}

func (s *SubtitleService) buildAITranslationContext(ctx context.Context, mediaFileID int64) *translate.AIContext {
	if s.mediaFileRepo == nil || s.mediaRepo == nil {
		return nil
	}

	mediaFile, err := s.mediaFileRepo.GetByID(ctx, mediaFileID)
	if err != nil {
		return nil
	}

	media, err := s.mediaRepo.GetByID(ctx, mediaFile.MediaID)
	if err != nil {
		return nil
	}

	context := &translate.AIContext{
		Title:     media.Title,
		MediaType: media.MediaType,
		Overview:  media.Overview,
		Tagline:   media.Tagline,
	}

	if s.genreRepo != nil {
		genres, err := s.genreRepo.ListByMediaID(ctx, media.ID)
		if err == nil {
			context.Genres = make([]string, 0, len(genres))
			for _, genre := range genres {
				if genre.Name != "" {
					context.Genres = append(context.Genres, genre.Name)
				}
			}
		}
	}

	if context.Title == "" && context.MediaType == "" && context.Overview == "" && context.Tagline == "" && len(context.Genres) == 0 {
		return nil
	}

	return context
}
