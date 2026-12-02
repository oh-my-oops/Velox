// Package usererr holds the USER:1xxxx error codes: user accounts, their
// usernames, passwords and admin rights.
package usererr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no user with that ID.
func NotFound() apperror.AppError {
	return apperror.NotFound("USER:10001", "User not found")
}

// UsernameTaken — 10002 409: another user already has that username.
func UsernameTaken() apperror.AppError {
	return apperror.Conflict("USER:10002", "Username already exists")
}

// InvalidUsername — 10003 400: the username isn't 3-32 letters, digits, "_" or "-".
func InvalidUsername() apperror.AppError {
	return apperror.BadRequest("USER:10003", "Username must be 3-32 letters or digits")
}

// PasswordTooShort — 10004 400: a new password has fewer than 8 characters.
func PasswordTooShort() apperror.AppError {
	return apperror.BadRequest("USER:10004", "Password must be at least 8 characters")
}

// LastAdmin — 10005 400: deleting or demoting the user would leave no admin.
func LastAdmin() apperror.AppError {
	return apperror.BadRequest("USER:10005", "Cannot remove the last admin")
}

// DeleteSelf — 10006 400: an admin tried to delete their own account.
func DeleteSelf() apperror.AppError {
	return apperror.BadRequest("USER:10006", "Cannot delete your own account")
}
