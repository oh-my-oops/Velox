package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/scanner"
	"github.com/oh-my-oops/velox/pkg/ffprobe"
)

// AutoTranslateAll checks all media files and translates missing subtitles
// according to the admin configuration.
func (s *SubtitleService) AutoTranslateAll(ctx context.Context) error {
	if s.settingsRepo == nil || s.mediaFileRepo == nil {
		return fmt.Errorf("missing repositories for subtitle auto-translation")
	}

	// 1. Check if feature is enabled
	vals, err := s.settingsRepo.GetMulti(
		ctx,
		model.SettingAutoTranslateEnabled,
		model.SettingAutoTranslateLanguages,
	)
	if err != nil {
		return fmt.Errorf("failed to fetch auto-translate settings: %w", err)
	}

	enabled := vals[model.SettingAutoTranslateEnabled]
	if enabled != "true" && enabled != "1" {
		return nil // Not enabled
	}

	targetsStr := vals[model.SettingAutoTranslateLanguages]
	if targetsStr == "" {
		return nil // No languages configured
	}

	var targetLangs []string
	for _, l := range strings.Split(targetsStr, ",") {
		lang := strings.TrimSpace(l)
		if lang != "" {
			targetLangs = append(targetLangs, lang)
		}
	}

	if len(targetLangs) == 0 {
		return nil
	}

	slog.Info("running subtitle auto-translation", "targets", targetLangs)

	// 2. Iterate paginated over all media files
	limit := 100
	offset := 0
	count := 0
	translatedCount := 0
	// Translations that pull the source out of a cloud video wait until every
	// other file is done: they download the whole video.
	var cloudJobs []autoTranslateJob

	for {
		// Stop if context canceled
		if err := ctx.Err(); err != nil {
			slog.Info("auto-translation stopped by context", "processed", count)
			break
		}

		mediaFiles, err := s.mediaFileRepo.ListAllPaginated(ctx, limit, offset)
		if err != nil {
			return fmt.Errorf("listing media files: %w", err)
		}

		if len(mediaFiles) == 0 {
			break // Done
		}

		for _, mf := range mediaFiles {
			// Stop if context canceled
			if err := ctx.Err(); err != nil {
				break
			}

			count++
			if mf.LastVerifiedAt == nil {
				continue
			}

			// Get subtitles for media. Public only: a translation produced here
			// is visible to everyone, so it must never be derived from a user's
			// private upload.
			subs, err := s.subtitleRepo.ListSystemByMediaFileID(ctx, mf.ID)
			if err != nil || len(subs) == 0 {
				continue // If no subtitles exist at all -> skip it (can't translate logic)
			}
			// Skip broken downloads (an HTML page or an archive saved as .srt), as
			// the subtitle list does.
			subs = filterMalformedExternalSubtitles(subs)

			// Find what languages exist. Codes are normalized: the scanner stores
			// "eng"/"vie" while the setting holds "en"/"vi".
			existingLangs := make(map[string]bool)
			// Also find a good source subtitle (e.g. English, or just the first valid one)
			var sourceSub *model.Subtitle

			for _, sub := range subs {
				lang := normalizeSubtitleLanguage(sub.Language)
				existingLangs[lang] = true

				// Image-based subtitles (PGS, VobSub) have no text to translate.
				if ffprobe.IsImageBasedSubtitle(sub.Codec) {
					continue
				}
				// Prefer english as source if possible
				if sourceSub == nil {
					sourceSub = &sub // copy first sub
				} else if lang == "eng" && normalizeSubtitleLanguage(sourceSub.Language) != "eng" {
					englishSub := sub // local copy
					sourceSub = &englishSub
				}
			}

			if sourceSub == nil {
				continue
			}

			// Check missing targets
			for _, target := range targetLangs {
				target = strings.ToLower(target)
				if existingLangs[normalizeSubtitleLanguage(target)] {
					continue
				}
				job := autoTranslateJob{mediaFileID: mf.ID, source: *sourceSub, target: target}
				if sourceSub.IsEmbedded && scanner.IsCloudPath(mf.FilePath) {
					cloudJobs = append(cloudJobs, job)
					continue
				}
				if s.runAutoTranslateJob(ctx, job) {
					translatedCount++
				}
			}
		}

		offset += limit
	}

	// Each cloud job gets a time limit and a random turn, so a video too big to
	// download in time stops (FFmpeg is killed) without keeping the others from
	// their turn on later runs.
	rand.Shuffle(len(cloudJobs), func(i, j int) { cloudJobs[i], cloudJobs[j] = cloudJobs[j], cloudJobs[i] })
	for _, job := range cloudJobs {
		if ctx.Err() != nil {
			break
		}
		jobCtx, cancel := context.WithTimeout(ctx, autoTranslateCloudTimeout)
		if s.runAutoTranslateJob(jobCtx, job) {
			translatedCount++
		}
		cancel()
	}

	slog.Info("subtitle auto-translation finished", "scanned_files", count,
		"translated_subs", translatedCount, "cloud_jobs", len(cloudJobs))
	return nil
}

// autoTranslateCloudTimeout bounds one translation whose source is embedded in
// a cloud video: FFmpeg has to download the whole video to pull the subtitle out.
var autoTranslateCloudTimeout = 10 * time.Minute

type autoTranslateJob struct {
	mediaFileID int64
	source      model.Subtitle
	target      string
}

// runAutoTranslateJob translates job.source into job.target and reports
// whether it worked.
func (s *SubtitleService) runAutoTranslateJob(ctx context.Context, job autoTranslateJob) bool {
	slog.Info("auto-translate: translating missing subtitle",
		"media_file_id", job.mediaFileID,
		"source_lang", job.source.Language,
		"target", job.target,
	)
	if _, err := s.translate(ctx, job.source.ID, job.target); err != nil {
		slog.Warn("auto-translate: failed to translate",
			"subtitle_id", job.source.ID,
			"target", job.target,
			"error", err,
		)
		return false
	}
	return true
}
