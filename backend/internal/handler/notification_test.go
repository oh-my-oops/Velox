package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// newNotificationTestMux serves the notification routes, as the server
// registers them, from a migrated database with users 1 and 2.
func newNotificationTestMux(t *testing.T) (*http.ServeMux, *repository.NotificationRepo) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "notifications.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))
	_, err = db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x')`)
	require.NoError(t, err)

	repo := repository.NewNotificationRepo(db)
	h := NewNotificationHandler(service.NewNotificationService(repo, repository.NewUserRepo(db), nil, slog.Default()))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/notifications", h.List)
	mux.HandleFunc("GET /api/notifications/unread-count", h.UnreadCount)
	mux.HandleFunc("PATCH /api/notifications/read", h.MarkAsRead)
	mux.HandleFunc("PATCH /api/notifications/read-all", h.MarkAllAsRead)
	mux.HandleFunc("DELETE /api/notifications/{id}", h.DeleteOne)
	mux.HandleFunc("POST /api/notifications/delete", h.Delete)
	return mux, repo
}

func addNotification(t *testing.T, repo *repository.NotificationRepo, userID int64, read bool) int64 {
	t.Helper()
	n := &model.Notification{UserID: &userID, Type: model.NotificationScanComplete, Title: "Scan Complete", Data: json.RawMessage(`{}`), Read: read}
	require.NoError(t, repo.Create(context.Background(), n))
	return n.ID
}

// serveNotification sends a request as userID; 0 sends it signed out.
func serveNotification(mux *http.ServeMux, method, target, body string, userID int64) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if userID != 0 {
		req = req.WithContext(auth.ContextWithUser(req.Context(), userID, false))
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestNotificationHandler_ErrorCodes(t *testing.T) {
	mux, repo := newNotificationTestMux(t)
	theirs := addNotification(t, repo, 2, false)

	tests := []struct {
		name         string
		method, path string
		body         string
		userID       int64
		status       int
		code         string
		field        string // the errorTrace field of a validation error
	}{
		{name: "list signed out", method: http.MethodGet, path: "/api/notifications", status: 401, code: "AUTH:10003"},
		{name: "unread count signed out", method: http.MethodGet, path: "/api/notifications/unread-count", status: 401, code: "AUTH:10003"},
		{name: "read all signed out", method: http.MethodPatch, path: "/api/notifications/read-all", status: 401, code: "AUTH:10003"},
		{name: "read body not JSON", method: http.MethodPatch, path: "/api/notifications/read", body: "{", userID: 1, status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "read without ids", method: http.MethodPatch, path: "/api/notifications/read", body: `{"ids":[]}`, userID: 1, status: 400, code: apperror.CodeValidation, field: "ids"},
		{name: "read another user's", method: http.MethodPatch, path: "/api/notifications/read", body: fmt.Sprintf(`{"ids":[%d]}`, theirs), userID: 1, status: 404, code: "NOTIFICATION:10001"},
		{name: "delete body not JSON", method: http.MethodPost, path: "/api/notifications/delete", body: "{", userID: 1, status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "delete without ids", method: http.MethodPost, path: "/api/notifications/delete", body: `{}`, userID: 1, status: 400, code: apperror.CodeValidation, field: "ids"},
		{name: "delete missing", method: http.MethodPost, path: "/api/notifications/delete", body: `{"ids":[999]}`, userID: 1, status: 404, code: "NOTIFICATION:10001"},
		{name: "delete one id not a number", method: http.MethodDelete, path: "/api/notifications/abc", userID: 1, status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "delete one of another user", method: http.MethodDelete, path: fmt.Sprintf("/api/notifications/%d", theirs), userID: 1, status: 404, code: "NOTIFICATION:10001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveNotification(mux, tt.method, tt.path, tt.body, tt.userID)

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.status, resp.Status)
			assert.Equal(t, tt.code, resp.ErrorCode)
			if tt.field != "" {
				require.Len(t, resp.ErrorTrace, 1)
				assert.Equal(t, tt.field, resp.ErrorTrace[0].Field)
			}
		})
	}
}

func TestNotificationHandler_ListPage(t *testing.T) {
	mux, repo := newNotificationTestMux(t)
	for _, read := range []bool{false, false, false, true, true} {
		addNotification(t, repo, 1, read)
	}
	addNotification(t, repo, 2, false)

	tests := []struct {
		query      string
		items      int
		pagination string
	}{
		{"", 5, `{"page":1,"pageSize":20,"totalPages":1,"total":5}`},
		{"?page=2&pageSize=2", 2, `{"page":2,"pageSize":2,"totalPages":3,"total":5}`},
		{"?page=3&pageSize=2", 1, `{"page":3,"pageSize":2,"totalPages":3,"total":5}`},
		{"?unread_only=true&limit=2&offset=2", 1, `{"page":2,"pageSize":2,"totalPages":2,"total":3}`},
		{"?pageSize=500", 5, `{"page":1,"pageSize":100,"totalPages":1,"total":5}`},
		{"?limit=0", 5, `{"page":1,"pageSize":20,"totalPages":1,"total":5}`},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			w := serveNotification(mux, http.MethodGet, "/api/notifications"+tt.query, "", 1)

			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			var body struct {
				Data struct {
					Notifications []json.RawMessage `json:"notifications"`
					UnreadCount   int               `json:"unread_count"`
				} `json:"data"`
				Pagination json.RawMessage `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Len(t, body.Data.Notifications, tt.items)
			assert.Equal(t, 3, body.Data.UnreadCount)
			assert.JSONEq(t, tt.pagination, string(body.Pagination))
		})
	}
}
