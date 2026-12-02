package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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
	"github.com/oh-my-oops/velox/internal/cloudstorage"
	"github.com/oh-my-oops/velox/internal/cloudstorage/drivers/fshare"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

// cloudTestKey encrypts the credentials of the test storage providers.
var cloudTestKey = []byte("0123456789abcdef0123456789abcdef")

// plainCloudDriver is a driver with neither a password nor an OAuth flow.
type plainCloudDriver struct{}

func (plainCloudDriver) Type() string                    { return "plain" }
func (plainCloudDriver) DisplayName() string             { return "Plain" }
func (plainCloudDriver) AuthFlow() cloudstorage.AuthFlow { return cloudstorage.AuthFlowPassword }
func (plainCloudDriver) NewProvider(*cloudstorage.Credentials) (cloudstorage.Provider, error) {
	return nil, errors.New("plain driver has no provider")
}

// newCloudTestDB opens a migrated database with one admin, whose ID it
// returns: storage providers need an owner.
func newCloudTestDB(t *testing.T) (*sql.DB, int64) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "cloud.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	admin := &model.User{Username: "admin", DisplayName: "Admin", PasswordHash: "x", IsAdmin: true}
	require.NoError(t, repository.NewUserRepo(db).Create(context.Background(), admin))
	return db, admin.ID
}

// newCloudTestRegistry holds the real fshare driver, which the tests only use
// in ways that never reach fshare.vn, and plainCloudDriver.
func newCloudTestRegistry(t *testing.T) *cloudstorage.Registry {
	t.Helper()
	registry := cloudstorage.NewRegistry()
	require.NoError(t, registry.Register(fshare.NewDriver(fshare.Config{})))
	require.NoError(t, registry.Register(plainCloudDriver{}))
	return registry
}

// addCloudTestProvider saves a storage provider and returns its ID.
func addCloudTestProvider(t *testing.T, db *sql.DB, userID int64, providerType string, creds cloudstorage.Credentials) int64 {
	t.Helper()
	blob, err := cloudstorage.EncryptCredentials(cloudTestKey, &creds)
	require.NoError(t, err)
	sp := &model.StorageProvider{
		UserID: userID, ProviderType: providerType, DisplayName: providerType,
		AccountEmail: creds.Email, CredentialsEncrypted: blob,
	}
	require.NoError(t, repository.NewStorageProviderRepo(db).Create(context.Background(), sp))
	return sp.ID
}

// cloudTestRequest builds a request with the path value id (if any), signed in
// as userID (unless 0).
func cloudTestRequest(id, body string, userID int64) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if id != "" {
		req.SetPathValue("id", id)
	}
	if userID != 0 {
		req = req.WithContext(auth.ContextWithUser(req.Context(), userID, true))
	}
	return req
}

// assertCloudTestError checks the error envelope: status, errorCode, the field
// a validation error names, and that no cloudstorage error text got out.
func assertCloudTestError(t *testing.T, w *httptest.ResponseRecorder, status int, code, field string) {
	t.Helper()
	assert.Equal(t, status, w.Code, "body: %s", w.Body.String())
	var body apperror.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, status, body.Status)
	assert.Equal(t, code, body.ErrorCode)
	if field != "" {
		require.Len(t, body.ErrorTrace, 1)
		assert.Equal(t, field, body.ErrorTrace[0].Field)
	}
	assert.NotContains(t, w.Body.String(), "cloudstorage")
}

func TestStorageProviderHandlerErrors(t *testing.T) {
	db, adminID := newCloudTestDB(t)
	providers := repository.NewStorageProviderRepo(db)
	libraries := repository.NewLibraryRepo(db)
	h := NewStorageProviderHandler(newCloudTestRegistry(t), providers, libraries, cloudTestKey)
	off := NewStorageProviderHandler(nil, providers, libraries, cloudTestKey)

	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	// Saved without a password, so Refresh can't sign in again.
	fshareID := id(addCloudTestProvider(t, db, adminID, "fshare", cloudstorage.Credentials{Email: "f@example.com"}))
	plainID := id(addCloudTestProvider(t, db, adminID, "plain", cloudstorage.Credentials{Email: "p@example.com"}))
	// No driver is registered for gdrive.
	gdriveID := id(addCloudTestProvider(t, db, adminID, "gdrive", cloudstorage.Credentials{Email: "g@example.com"}))

	const validation = apperror.CodeValidation
	tests := []struct {
		name    string
		handler http.HandlerFunc
		id      string
		body    string
		userID  int64
		status  int
		code    string
		field   string
	}{
		{"drivers, cloud off", off.ListDrivers, "", "", adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},
		{"create, cloud off", off.Create, "", "{}", adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},
		{"list, cloud off", off.List, "", "", adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},
		{"delete, cloud off", off.Delete, fshareID, "", adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},
		{"refresh, cloud off", off.Refresh, fshareID, "", adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},
		{"validate url, cloud off", off.ValidateURL, fshareID, `{"url":""}`, adminID, http.StatusServiceUnavailable, "CLOUD:10001", ""},

		{"create, signed out", h.Create, "", "{}", 0, http.StatusUnauthorized, "AUTH:10003", ""},
		{"list, signed out", h.List, "", "", 0, http.StatusUnauthorized, "AUTH:10003", ""},

		{"create, body not JSON", h.Create, "", "{", adminID, http.StatusBadRequest, validation, "body"},
		{"create, no provider type", h.Create, "", `{"display_name":"F"}`, adminID, http.StatusBadRequest, validation, "provider_type"},
		{"create, no display name", h.Create, "", `{"provider_type":"fshare"}`, adminID, http.StatusBadRequest, validation, "display_name"},
		{"create, unknown provider type", h.Create, "", `{"provider_type":"gdrive","display_name":"G"}`, adminID, http.StatusBadRequest, validation, "provider_type"},
		{"create, unknown flow", h.Create, "", `{"provider_type":"fshare","display_name":"F","auth":{"flow":"magic"}}`, adminID, http.StatusBadRequest, validation, "auth.flow"},
		{"create, oauth on a password driver", h.Create, "", `{"provider_type":"fshare","display_name":"F","auth":{"flow":"oauth"}}`, adminID, http.StatusBadRequest, validation, "auth.flow"},
		{"create, password on a driver without it", h.Create, "", `{"provider_type":"plain","display_name":"P","auth":{"flow":"password"}}`, adminID, http.StatusBadRequest, validation, "auth.flow"},
		{"create, no password", h.Create, "", `{"provider_type":"fshare","display_name":"F","auth":{"flow":"password","email":"f@example.com"}}`, adminID, http.StatusBadRequest, validation, "auth.password"},

		{"delete, bad id", h.Delete, "abc", "", adminID, http.StatusBadRequest, validation, "id"},
		{"delete, unknown id", h.Delete, "999", "", adminID, http.StatusNotFound, "CLOUD:10003", ""},

		{"refresh, bad id", h.Refresh, "abc", "", adminID, http.StatusBadRequest, validation, "id"},
		{"refresh, unknown id", h.Refresh, "999", "", adminID, http.StatusNotFound, "CLOUD:10003", ""},
		{"refresh, no driver for the type", h.Refresh, gdriveID, "", adminID, http.StatusFailedDependency, "CLOUD:10005", ""},
		{"refresh, saved password missing", h.Refresh, fshareID, "", adminID, http.StatusFailedDependency, "CLOUD:10008", ""},
		{"refresh, driver can't refresh", h.Refresh, plainID, "", adminID, http.StatusNotImplemented, "CLOUD:10009", ""},

		{"validate url, bad id", h.ValidateURL, "abc", `{"url":""}`, adminID, http.StatusBadRequest, validation, "id"},
		{"validate url, body not JSON", h.ValidateURL, fshareID, "{", adminID, http.StatusBadRequest, validation, "body"},
		{"validate url, unknown id", h.ValidateURL, "999", `{"url":""}`, adminID, http.StatusNotFound, "CLOUD:10003", ""},
		{"validate url, no driver for the type", h.ValidateURL, gdriveID, `{"url":""}`, adminID, http.StatusFailedDependency, "CLOUD:10005", ""},
		{"validate url, not a folder link", h.ValidateURL, fshareID, `{"url":"https://example.com/folder/abc"}`, adminID, http.StatusBadRequest, "CLOUD:10013", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, cloudTestRequest(tt.id, tt.body, tt.userID))
			assertCloudTestError(t, w, tt.status, tt.code, tt.field)
		})
	}
}

// Errors from a provider can't be produced without one, so the mapping is
// tested on its own.
func TestCloudError(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"wrong password", fmt.Errorf("%w: captcha required", cloudstorage.ErrInvalidCredentials), http.StatusFailedDependency, "CLOUD:10006"},
		{"session expired", cloudstorage.ErrSessionExpired, http.StatusFailedDependency, "CLOUD:10007"},
		{"not VIP", cloudstorage.ErrAccountNotPremium, http.StatusPaymentRequired, "CLOUD:10010"},
		{"rate limited", cloudstorage.ErrRateLimit, http.StatusTooManyRequests, "CLOUD:10011"},
		{"dead link", cloudstorage.ErrFileNotFound, http.StatusNotFound, "CLOUD:10012"},
		{"not a link of the provider", cloudstorage.ErrInvalidURL, http.StatusBadRequest, "CLOUD:10013"},
		{"wrapped by the cloud probe", fmt.Errorf("failed to resolve path for probe: %w", cloudstorage.ErrSessionExpired), http.StatusFailedDependency, "CLOUD:10007"},
		{"any other failure", errors.New("fshare: unexpected status 500"), http.StatusBadGateway, "CLOUD:10015"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apperror.Map(cloudError(tt.err))
			assert.Equal(t, tt.status, got.Status)
			assert.Equal(t, tt.code, got.ErrorCode)
		})
	}

	t.Run("a provider failure keeps its cause for the log only", func(t *testing.T) {
		err := cloudError(errors.New("fshare: unexpected status 500"))
		assert.ErrorContains(t, err, "unexpected status 500")
		assert.NotContains(t, apperror.Map(err).Message, "unexpected status")
	})
}
