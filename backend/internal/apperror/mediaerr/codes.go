// Package mediaerr holds the MEDIA:1xxxx error codes: movies, episodes and
// their media files.
package mediaerr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no media with that ID, or the user may not see it.
func NotFound() apperror.AppError {
	return apperror.NotFound("MEDIA:10001", "Media not found")
}

// FileNotFound — 10002 404: no media file with that ID.
func FileNotFound() apperror.AppError {
	return apperror.NotFound("MEDIA:10002", "Media file not found")
}

// NoFiles — 10003 404: the media has no file to play.
func NoFiles() apperror.AppError {
	return apperror.NotFound("MEDIA:10003", "No media files found")
}
