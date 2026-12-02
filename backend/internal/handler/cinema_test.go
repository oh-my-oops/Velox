package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// newCinemaTestMux serves the cinema routes from a migrated database with no
// intro uploaded.
func newCinemaTestMux(t *testing.T) *http.ServeMux {
	t.Helper()

	db, err := database.Open(filepath.Join(t.TempDir(), "velox.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	h := NewCinemaHandler(service.NewCinemaService(repository.NewAppSettingsRepo(db), repository.NewMediaRepo(db),
		repository.NewEpisodeRepo(db), repository.NewSeriesRepo(db), nil, t.TempDir()))

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/admin/settings/cinema", h.UpdateSettings)
	mux.HandleFunc("GET /api/media/{id}/cinema", h.MediaCinema)
	mux.HandleFunc("GET /api/series/{id}/cinema", h.SeriesCinema)
	mux.HandleFunc("GET /api/cinema/intro", h.ServeIntro)
	mux.HandleFunc("POST /api/admin/cinema/intro", h.UploadIntro)
	return mux
}

// oversizedIntroBody is a multipart intro upload just over the 100 MB limit,
// streamed from one reused chunk.
func oversizedIntroBody(t *testing.T) (io.Reader, string) {
	t.Helper()
	var head bytes.Buffer
	mw := multipart.NewWriter(&head)
	_, err := mw.CreateFormFile("file", "intro.mp4")
	require.NoError(t, err)

	chunk := make([]byte, 1<<20)
	parts := []io.Reader{&head}
	for range 101 {
		parts = append(parts, bytes.NewReader(chunk))
	}
	parts = append(parts, strings.NewReader("\r\n--"+mw.Boundary()+"--\r\n"))
	return io.MultiReader(parts...), mw.FormDataContentType()
}

func TestCinemaHandlerErrors(t *testing.T) {
	t.Parallel()

	mux := newCinemaTestMux(t)

	var noFile bytes.Buffer
	noFileWriter := multipart.NewWriter(&noFile)
	require.NoError(t, noFileWriter.WriteField("name", "intro"))
	require.NoError(t, noFileWriter.Close())
	oversized, oversizedType := oversizedIntroBody(t)

	tests := []struct {
		name        string
		method      string
		url         string
		body        io.Reader
		contentType string
		status      int
		code        string
		field       string // the errorTrace field of a VALIDATION error
	}{
		{name: "settings: body not JSON", method: http.MethodPut, url: "/api/admin/settings/cinema", body: strings.NewReader("{"),
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "body"},
		{name: "media cinema: id not a number", method: http.MethodGet, url: "/api/media/abc/cinema",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "id"},
		{name: "series cinema: id not a number", method: http.MethodGet, url: "/api/series/abc/cinema",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "id"},
		{name: "intro: none uploaded", method: http.MethodGet, url: "/api/cinema/intro",
			status: http.StatusNotFound, code: "CINEMA:10001"},
		{name: "upload intro: not multipart", method: http.MethodPost, url: "/api/admin/cinema/intro",
			body: strings.NewReader("{}"), contentType: "application/json",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "body"},
		{name: "upload intro: no file", method: http.MethodPost, url: "/api/admin/cinema/intro",
			body: &noFile, contentType: noFileWriter.FormDataContentType(),
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "file"},
		{name: "upload intro: over 100 MB", method: http.MethodPost, url: "/api/admin/cinema/intro",
			body: oversized, contentType: oversizedType,
			status: http.StatusBadRequest, code: "CINEMA:10002"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.url, tt.body)
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status, resp.Status)
			assert.Equal(t, tt.code, resp.ErrorCode)
			if tt.field != "" {
				require.Len(t, resp.ErrorTrace, 1)
				assert.Equal(t, tt.field, resp.ErrorTrace[0].Field)
			}
		})
	}
}
