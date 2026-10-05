// Package subtitleerr holds the SUBTITLE:1xxxx error codes.
package subtitleerr

import "github.com/thawng/velox/internal/apperror"

// NotFound — 10001 404: no subtitle with that ID, or the user may not see it.
func NotFound() apperror.AppError {
	return apperror.NotFound("SUBTITLE:10001", "Subtitle not found")
}
