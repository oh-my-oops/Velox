// Package setuperr holds the SETUP:1xxxx error codes: the first-run setup
// that creates the first admin.
package setuperr

import "github.com/oh-my-oops/velox/internal/apperror"

// AlreadyDone — 10001 403: the server already has users, so setup can't run again.
func AlreadyDone() apperror.AppError {
	return apperror.Forbidden("SETUP:10001", "Setup is already complete")
}
