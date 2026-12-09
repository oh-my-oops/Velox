// Package subtitleerr holds the SUBTITLE:1xxxx error codes: subtitles, their
// files, user uploads, provider downloads and translations.
package subtitleerr

import (
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
)

// NotFound — 10001 404: no subtitle with that ID, or the user may not see it.
func NotFound() apperror.AppError {
	return apperror.NotFound("SUBTITLE:10001", "Subtitle not found")
}

// DeleteForbidden — 10002 403: the user can see the subtitle (a system or
// shared one) but only an admin or its owner may delete it.
func DeleteForbidden() apperror.AppError {
	return apperror.Forbidden("SUBTITLE:10002", "Only an admin can delete this subtitle")
}

// ContentNotFound — 10003 404: the subtitle's file is gone or could not be
// extracted.
func ContentNotFound() apperror.AppError {
	return apperror.NotFound("SUBTITLE:10003", "Subtitle content not found")
}

// TooLarge — 10004 413: the uploaded file is over the 2 MB cap.
func TooLarge() apperror.AppError {
	return apperror.New("SUBTITLE:10004", http.StatusRequestEntityTooLarge, "File too large (max 2 MB)")
}

// BadExtension — 10005 400: the uploaded file is not .srt or .vtt.
func BadExtension() apperror.AppError {
	return apperror.BadRequest("SUBTITLE:10005", "Only .srt and .vtt files are supported")
}

// NotText — 10006 400: the uploaded file is empty, binary, HTML or has no cue.
func NotText() apperror.AppError {
	return apperror.BadRequest("SUBTITLE:10006", "This file does not look like a subtitle")
}

// BadEncoding — 10007 400: the uploaded file is not UTF-8 and no legacy code
// page decodes it.
func BadEncoding() apperror.AppError {
	return apperror.BadRequest("SUBTITLE:10007", "Could not read the text encoding — please re-save the file as UTF-8")
}

// QuotaExceeded — 10008 429: the user already uploaded 5 subtitles for this
// media file.
func QuotaExceeded() apperror.AppError {
	return apperror.New("SUBTITLE:10008", http.StatusTooManyRequests, "Upload limit reached for this title (max 5 per user)")
}

// DownloadFailed — 10009 500: the subtitle provider failed to hand over the
// subtitle; another result or a retry may work.
func DownloadFailed() apperror.AppError {
	return apperror.Internal("SUBTITLE:10009", "Subtitle download failed")
}

// NoMatch — 10010 404: auto-download found no subtitle it could download in
// any of the user's languages.
func NoMatch() apperror.AppError {
	return apperror.NotFound("SUBTITLE:10010", "No matching subtitles found")
}

// SameLanguage — 10011 500: the translation target is the subtitle's own
// language.
func SameLanguage() apperror.AppError {
	return apperror.Internal("SUBTITLE:10011", "The subtitle is already in that language")
}

// TranslationFailed — 10012 500: every configured translator (AI, DeepL,
// Google) failed.
func TranslationFailed() apperror.AppError {
	return apperror.Internal("SUBTITLE:10012", "Subtitle translation failed")
}

// ImageBased — 10013 422: the subtitle is a picture (PGS, VobSub, DVB), so it
// has no text to translate.
func ImageBased() apperror.AppError {
	return apperror.UnprocessableEntity("SUBTITLE:10013", "Image-based subtitles cannot be translated")
}
