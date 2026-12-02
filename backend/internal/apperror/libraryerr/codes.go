// Package libraryerr holds the LIBRARY:1xxxx error codes: libraries, browsing
// their folders and picking server folders for them.
package libraryerr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no library with that ID.
func NotFound() apperror.AppError {
	return apperror.NotFound("LIBRARY:10001", "Library not found")
}

// Forbidden — 10002 403: the user may not see that library.
func Forbidden() apperror.AppError {
	return apperror.Forbidden("LIBRARY:10002", "You don't have access to this library")
}

// InvalidRoot — 10003 400: the browse path names a root folder the library
// doesn't have.
func InvalidRoot() apperror.AppError {
	return apperror.BadRequest("LIBRARY:10003", "Invalid library folder")
}

// NoRootPaths — 10004 400: the library has no folders to browse.
func NoRootPaths() apperror.AppError {
	return apperror.BadRequest("LIBRARY:10004", "This library has no folders")
}

// MusicNeedsLocalFolders — 10005 400: a music library can't be backed by
// cloud storage.
func MusicNeedsLocalFolders() apperror.AppError {
	return apperror.BadRequest("LIBRARY:10005", "Music libraries must use local folders")
}

// PathNotFolder — 10006 400: a path given for a new library doesn't exist on
// the server or isn't a folder.
func PathNotFolder() apperror.AppError {
	return apperror.BadRequest("LIBRARY:10006", "Path does not exist or is not a folder")
}

// FolderUnreadable — 10007 400: the server can't list that folder.
func FolderUnreadable() apperror.AppError {
	return apperror.BadRequest("LIBRARY:10007", "Cannot read this folder")
}
