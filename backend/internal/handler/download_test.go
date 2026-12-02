package handler

import (
	"fmt"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestDownloadHandlerErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	svc := service.NewDownloadService(repository.NewMediaRepo(f.db), repository.NewMediaFileRepo(f.db), nil, t.TempDir())
	h := NewDownloadHandler(svc, repository.NewEpisodeRepo(f.db))
	const validation = apperror.CodeValidation
	// The fixture movie's only file is local, so it has nothing to download
	// and no downloaded copy.
	movie := map[string]string{"id": fmt.Sprint(f.movie)}

	runPlaybackCases(t, []playbackCase{
		{name: "start: bad id", serve: h.StartDownload, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "start: already local", serve: h.StartDownload, path: movie, status: 500, code: "DOWNLOAD:10001"},
		{name: "start series: bad id", serve: h.StartSeriesDownload, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "delete: bad id", serve: h.DeleteDownload, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "delete: nothing downloaded", serve: h.DeleteDownload, path: movie, status: 500, code: "DOWNLOAD:10002"},
		{name: "delete series: bad id", serve: h.DeleteSeriesDownload, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
	})
}
