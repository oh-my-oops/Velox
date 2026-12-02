// Package autherr holds the AUTH:1xxxx error codes: signing in, sessions and
// the access checks of the auth middleware.
package autherr

import "github.com/oh-my-oops/velox/internal/apperror"

// InvalidCredentials — 10001 401: wrong username or password.
func InvalidCredentials() apperror.AppError {
	return apperror.Unauthorized("AUTH:10001", "Invalid username or password")
}

// SessionExpired — 10002 401: the refresh token is unknown, used or expired.
func SessionExpired() apperror.AppError {
	return apperror.Unauthorized("AUTH:10002", "Your session has expired. Please sign in again.")
}

// Unauthorized — 10003 401: the request carries no valid access token.
func Unauthorized() apperror.AppError {
	return apperror.Unauthorized("AUTH:10003", "Please sign in")
}

// Forbidden — 10004 403: the route is for admins only.
func Forbidden() apperror.AppError {
	return apperror.Forbidden("AUTH:10004", "Access denied")
}

// WrongPassword — 10005 403: the current password given to change it is wrong.
func WrongPassword() apperror.AppError {
	return apperror.Forbidden("AUTH:10005", "Current password is incorrect")
}

// SessionNotFound — 10006 404: no session with that ID.
func SessionNotFound() apperror.AppError {
	return apperror.NotFound("AUTH:10006", "Session not found")
}

// SessionNotOwned — 10007 403: the session to revoke is another user's.
func SessionNotOwned() apperror.AppError {
	return apperror.Forbidden("AUTH:10007", "Session does not belong to you")
}
