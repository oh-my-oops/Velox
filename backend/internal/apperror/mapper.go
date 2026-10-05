package apperror

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Response is the body of every API error:
//
//	{"error": "...", "errorCode": "AUTH:10001", "statusCode": 401, "errorTrace": [...]}
type Response struct {
	Message    string       `json:"error"`
	ErrorCode  string       `json:"errorCode"`
	Status     int          `json:"statusCode"`
	ErrorTrace []FieldError `json:"errorTrace,omitempty"`
}

// Map turns err into the response the client gets. An AppError anywhere in
// the chain is sent as it is. Any other error is a bug or an outage the client
// can't act on, so it only gets a generic 500: internals never leak.
func Map(err error) Response {
	if appErr, ok := AsAppError(err); ok {
		return Response{
			Message:    appErr.Message,
			ErrorCode:  appErr.Code,
			Status:     appErr.StatusCode(),
			ErrorTrace: appErr.Details,
		}
	}
	return Response{
		Message:   "Internal Server Error",
		ErrorCode: CodeInternal,
		Status:    http.StatusInternalServerError,
	}
}

// Write sends err to the client as the error envelope. A 5xx is logged with
// the whole error chain, which the client never sees.
func Write(w http.ResponseWriter, r *http.Request, err error) {
	resp := Map(err)
	if resp.Status >= http.StatusInternalServerError {
		level := slog.LevelWarn
		if _, ok := AsAppError(err); !ok {
			level = slog.LevelError
		}
		slog.Log(r.Context(), level, "request failed", "component", "http",
			"method", r.Method, "path", r.URL.Path, "status", resp.Status, "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.Status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Warn("encode error response", "error", err)
	}
}
