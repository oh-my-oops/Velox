// Package settingserr holds the SETTINGS:1xxxx error codes: the admin
// settings of providers and playback.
package settingserr

import "github.com/oh-my-oops/velox/internal/apperror"

// AIKeyRequired — 10001 400: an AI translation provider is selected without an API key.
func AIKeyRequired() apperror.AppError {
	return apperror.BadRequest("SETTINGS:10001", "API key is required when an AI provider is selected")
}

// AIModelRequired — 10002 400: an AI translation provider is selected without a model.
func AIModelRequired() apperror.AppError {
	return apperror.BadRequest("SETTINGS:10002", "Model is required when an AI provider is selected")
}
