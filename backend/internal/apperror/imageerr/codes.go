// Package imageerr holds the IMAGE:1xxxx error codes: images proxied from
// TMDb.
package imageerr

import (
	"net/http"

	"github.com/thawng/velox/internal/apperror"
)

// FetchFailed — 10001 502: TMDb couldn't be reached.
func FetchFailed() apperror.AppError {
	return apperror.New("IMAGE:10001", http.StatusBadGateway, "Failed to load image")
}

// Unavailable — 10002 (TMDb's status, usually 404): TMDb answered with an
// error instead of the image.
func Unavailable(status int) apperror.AppError {
	return apperror.New("IMAGE:10002", status, "Image not available")
}
