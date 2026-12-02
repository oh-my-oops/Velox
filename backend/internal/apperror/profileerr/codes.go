// Package profileerr holds the PROFILE:1xxxx error codes: the signed-in
// user's own profile.
package profileerr

import "github.com/oh-my-oops/velox/internal/apperror"

// DisplayNameRequired — 10001 400: a profile update left the display name empty.
func DisplayNameRequired() apperror.AppError {
	return apperror.BadRequest("PROFILE:10001", "Display name is required")
}
