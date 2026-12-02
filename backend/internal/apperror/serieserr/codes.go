// Package serieserr holds the SERIES:1xxxx error codes: series, seasons and
// episodes.
package serieserr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no series with that ID, or the user may not see it.
func NotFound() apperror.AppError {
	return apperror.NotFound("SERIES:10001", "Series not found")
}

// SeasonNotFound — 10002 404.
func SeasonNotFound() apperror.AppError {
	return apperror.NotFound("SERIES:10002", "Season not found")
}

// EpisodeNotFound — 10003 404.
func EpisodeNotFound() apperror.AppError {
	return apperror.NotFound("SERIES:10003", "Episode not found")
}
