// Package clouderr holds the CLOUD:1xxxx error codes: cloud storage providers
// (fshare accounts and the like) and streaming from them.
package clouderr

import (
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
)

// Disabled — 10001 503: cloud storage is turned off (VELOX_CLOUD_SOURCES_ENABLED=false).
func Disabled() apperror.AppError {
	return apperror.New("CLOUD:10001", http.StatusServiceUnavailable, "Cloud storage is turned off on this server")
}

// NotConfigured — 10002 404: a cloud probe was asked for while cloud storage isn't set up.
func NotConfigured() apperror.AppError {
	return apperror.NotFound("CLOUD:10002", "Cloud storage is not set up on this server")
}

// ProviderNotFound — 10003 404: no storage provider with that ID.
func ProviderNotFound() apperror.AppError {
	return apperror.NotFound("CLOUD:10003", "Storage provider not found")
}

// LibraryProviderNotFound — 10004 424: the storage provider of a cloud library can't be loaded.
func LibraryProviderNotFound() apperror.AppError {
	return apperror.New("CLOUD:10004", http.StatusFailedDependency, "The storage provider of this library was not found")
}

// UnsupportedProvider — 10005 424: the server has no driver for the provider's type.
func UnsupportedProvider() apperror.AppError {
	return apperror.New("CLOUD:10005", http.StatusFailedDependency, "This type of storage provider is not supported")
}

// InvalidCredentials — 10006 424: the cloud provider rejected the email or password.
// Not 401: clients answer a 401 by refreshing the Velox session and retrying.
func InvalidCredentials() apperror.AppError {
	return apperror.New("CLOUD:10006", http.StatusFailedDependency, "The cloud provider rejected the email or password")
}

// SessionExpired — 10007 424: the storage provider's cloud session has expired.
// Not 401, for the same reason as InvalidCredentials.
func SessionExpired() apperror.AppError {
	return apperror.New("CLOUD:10007", http.StatusFailedDependency, "The cloud session has expired. Refresh the storage provider and try again.")
}

// CredentialsIncomplete — 10008 424: the saved credentials lack the email or password to sign in again.
func CredentialsIncomplete() apperror.AppError {
	return apperror.New("CLOUD:10008", http.StatusFailedDependency, "The saved sign-in is incomplete. Remove the storage provider and add it again.")
}

// RefreshNotSupported — 10009 501: the provider's driver has no way to refresh its session.
func RefreshNotSupported() apperror.AppError {
	return apperror.New("CLOUD:10009", http.StatusNotImplemented, "This storage provider can't refresh its session")
}

// VIPRequired — 10010 402: the cloud account's tier doesn't allow streaming (fshare needs VIP).
func VIPRequired() apperror.AppError {
	return apperror.New("CLOUD:10010", http.StatusPaymentRequired, "A VIP cloud account is required to stream")
}

// RateLimited — 10011 429: the cloud provider is rate-limiting requests.
func RateLimited() apperror.AppError {
	return apperror.New("CLOUD:10011", http.StatusTooManyRequests, "The cloud provider is limiting requests. Try again in a minute.")
}

// FileNotFound — 10012 404: the file is gone from the cloud provider (dead or locked link).
func FileNotFound() apperror.AppError {
	return apperror.NotFound("CLOUD:10012", "The file is no longer available on the cloud provider")
}

// InvalidURL — 10013 400: the link isn't a folder or file link of the provider.
func InvalidURL() apperror.AppError {
	return apperror.BadRequest("CLOUD:10013", "This link is not recognized for this cloud provider")
}

// NotCloudFile — 10014 400: a cloud probe was asked for media whose file isn't in the cloud.
func NotCloudFile() apperror.AppError {
	return apperror.BadRequest("CLOUD:10014", "This media is not stored in the cloud")
}

// ProviderFailed — 10015 502: the cloud provider failed in a way no other code covers.
func ProviderFailed() apperror.AppError {
	return apperror.New("CLOUD:10015", http.StatusBadGateway, "The cloud provider could not complete the request. Try again later.")
}
