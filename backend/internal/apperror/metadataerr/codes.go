// Package metadataerr holds the METADATA:1xxxx error codes: identifying and
// refreshing metadata from TMDb and AniList, and custom poster/backdrop images.
package metadataerr

import "github.com/oh-my-oops/velox/internal/apperror"

// TMDbNotConfigured — 10001 500: identify needs TMDb, and no TMDb API key is set.
func TMDbNotConfigured() apperror.AppError {
	return apperror.Internal("METADATA:10001", "TMDb is not configured")
}

// ProviderUnavailable — 10002 500: TMDb or AniList failed or could not be reached.
func ProviderUnavailable() apperror.AppError {
	return apperror.Internal("METADATA:10002", "Could not get metadata from the provider. Try again later.")
}

// ImageTooLarge — 10003 400: the uploaded image is over 10 MB.
func ImageTooLarge() apperror.AppError {
	return apperror.BadRequest("METADATA:10003", "Image is too large (max 10 MB)")
}

// InvalidImage — 10004 400: the uploaded file is not a JPEG, PNG or WebP image.
func InvalidImage() apperror.AppError {
	return apperror.BadRequest("METADATA:10004", "The file must be a JPEG, PNG or WebP image")
}

// ImageNotFound — 10005 404: no uploaded image with that name.
func ImageNotFound() apperror.AppError {
	return apperror.NotFound("METADATA:10005", "Image not found")
}
