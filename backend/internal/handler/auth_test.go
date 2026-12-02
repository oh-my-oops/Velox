package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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

func TestNewUserInfoMapsAvatarToProfilePath(t *testing.T) {
	user := &model.User{
		ID:          42,
		Username:    "velox",
		DisplayName: "Velox User",
		IsAdmin:     true,
		AvatarPath:  "/images/users/42.png",
	}

	got := newUserInfo(user)

	if got.ID != user.ID {
		t.Fatalf("ID = %d, want %d", got.ID, user.ID)
	}
	if got.Username != user.Username {
		t.Fatalf("Username = %q, want %q", got.Username, user.Username)
	}
	if got.DisplayName != user.DisplayName {
		t.Fatalf("DisplayName = %q, want %q", got.DisplayName, user.DisplayName)
	}
	if got.IsAdmin != user.IsAdmin {
		t.Fatalf("IsAdmin = %v, want %v", got.IsAdmin, user.IsAdmin)
	}
	if got.ProfilePath != user.AvatarPath {
		t.Fatalf("ProfilePath = %q, want %q", got.ProfilePath, user.AvatarPath)
	}
}

// accountsEnv runs the auth, user, setup and profile handlers on a migrated
// SQLite database with the real repositories and services.
type accountsEnv struct {
	db      *sql.DB
	authSvc *service.AuthService
	auth    *AuthHandler
	users   *UserHandler
	setup   *SetupHandler
	profile *ProfileHandler
}

func newAccountsEnv(t *testing.T) *accountsEnv {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "accounts.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	authSvc := service.NewAuthService(repository.NewUserRepo(db), repository.NewRefreshTokenRepo(db),
		repository.NewSessionRepo(db), auth.NewJWTManager([]byte("accounts-test-secret-32-bytes!!!")), db)
	userDataSvc := service.NewUserDataService(repository.NewUserDataRepo(db))
	return &accountsEnv{
		db:      db,
		authSvc: authSvc,
		auth:    NewAuthHandler(authSvc),
		users:   NewUserHandler(authSvc),
		setup:   NewSetupHandler(service.NewSetupService(authSvc, repository.NewAppSettingsRepo(db))),
		profile: NewProfileHandler(service.NewProfileService(authSvc, repository.NewUserPreferencesRepo(db), userDataSvc)),
	}
}

// createUser adds a user whose password is "password123".
func (e *accountsEnv) createUser(t *testing.T, username string, isAdmin bool) int64 {
	t.Helper()
	user, err := e.authSvc.CreateUser(context.Background(), username, "password123", username, isAdmin)
	require.NoError(t, err)
	return user.ID
}

// accountsRequest builds a request signed in as userID (0: not signed in),
// with path values given as name/value pairs.
func accountsRequest(target, body string, userID int64, pathValues ...string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	for i := 0; i+1 < len(pathValues); i += 2 {
		req.SetPathValue(pathValues[i], pathValues[i+1])
	}
	if userID != 0 {
		req = req.WithContext(auth.ContextWithUser(req.Context(), userID, false))
	}
	return req
}

// assertAccountError checks an error response: its status, statusCode and
// errorCode, and for a validation error (field set) the field it names.
func assertAccountError(t *testing.T, w *httptest.ResponseRecorder, status int, code, field string) {
	t.Helper()
	var body apperror.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	assert.Equal(t, status, w.Code, w.Body.String())
	assert.Equal(t, status, body.Status)
	assert.Equal(t, code, body.ErrorCode)
	if field != "" {
		require.Len(t, body.ErrorTrace, 1)
		assert.Equal(t, field, body.ErrorTrace[0].Field)
	}
}

func TestAuthHandlerErrors(t *testing.T) {
	env := newAccountsEnv(t)
	adminID := env.createUser(t, "admin", true)
	aliceID := env.createUser(t, "alice", false)

	// The admin signs in once, so there is a session alice may not revoke.
	ctx := context.Background()
	_, _, err := env.authSvc.Login(ctx, "admin", "password123", "", "", "")
	require.NoError(t, err)
	sessions, err := env.authSvc.ListSessions(ctx, adminID)
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	adminSession := strconv.FormatInt(sessions[0].ID, 10)

	goneSession := httptest.NewRequest(http.MethodPost, "/", nil)
	goneSession = goneSession.WithContext(auth.ContextWithSession(goneSession.Context(), aliceID, false, 999))

	const validation = apperror.CodeValidation
	tests := []struct {
		name    string
		handler http.HandlerFunc
		req     *http.Request
		status  int
		code    string
		field   string
	}{
		{"login: body not JSON", env.auth.Login, accountsRequest("/", "{", 0), 400, validation, "body"},
		{"login: password missing", env.auth.Login, accountsRequest("/", `{"username":"admin"}`, 0), 400, validation, "password"},
		{"login: wrong password", env.auth.Login, accountsRequest("/", `{"username":"admin","password":"wrong-password"}`, 0), 401, "AUTH:10001", ""},
		{"login: unknown user", env.auth.Login, accountsRequest("/", `{"username":"nobody","password":"password123"}`, 0), 401, "AUTH:10001", ""},
		{"refresh: body not JSON", env.auth.Refresh, accountsRequest("/", "{", 0), 400, validation, "body"},
		{"refresh: token missing", env.auth.Refresh, accountsRequest("/", `{}`, 0), 400, validation, "refresh_token"},
		{"refresh: unknown token", env.auth.Refresh, accountsRequest("/", `{"refresh_token":"not-a-token"}`, 0), 401, "AUTH:10002", ""},
		{"change password: not signed in", env.auth.ChangePassword, accountsRequest("/", `{}`, 0), 401, "AUTH:10003", ""},
		{"change password: body not JSON", env.auth.ChangePassword, accountsRequest("/", "{", aliceID), 400, validation, "body"},
		{"change password: new password missing", env.auth.ChangePassword, accountsRequest("/", `{"old_password":"password123"}`, aliceID), 400, validation, "new_password"},
		{"change password: new password too short", env.auth.ChangePassword, accountsRequest("/", `{"old_password":"password123","new_password":"short"}`, aliceID), 400, "USER:10004", ""},
		{"change password: wrong current password", env.auth.ChangePassword, accountsRequest("/", `{"old_password":"wrong-password","new_password":"password456"}`, aliceID), 403, "AUTH:10005", ""},
		{"change password: user gone", env.auth.ChangePassword, accountsRequest("/", `{"old_password":"password123","new_password":"password456"}`, 999), 404, "USER:10001", ""},
		{"me: not signed in", env.auth.Me, accountsRequest("/", "", 0), 401, "AUTH:10003", ""},
		{"me: user gone", env.auth.Me, accountsRequest("/", "", 999), 404, "USER:10001", ""},
		{"logout: body not JSON", env.auth.Logout, accountsRequest("/", "{", 0), 400, validation, "body"},
		{"logout: no refresh token and not signed in", env.auth.Logout, accountsRequest("/", "", 0), 400, validation, "refresh_token"},
		{"logout: signed in without a session", env.auth.Logout, accountsRequest("/", "", aliceID), 401, "AUTH:10003", ""},
		{"logout: session gone", env.auth.Logout, goneSession, 404, "AUTH:10006", ""},
		{"sessions: not signed in", env.auth.ListSessions, accountsRequest("/", "", 0), 401, "AUTH:10003", ""},
		{"revoke session: not signed in", env.auth.RevokeSession, accountsRequest("/", "", 0, "id", adminSession), 401, "AUTH:10003", ""},
		{"revoke session: id not a number", env.auth.RevokeSession, accountsRequest("/", "", aliceID, "id", "abc"), 400, validation, "id"},
		{"revoke session: unknown session", env.auth.RevokeSession, accountsRequest("/", "", aliceID, "id", "999"), 404, "AUTH:10006", ""},
		{"revoke session: another user's", env.auth.RevokeSession, accountsRequest("/", "", aliceID, "id", adminSession), 403, "AUTH:10007", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, tt.req)
			assertAccountError(t, w, tt.status, tt.code, tt.field)
		})
	}
}
