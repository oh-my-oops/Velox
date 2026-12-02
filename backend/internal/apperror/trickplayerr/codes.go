// Package trickplayerr holds the TRICKPLAY:1xxxx error codes: the seek-bar
// preview thumbnails.
package trickplayerr

import "github.com/oh-my-oops/velox/internal/apperror"

// Disabled — 10001 404: trickplay is turned off on this server.
func Disabled() apperror.AppError {
	return apperror.NotFound("TRICKPLAY:10001", "Trickplay is not enabled")
}

// CloudUnsupported — 10002 404: thumbnails can't be made for media stored in
// the cloud.
func CloudUnsupported() apperror.AppError {
	return apperror.NotFound("TRICKPLAY:10002", "Trickplay is not available for cloud media")
}

// SpriteNotFound — 10003 404: no thumbnail sheet with that name for the media.
func SpriteNotFound() apperror.AppError {
	return apperror.NotFound("TRICKPLAY:10003", "Thumbnail sheet not found")
}
