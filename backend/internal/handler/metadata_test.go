package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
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
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/oh-my-oops/velox/pkg/tmdb"
)

// tmdbDown answers every TMDb request with a 503, as when TMDb is down.
type tmdbDown struct{}

func (tmdbDown) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusServiceUnavailable,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"status_message":"upstream detail"}`)),
	}, nil
}

// metadataTestEnv serves the metadata routes from a migrated database that
// holds one movie with a file.
type metadataTestEnv struct {
	mux     *http.ServeMux
	movieID int64
}

// newMetadataTestEnv builds the env. tmdbRT nil leaves TMDb unconfigured.
func newMetadataTestEnv(t *testing.T, tmdbRT http.RoundTripper) *metadataTestEnv {
	t.Helper()
	ctx := context.Background()

	db, err := database.Open(filepath.Join(t.TempDir(), "velox.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	var tmdbClient *tmdb.Client
	if tmdbRT != nil {
		tmdbClient = tmdb.NewWithHTTPClient("test-token", &http.Client{Transport: tmdbRT})
	}
	libraryRepo := repository.NewLibraryRepo(db)
	mediaRepo := repository.NewMediaRepo(db)
	mediaFileRepo := repository.NewMediaFileRepo(db)
	metadataSvc := service.NewMetadataService(tmdbClient, nil, libraryRepo, mediaRepo, mediaFileRepo,
		repository.NewSeriesRepo(db), repository.NewSeasonRepo(db), repository.NewEpisodeRepo(db),
		repository.NewGenreRepo(db), repository.NewPersonRepo(db))
	h := NewMetadataHandler(service.NewMediaService(mediaRepo, mediaFileRepo), metadataSvc, storage.NewImageStorage(t.TempDir()))

	lib, err := libraryRepo.Create(ctx, "Movies", model.LibraryTypeMovies, []string{t.TempDir()})
	require.NoError(t, err)
	movie := &model.Media{LibraryID: lib.ID, MediaType: "movie", Title: "Paprika", SortTitle: "Paprika"}
	require.NoError(t, mediaRepo.Create(ctx, movie))
	require.NoError(t, mediaFileRepo.Create(ctx, &model.MediaFile{
		MediaID:     movie.ID,
		FilePath:    filepath.Join(t.TempDir(), "Paprika (2006).mkv"),
		FileSize:    1234,
		Duration:    5400,
		VideoCodec:  "h264",
		AudioCodec:  "aac",
		Container:   "matroska",
		Fingerprint: "1234:paprika",
		IsPrimary:   true,
	}))

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/media/{id}/identify", h.Identify)
	mux.HandleFunc("POST /api/media/{id}/refresh", h.Refresh)
	mux.HandleFunc("PATCH /api/media/{id}/metadata", h.EditMediaMetadata)
	mux.HandleFunc("PATCH /api/series/{id}/metadata", h.EditSeriesMetadata)
	mux.HandleFunc("PATCH /api/episodes/{id}/metadata", h.EditEpisodeMetadata)
	mux.HandleFunc("POST /api/media/{id}/images", h.UploadMediaImage)
	mux.HandleFunc("POST /api/series/{id}/images", h.UploadSeriesImage)
	mux.HandleFunc("DELETE /api/media/{id}/images/{imageType}", h.DeleteMediaImage)
	mux.HandleFunc("GET /api/images/local/{type}/{id}/{filename}", h.ServeLocalImage)
	return &metadataTestEnv{mux: mux, movieID: movie.ID}
}

// metadataUploadBody is a multipart image upload; a nil file leaves out the
// file field.
func metadataUploadBody(t *testing.T, imageType string, file []byte) (body, contentType string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	require.NoError(t, mw.WriteField("image_type", imageType))
	if file != nil {
		fw, err := mw.CreateFormFile("file", "poster.png")
		require.NoError(t, err)
		_, err = fw.Write(file)
		require.NoError(t, err)
	}
	require.NoError(t, mw.Close())
	return buf.String(), mw.FormDataContentType()
}

func metadataTestPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	return buf.Bytes()
}

func TestMetadataHandlerErrors(t *testing.T) {
	t.Parallel()

	down := newMetadataTestEnv(t, tmdbDown{})
	noTMDb := newMetadataTestEnv(t, nil)
	movie := fmt.Sprintf("/api/media/%d", down.movieID)

	poster, posterType := metadataUploadBody(t, "poster", metadataTestPNG(t))
	tooLarge, tooLargeType := metadataUploadBody(t, "poster", make([]byte, maxUploadSize+1))
	logo, logoType := metadataUploadBody(t, "logo", metadataTestPNG(t))
	noFile, noFileType := metadataUploadBody(t, "poster", nil)
	notImage, notImageType := metadataUploadBody(t, "poster", []byte("not an image"))

	tests := []struct {
		name        string
		env         *metadataTestEnv // nil: TMDb down
		method      string
		url         string
		body        string
		contentType string
		status      int
		code        string
		field       string // the errorTrace field of a VALIDATION error
	}{
		{name: "identify: id not a number", method: http.MethodPut, url: "/api/media/abc/identify", body: `{"tmdb_id":603}`,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "id"},
		{name: "identify: body not JSON", method: http.MethodPut, url: movie + "/identify", body: `{`,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "body"},
		{name: "identify: no tmdb_id", method: http.MethodPut, url: movie + "/identify", body: `{}`,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "tmdb_id"},
		{name: "identify: unknown media", method: http.MethodPut, url: "/api/media/999/identify", body: `{"tmdb_id":603}`,
			status: http.StatusNotFound, code: "MEDIA:10001"},
		{name: "identify: TMDb not configured", env: noTMDb, method: http.MethodPut,
			url: fmt.Sprintf("/api/media/%d/identify", noTMDb.movieID), body: `{"tmdb_id":603}`,
			status: http.StatusInternalServerError, code: "METADATA:10001"},
		{name: "identify: TMDb down", method: http.MethodPut, url: movie + "/identify", body: `{"tmdb_id":603}`,
			status: http.StatusInternalServerError, code: "METADATA:10002"},
		{name: "refresh: unknown media", method: http.MethodPost, url: "/api/media/999/refresh",
			status: http.StatusNotFound, code: "MEDIA:10001"},
		{name: "refresh: TMDb down", method: http.MethodPost, url: movie + "/refresh",
			status: http.StatusInternalServerError, code: "METADATA:10002"},
		{name: "edit media: empty title", method: http.MethodPatch, url: movie + "/metadata", body: `{"title":""}`,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "title"},
		{name: "edit media: unknown media", method: http.MethodPatch, url: "/api/media/999/metadata", body: `{"title":"X"}`,
			status: http.StatusNotFound, code: "MEDIA:10001"},
		{name: "edit series: unknown series", method: http.MethodPatch, url: "/api/series/999/metadata", body: `{"title":"X"}`,
			status: http.StatusNotFound, code: "SERIES:10001"},
		{name: "edit episode: unknown episode", method: http.MethodPatch, url: "/api/episodes/999/metadata", body: `{"title":"X"}`,
			status: http.StatusNotFound, code: "SERIES:10003"},
		{name: "upload: unknown media", method: http.MethodPost, url: "/api/media/999/images", body: poster, contentType: posterType,
			status: http.StatusNotFound, code: "MEDIA:10001"},
		{name: "upload: unknown series", method: http.MethodPost, url: "/api/series/999/images", body: poster, contentType: posterType,
			status: http.StatusNotFound, code: "SERIES:10001"},
		{name: "upload: over 10 MB", method: http.MethodPost, url: movie + "/images", body: tooLarge, contentType: tooLargeType,
			status: http.StatusBadRequest, code: "METADATA:10003"},
		{name: "upload: not multipart", method: http.MethodPost, url: movie + "/images", body: `{}`, contentType: "application/json",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "body"},
		{name: "upload: bad image_type", method: http.MethodPost, url: movie + "/images", body: logo, contentType: logoType,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "image_type"},
		{name: "upload: no file", method: http.MethodPost, url: movie + "/images", body: noFile, contentType: noFileType,
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "file"},
		{name: "upload: not an image", method: http.MethodPost, url: movie + "/images", body: notImage, contentType: notImageType,
			status: http.StatusBadRequest, code: "METADATA:10004"},
		{name: "delete image: bad image type", method: http.MethodDelete, url: movie + "/images/logo",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "imageType"},
		{name: "local image: missing", method: http.MethodGet, url: "/api/images/local/media/1/poster.jpg",
			status: http.StatusNotFound, code: "METADATA:10005"},
		{name: "local image: bad type", method: http.MethodGet, url: "/api/images/local/user/1/poster.jpg",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "type"},
		{name: "local image: id not a number", method: http.MethodGet, url: "/api/images/local/media/abc/poster.jpg",
			status: http.StatusBadRequest, code: apperror.CodeValidation, field: "id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := tt.env
			if env == nil {
				env = down
			}
			req := httptest.NewRequest(tt.method, tt.url, strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()
			env.mux.ServeHTTP(w, req)

			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status, resp.Status)
			assert.Equal(t, tt.code, resp.ErrorCode)
			if tt.field != "" {
				require.Len(t, resp.ErrorTrace, 1)
				assert.Equal(t, tt.field, resp.ErrorTrace[0].Field)
			}
			assert.NotContains(t, w.Body.String(), "upstream detail", "provider text must not reach the client")
		})
	}
}

func TestMetadataHandlerUploadImage(t *testing.T) {
	t.Parallel()

	env := newMetadataTestEnv(t, nil)
	body, contentType := metadataUploadBody(t, "poster", metadataTestPNG(t))
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/media/%d/images", env.movieID), strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	env.mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp respWrapper[map[string]string]
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, fmt.Sprintf("local://media/%d/poster.jpg", env.movieID), resp.Data["path"])

	w = httptest.NewRecorder()
	env.mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/images/local/media/%d/poster.jpg", env.movieID), nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "image/jpeg", w.Header().Get("Content-Type"))
}
