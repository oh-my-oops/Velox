// Package downloaderr holds the DOWNLOAD:1xxxx error codes: copying cloud
// media to local storage and removing those copies.
package downloaderr

import "github.com/oh-my-oops/velox/internal/apperror"

// AlreadyLocal — 10001 500: the media's primary file is already local, so
// there is nothing to download.
func AlreadyLocal() apperror.AppError {
	return apperror.Internal("DOWNLOAD:10001", "This media is already stored locally")
}

// NotDownloaded — 10002 500: the media has no downloaded copy to delete.
func NotDownloaded() apperror.AppError {
	return apperror.Internal("DOWNLOAD:10002", "No downloaded copy to delete")
}
