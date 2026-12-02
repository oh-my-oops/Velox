// Package webhookerr holds the WEBHOOK:1xxxx error codes: outgoing webhooks.
package webhookerr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no webhook with that ID.
func NotFound() apperror.AppError {
	return apperror.NotFound("WEBHOOK:10001", "Webhook not found")
}
