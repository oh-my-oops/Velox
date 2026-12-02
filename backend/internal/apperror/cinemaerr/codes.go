// Package cinemaerr holds the CINEMA:1xxxx error codes: cinema mode and its
// intro video.
package cinemaerr

import "github.com/oh-my-oops/velox/internal/apperror"

// IntroNotFound — 10001 404: no cinema intro has been uploaded.
func IntroNotFound() apperror.AppError {
	return apperror.NotFound("CINEMA:10001", "No cinema intro has been uploaded")
}

// IntroTooLarge — 10002 400: the uploaded intro video is over 100 MB.
func IntroTooLarge() apperror.AppError {
	return apperror.BadRequest("CINEMA:10002", "Intro video is too large (max 100 MB)")
}
