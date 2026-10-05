package apperror

import "net/http"

// Base codes, shared by every module. Use them sparingly: a failure that
// belongs to a module gets a code of that module.
const (
	CodeInternal   = "INTERNAL:00000"
	CodeValidation = "VALIDATION:00001"
	CodeNotFound   = "NOT_FOUND:00001"
)

// Validation reports a request value the server can't use: a path ID that
// isn't a number, a body that isn't JSON, a required field left empty. field
// names the value as the client sends it ("id", "body", "media_file_id").
//
// It answers 400, where go-boilerplate answers 422: Velox clients have always
// had 400 for these.
func Validation(field, message string) AppError {
	return NewWithDetails(CodeValidation, http.StatusBadRequest, message, []FieldError{{Field: field, Message: message}})
}
