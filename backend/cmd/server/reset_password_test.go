package main

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/oh-my-oops/velox/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An admin resets a user's password over HTTP, which signs the user out
// everywhere; other users can't. The reset-password command does the same for
// an admin who can't sign in at all.
func TestResetPassword(t *testing.T) {
	t.Setenv("VELOX_DATA_DIR", t.TempDir())
	app, err := newServerApp(config.Load())
	require.NoError(t, err)
	t.Cleanup(app.Close)
	ctx := context.Background()

	admin, err := app.services.auth.CreateFirstAdmin(ctx, "admin", "secret123", "Admin")
	require.NoError(t, err)
	alice, err := app.services.auth.CreateUser(ctx, "alice", "secret123", "Alice", false)
	require.NoError(t, err)

	c := &accessClient{t: t, handler: app.newHTTPHandler(), tokens: map[string]string{}}
	c.login("admin")
	c.login("alice")
	reset := func(user string, id int64, password string) int {
		code, _ := c.call(user, http.MethodPut, fmt.Sprintf("/api/users/%d/password", id), map[string]string{"password": password})
		return code
	}
	login := func(user, password string) int {
		code, _ := c.call("", http.MethodPost, "/api/auth/login", map[string]string{"username": user, "password": password})
		return code
	}

	assert.Equal(t, http.StatusForbidden, reset("alice", admin.ID, "taken-over1"))
	assert.Equal(t, http.StatusOK, login("admin", "secret123"))

	assert.Equal(t, http.StatusOK, reset("admin", alice.ID, "new-secret456"))
	sessions, err := app.services.auth.ListSessions(ctx, alice.ID)
	require.NoError(t, err)
	assert.Empty(t, sessions, "the reset signs alice out")
	assert.Equal(t, http.StatusUnauthorized, login("alice", "secret123"))
	assert.Equal(t, http.StatusOK, login("alice", "new-secret456"))

	password, err := resetPassword(ctx, app.db, " Admin ")
	require.NoError(t, err)
	assert.Len(t, password, 12)
	assert.Equal(t, http.StatusUnauthorized, login("admin", "secret123"))
	assert.Equal(t, http.StatusOK, login("admin", password))

	_, err = resetPassword(ctx, app.db, "nobody")
	assert.EqualError(t, err, `no user named "nobody"`)
}
