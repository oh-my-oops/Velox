package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// openLibTestDB opens a migrated database whose user 1 is an admin.
func openLibTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "velox.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	_, err = db.Exec(`INSERT INTO users (id, username, display_name, password_hash, is_admin)
		VALUES (1, 'admin', 'Admin', 'x', 1)`)
	require.NoError(t, err)
	return db
}

// libReq builds a request from the admin, user 1. pathKV are path values as
// name, value pairs.
func libReq(method, target, body string, pathKV ...string) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	for i := 0; i+1 < len(pathKV); i += 2 {
		r.SetPathValue(pathKV[i], pathKV[i+1])
	}
	return r.WithContext(auth.ContextWithUser(r.Context(), 1, true))
}

// libErrCase is a request and the error envelope it must get.
type libErrCase struct {
	name   string
	serve  http.HandlerFunc
	req    *http.Request
	status int
	code   string
}

func runLibErrCases(t *testing.T, cases []libErrCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.serve(w, tc.req)
			assertLibErr(t, w, tc.status, tc.code)
		})
	}
}

// assertLibErr checks that w holds the error envelope with status and code.
func assertLibErr(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body apperror.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	assert.Equal(t, status, w.Code, w.Body.String())
	assert.Equal(t, status, body.Status)
	assert.Equal(t, code, body.ErrorCode)
}

func TestLibraryHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	svc := service.NewLibraryService(repository.NewLibraryRepo(db), repository.NewUserRepo(db), repository.NewScanJobRepo(db), nil)
	h := NewLibraryHandler(svc)

	dir := t.TempDir()
	file := filepath.Join(dir, "movie.mkv")
	require.NoError(t, os.WriteFile(file, nil, 0o644))

	runLibErrCases(t, []libErrCase{
		{"create: body not JSON", h.Create, libReq("POST", "/api/libraries", "{"), 400, apperror.CodeValidation},
		{"create: no name", h.Create, libReq("POST", "/api/libraries", `{"paths":["`+dir+`"]}`), 400, apperror.CodeValidation},
		{"create: music in the cloud", h.Create, libReq("POST", "/api/libraries", `{"name":"Songs","type":"music","storage_provider_id":1,"source_url":"https://drive.example/f"}`), 400, "LIBRARY:10005"},
		{"create: no paths", h.Create, libReq("POST", "/api/libraries", `{"name":"Movies"}`), 400, apperror.CodeValidation},
		{"create: missing folder", h.Create, libReq("POST", "/api/libraries", `{"name":"Movies","paths":["`+filepath.Join(dir, "nope")+`"]}`), 400, "LIBRARY:10006"},
		{"create: file, not folder", h.Create, libReq("POST", "/api/libraries", `{"name":"Movies","paths":["`+file+`"]}`), 400, "LIBRARY:10006"},
		{"delete: bad id", h.Delete, libReq("DELETE", "/api/libraries/x", "", "id", "x"), 400, apperror.CodeValidation},
		{"scan: bad id", h.Scan, libReq("POST", "/api/libraries/x/scan", "", "id", "x"), 400, apperror.CodeValidation},
		{"scan status: bad id", h.ScanStatus, libReq("GET", "/api/libraries/x/scan-status", "", "id", "x"), 400, apperror.CodeValidation},
	})
}
