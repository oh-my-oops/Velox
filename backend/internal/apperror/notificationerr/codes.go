// Package notificationerr holds the NOTIFICATION:1xxxx error codes: a user's
// notifications.
package notificationerr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: none of the given notifications belong to the user.
func NotFound() apperror.AppError {
	return apperror.NotFound("NOTIFICATION:10001", "Notification not found")
}
