package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestMediaHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	h := NewMediaHandler(service.NewMediaService(repository.NewMediaRepo(db), repository.NewMediaFileRepo(db)))

	runLibErrCases(t, []libErrCase{
		{"get: bad id", h.Get, libReq("GET", "/api/media/x", "", "id", "x"), 400, apperror.CodeValidation},
		{"get: missing", h.Get, libReq("GET", "/api/media/99", "", "id", "99"), 404, "MEDIA:10001"},
		{"files: bad id", h.GetWithFiles, libReq("GET", "/api/media/x/files", "", "id", "x"), 400, apperror.CodeValidation},
		{"files: missing", h.GetWithFiles, libReq("GET", "/api/media/99/files", "", "id", "99"), 404, "MEDIA:10001"},
		{"versions: bad id", h.GetVersions, libReq("GET", "/api/media/x/versions", "", "id", "x"), 400, apperror.CodeValidation},
		{"versions: missing", h.GetVersions, libReq("GET", "/api/media/99/versions", "", "id", "99"), 404, "MEDIA:10001"},
	})
}

func TestMediaHandler_ListPages(t *testing.T) {
	db := openLibTestDB(t)
	ctx := context.Background()
	libs := repository.NewLibraryRepo(db)
	lib, err := libs.Create(ctx, "Movies", model.LibraryTypeMovies, []string{t.TempDir()})
	require.NoError(t, err)
	media := repository.NewMediaRepo(db)
	for _, title := range []string{"A", "B", "C", "D", "E"} {
		require.NoError(t, media.Create(ctx, &model.Media{LibraryID: lib.ID, MediaType: "movie", Title: title, SortTitle: title}))
	}
	require.NoError(t, media.Create(ctx, &model.Media{LibraryID: lib.ID, MediaType: "episode", Title: "Pilot", SortTitle: "Pilot"}))

	h := NewMediaHandler(service.NewMediaService(media, repository.NewMediaFileRepo(db)))

	tests := []struct {
		name   string
		query  string
		titles []string
		page   pagination
	}{
		{"first page", "?type=movie&page=1&pageSize=2", []string{"A", "B"}, pagination{Page: 1, PageSize: 2, TotalPages: 3, Total: 5}},
		{"last page", "?type=movie&page=3&pageSize=2", []string{"E"}, pagination{Page: 3, PageSize: 2, TotalPages: 3, Total: 5}},
		{"old limit and offset", "?type=movie&limit=2&offset=2", []string{"C", "D"}, pagination{Page: 2, PageSize: 2, TotalPages: 3, Total: 5}},
		{"default page size", "?type=movie", []string{"A", "B", "C", "D", "E"}, pagination{Page: 1, PageSize: 50, TotalPages: 1, Total: 5}},
		{"limit 0 gets the default", "?type=movie&limit=0", []string{"A", "B", "C", "D", "E"}, pagination{Page: 1, PageSize: 50, TotalPages: 1, Total: 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.List(w, libReq("GET", "/api/media"+tt.query, ""))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			var got struct {
				Data       []model.MediaListItem `json:"data"`
				Pagination pagination            `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			titles := make([]string, len(got.Data))
			for i, m := range got.Data {
				titles[i] = m.Title
			}
			assert.Equal(t, tt.titles, titles)
			assert.Equal(t, tt.page, got.Pagination)
		})
	}
}
