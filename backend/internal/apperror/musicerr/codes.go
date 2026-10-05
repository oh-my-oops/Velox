// Package musicerr holds the MUSIC:1xxxx error codes: albums, artists, tracks
// and playlists.
package musicerr

import "github.com/thawng/velox/internal/apperror"

// AlbumNotFound — 10001 404: no album with that ID, or the user may not see it.
func AlbumNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10001", "Album not found")
}

// ArtistNotFound — 10002 404.
func ArtistNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10002", "Artist not found")
}

// TrackNotFound — 10003 404.
func TrackNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10003", "Track not found")
}
