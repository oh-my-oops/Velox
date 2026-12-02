package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/cloudstorage"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// addCloudTestMedia saves a movie of the library whose primary file is at path
// and returns the movie's ID.
func addCloudTestMedia(t *testing.T, db *sql.DB, libraryID int64, path string) int64 {
	t.Helper()
	ctx := context.Background()
	media := &model.Media{LibraryID: libraryID, MediaType: "movie", Title: filepath.Base(path)}
	require.NoError(t, repository.NewMediaRepo(db).Create(ctx, media))
	require.NoError(t, repository.NewMediaFileRepo(db).Create(ctx, &model.MediaFile{MediaID: media.ID, FilePath: path, IsPrimary: true}))
	return media.ID
}

func TestStreamURLHandlerErrors(t *testing.T) {
	db, adminID := newCloudTestDB(t)
	ctx := context.Background()
	libraries := repository.NewLibraryRepo(db)
	providers := repository.NewStorageProviderRepo(db)
	streamSvc := service.NewStreamService(repository.NewMediaFileRepo(db), repository.NewAudioTrackRepo(db), nil)
	h := NewStreamURLHandler(nil, streamSvc).
		WithCloud(libraries, repository.NewMediaRepo(db), providers, newCloudTestRegistry(t), cloudTestKey)
	off := NewStreamURLHandler(nil, streamSvc)

	id := func(n int64) string { return strconv.FormatInt(n, 10) }

	local, err := libraries.Create(ctx, "Movies", model.LibraryTypeMovies, []string{t.TempDir()})
	require.NoError(t, err)
	localMedia := id(addCloudTestMedia(t, db, local.ID, "/movies/local.mkv"))
	noFiles := &model.Media{LibraryID: local.ID, MediaType: "movie", Title: "No files"}
	require.NoError(t, repository.NewMediaRepo(db).Create(ctx, noFiles))

	// No driver is registered for gdrive.
	gdriveProvider := addCloudTestProvider(t, db, adminID, "gdrive", cloudstorage.Credentials{Email: "g@example.com"})
	gdrive, err := libraries.CreateCloud(ctx, "Drive", model.LibraryTypeMovies, gdriveProvider, "https://drive.example.com/folder/1")
	require.NoError(t, err)
	gdriveMedia := id(addCloudTestMedia(t, db, gdrive.ID, "gdrive://FILE1"))

	// Deleting a provider unlinks its libraries, so only a database edited
	// with foreign keys off has a library whose provider is gone.
	goneProvider := addCloudTestProvider(t, db, adminID, "fshare", cloudstorage.Credentials{Email: "f@example.com"})
	orphan, err := libraries.CreateCloud(ctx, "Orphan", model.LibraryTypeMovies, goneProvider, "https://www.fshare.vn/folder/ORPHAN")
	require.NoError(t, err)
	orphanMedia := id(addCloudTestMedia(t, db, orphan.ID, "fshare://ORPHAN1"))
	for _, q := range []string{"PRAGMA foreign_keys = OFF", "DELETE FROM storage_providers WHERE id = " + id(goneProvider), "PRAGMA foreign_keys = ON"} {
		_, err := db.Exec(q)
		require.NoError(t, err)
	}

	const validation = apperror.CodeValidation
	tests := []struct {
		name    string
		handler http.HandlerFunc
		id      string
		userID  int64
		status  int
		code    string
		field   string
	}{
		{"url, bad id", h.Create, "abc", adminID, http.StatusBadRequest, validation, "id"},
		{"url, signed out", h.Create, localMedia, 0, http.StatusUnauthorized, "AUTH:10003", ""},
		{"url, unknown media", h.Create, "999", adminID, http.StatusNotFound, "MEDIA:10001", ""},
		{"url, no driver for the provider type", h.Create, gdriveMedia, adminID, http.StatusFailedDependency, "CLOUD:10005", ""},
		{"url, provider of the library gone", h.Create, orphanMedia, adminID, http.StatusFailedDependency, "CLOUD:10004", ""},

		{"probe, bad id", h.CloudProbe, "abc", adminID, http.StatusBadRequest, validation, "id"},
		{"probe, cloud off", off.CloudProbe, localMedia, adminID, http.StatusNotFound, "CLOUD:10002", ""},
		{"probe, media without files", h.CloudProbe, id(noFiles.ID), adminID, http.StatusNotFound, "MEDIA:10001", ""},
		{"probe, local file", h.CloudProbe, localMedia, adminID, http.StatusBadRequest, "CLOUD:10014", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, cloudTestRequest(tt.id, "", tt.userID))
			assertCloudTestError(t, w, tt.status, tt.code, tt.field)
		})
	}
}
