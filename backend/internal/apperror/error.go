// Package apperror is the error every API failure is sent as, a port of
// go-boilerplate's internal/common/errors.
//
// Each module keeps its codes in its own sub-package of named constructors
// (autherr, mediaerr, ...). Services return those for failures they expect;
// handlers send any error with respondErr, which goes through Write.
package apperror

import (
	"errors"
	"net/http"
)

// AppError is a failure the client is told about.
//
// Code is MODULE:NNNNN (e.g. AUTH:10001). Clients translate by it, so a code
// keeps its meaning once released. Message is the English text for the user
// and never carries internal details.
type AppError struct {
	Code       string
	HTTPStatus int
	Message    string
	Details    []FieldError
}

// FieldError names the request field a validation failure is about.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e AppError) Error() string {
	return e.Code + ": " + e.Message
}

// StatusCode is the HTTP status the client gets.
func (e AppError) StatusCode() int {
	if e.HTTPStatus == 0 {
		return http.StatusInternalServerError
	}
	return e.HTTPStatus
}

// Is matches any AppError with the same code, so a constructor's result works
// like a sentinel: errors.Is(err, usererr.NotFound()).
func (e AppError) Is(target error) bool {
	t, ok := target.(AppError)
	return ok && t.Code == e.Code
}

// New creates an AppError. Prefer the status-named constructors below.
func New(code string, status int, message string) AppError {
	return AppError{Code: code, HTTPStatus: status, Message: message}
}

// NewWithDetails creates an AppError that names the fields it is about.
func NewWithDetails(code string, status int, message string, details []FieldError) AppError {
	return AppError{Code: code, HTTPStatus: status, Message: message, Details: details}
}

func BadRequest(code, msg string) AppError {
	return New(code, http.StatusBadRequest, msg)
}

func UnprocessableEntity(code, msg string) AppError {
	return New(code, http.StatusUnprocessableEntity, msg)
}

func Unauthorized(code, msg string) AppError {
	return New(code, http.StatusUnauthorized, msg)
}

func Forbidden(code, msg string) AppError {
	return New(code, http.StatusForbidden, msg)
}

func NotFound(code, msg string) AppError {
	return New(code, http.StatusNotFound, msg)
}

func Conflict(code, msg string) AppError {
	return New(code, http.StatusConflict, msg)
}

func Internal(code, msg string) AppError {
	return New(code, http.StatusInternalServerError, msg)
}

// AsAppError extracts an AppError if the error chain contains one.
func AsAppError(err error) (AppError, bool) {
	var appErr AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return AppError{}, false
}
