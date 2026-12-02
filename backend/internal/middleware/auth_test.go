package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror/mediaerr"
	"github.com/oh-my-oops/velox/internal/auth"
)

func TestWithOptionalJWTContextAddsUserAndSession(t *testing.T) {
	jwtManager := auth.NewJWTManager([]byte("test-secret-32-bytes-long-key!!"))
	token, err := jwtManager.GenerateAccessToken(99, true, 1234)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	req = withOptionalJWTContext(req, jwtManager)

	userID, isAdmin, ok := auth.UserFromContext(req.Context())
	if !ok {
		t.Fatal("UserFromContext() = not found, want populated user")
	}
	if got, want := userID, int64(99); got != want {
		t.Fatalf("userID = %d, want %d", got, want)
	}
	if !isAdmin {
		t.Fatal("isAdmin = false, want true")
	}
	if got, want := auth.SessionIDFromContext(req.Context()), int64(1234); got != want {
		t.Fatalf("sessionID = %d, want %d", got, want)
	}
}

func TestWithOptionalJWTContextIgnoresInvalidToken(t *testing.T) {
	jwtManager := auth.NewJWTManager([]byte("test-secret-32-bytes-long-key!!"))
	req := httptest.NewRequest("GET", "/api/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	req = withOptionalJWTContext(req, jwtManager)

	if _, _, ok := auth.UserFromContext(req.Context()); ok {
		t.Fatal("UserFromContext() should be empty for invalid token")
	}
	if got := auth.SessionIDFromContext(req.Context()); got != 0 {
		t.Fatalf("sessionID = %d, want 0", got)
	}
}

func TestMiddlewareErrorsUseEnvelope(t *testing.T) {
	jwtManager := auth.NewJWTManager([]byte("test-secret-32-bytes-long-key!!"))
	userToken, err := jwtManager.GenerateAccessToken(7, false, 1)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	signedIn := func(h http.Handler) http.Handler { return RequireAuth(jwtManager, nil)(h) }

	tests := []struct {
		name    string
		handler http.Handler
		token   string
		status  int
		body    string
	}{
		{
			name:    "no token",
			handler: signedIn(ok),
			status:  http.StatusUnauthorized,
			body:    `{"error":"Please sign in","errorCode":"AUTH:10003","statusCode":401}`,
		},
		{
			name:    "bad token",
			handler: signedIn(ok),
			token:   "not-a-token",
			status:  http.StatusUnauthorized,
			body:    `{"error":"Please sign in","errorCode":"AUTH:10003","statusCode":401}`,
		},
		{
			name:    "not an admin",
			handler: signedIn(RequireAdmin(ok)),
			token:   userToken,
			status:  http.StatusForbidden,
			body:    `{"error":"Access denied","errorCode":"AUTH:10004","statusCode":403}`,
		},
		{
			name: "item the user may not see",
			handler: signedIn(RequireVisible("id", func(context.Context, int64, int64) (bool, error) {
				return false, nil
			}, mediaerr.NotFound())(ok)),
			token:  userToken,
			status: http.StatusNotFound,
			body:   `{"error":"Media not found","errorCode":"MEDIA:10001","statusCode":404}`,
		},
		{
			name: "access check fails",
			handler: signedIn(RequireVisible("id", func(context.Context, int64, int64) (bool, error) {
				return false, errors.New("sql: database is locked")
			}, mediaerr.NotFound())(ok)),
			token:  userToken,
			status: http.StatusInternalServerError,
			body:   `{"error":"Internal Server Error","errorCode":"INTERNAL:00000","statusCode":500}`,
		},
		{
			name:    "panic",
			handler: Recovery(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })),
			status:  http.StatusInternalServerError,
			body:    `{"error":"Internal Server Error","errorCode":"INTERNAL:00000","statusCode":500}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/media/7", nil)
			req.SetPathValue("id", "7")
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			w := httptest.NewRecorder()
			tt.handler.ServeHTTP(w, req)

			if w.Code != tt.status {
				t.Fatalf("status = %d, want %d", w.Code, tt.status)
			}
			if got := strings.TrimSpace(w.Body.String()); got != tt.body {
				t.Fatalf("body = %s, want %s", got, tt.body)
			}
		})
	}
}
