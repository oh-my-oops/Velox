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

func newLibSeriesHandler(t *testing.T) (*SeriesHandler, *repository.SeriesRepo, int64) {
	t.Helper()
	db := openLibTestDB(t)
	lib, err := repository.NewLibraryRepo(db).Create(context.Background(), "Shows", model.LibraryTypeTVShows, []string{t.TempDir()})
	require.NoError(t, err)
	repo := repository.NewSeriesRepo(db)
	svc := service.NewSeriesService(repo, repository.NewSeasonRepo(db), repository.NewEpisodeRepo(db), repository.NewMediaFileRepo(db))
	return NewSeriesHandler(svc), repo, lib.ID
}

func TestSeriesHandler_Errors(t *testing.T) {
	h, _, _ := newLibSeriesHandler(t)

	runLibErrCases(t, []libErrCase{
		{"get: bad id", h.GetSeries, libReq("GET", "/api/series/x", "", "id", "x"), 400, apperror.CodeValidation},
		{"get: missing", h.GetSeries, libReq("GET", "/api/series/99", "", "id", "99"), 404, "SERIES:10001"},
		{"search: no query", h.SearchSeries, libReq("GET", "/api/series/search", ""), 400, apperror.CodeValidation},
		{"seasons: bad id", h.ListSeasons, libReq("GET", "/api/series/x/seasons", "", "id", "x"), 400, apperror.CodeValidation},
		{"episodes: bad season id", h.ListEpisodes, libReq("GET", "/api/series/1/seasons/x/episodes", "", "id", "1", "seasonId", "x"), 400, apperror.CodeValidation},
	})
}

func TestSeriesHandler_ListPages(t *testing.T) {
	h, repo, libID := newLibSeriesHandler(t)
	for _, title := range []string{"A", "B", "C"} {
		require.NoError(t, repo.Create(context.Background(), &model.Series{LibraryID: libID, Title: title, SortTitle: title}))
	}

	tests := []struct {
		name   string
		query  string
		titles []string
		page   pagination
	}{
		{"first page", "?page=1&pageSize=2", []string{"A", "B"}, pagination{Page: 1, PageSize: 2, TotalPages: 2, Total: 3}},
		{"last page", "?page=2&pageSize=2", []string{"C"}, pagination{Page: 2, PageSize: 2, TotalPages: 2, Total: 3}},
		{"old limit and offset", "?limit=1&offset=1", []string{"B"}, pagination{Page: 2, PageSize: 1, TotalPages: 3, Total: 3}},
		{"search", "?search=b&pageSize=2", []string{"B"}, pagination{Page: 1, PageSize: 2, TotalPages: 1, Total: 1}},
		{"limit 0 lists all", "?limit=0", []string{"A", "B", "C"}, pagination{Page: 1, PageSize: 3, TotalPages: 1, Total: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ListSeries(w, libReq("GET", "/api/series"+tt.query, ""))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			var got struct {
				Data       []model.SeriesListItem `json:"data"`
				Pagination pagination             `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			titles := make([]string, len(got.Data))
			for i, s := range got.Data {
				titles[i] = s.Title
			}
			assert.Equal(t, tt.titles, titles)
			assert.Equal(t, tt.page, got.Pagination)
		})
	}
}
