package handler

import (
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/oh-my-oops/velox/internal/auth"
)

func TestWebSocketHandler_Unauthorized(t *testing.T) {
	h := NewWebSocketHandler(nil, auth.NewJWTManager([]byte("test-secret")), slog.New(slog.DiscardHandler))

	runLibErrCases(t, []libErrCase{
		{"no token", h.Handle, httptest.NewRequest("GET", "/api/ws", nil), 401, "AUTH:10003"},
		{"bad token", h.Handle, httptest.NewRequest("GET", "/api/ws?token=not-a-jwt", nil), 401, "AUTH:10003"},
	})
}
