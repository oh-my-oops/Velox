// Package adminerr holds the ADMIN:1xxxx error codes: the admin dashboard,
// scheduled tasks and marker detection.
package adminerr

import (
	"net/http"

	"github.com/thawng/velox/internal/apperror"
)

// OphimUnavailable — 10001 501: the server runs without the Ophim scanner.
func OphimUnavailable() apperror.AppError {
	return apperror.New("ADMIN:10001", http.StatusNotImplemented, "Ophim sync is not available")
}

// TaskNotFound — 10002 404: no scheduled task with that name.
func TaskNotFound() apperror.AppError {
	return apperror.NotFound("ADMIN:10002", "Task not found")
}

// TaskRunning — 10003 404: the task is running already.
func TaskRunning() apperror.AppError {
	return apperror.NotFound("ADMIN:10003", "Task is already running")
}

// MarkerDetectionRunning — 10004 409: an intro/credits detection run is going
// on already.
func MarkerDetectionRunning() apperror.AppError {
	return apperror.Conflict("ADMIN:10004", "Marker detection is already running")
}
