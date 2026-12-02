package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestMarkerAdminHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	markers := service.NewMarkerService(repository.NewMediaMarkerRepo(db), repository.NewMediaFileRepo(db),
		repository.NewAudioFingerprintRepo(db), repository.NewEpisodeRepo(db), repository.NewSeasonRepo(db), nil)
	h := NewMarkerAdminHandler(markers)

	// The database has one connection: holding it keeps the library run
	// below from finishing while the cases run.
	tx, err := db.Begin()
	require.NoError(t, err)
	w := httptest.NewRecorder()
	h.BackfillMarkers(w, libReq("POST", "/api/admin/markers/backfill", `{"library_id":1}`))
	require.Equal(t, http.StatusAccepted, w.Code, w.Body.String())

	backfill := func(body string) *http.Request { return libReq("POST", "/api/admin/markers/backfill", body) }
	detect := func(body string) *http.Request { return libReq("POST", "/api/admin/markers/detect", body) }
	runLibErrCases(t, []libErrCase{
		{"backfill: body not JSON", h.BackfillMarkers, backfill("{"), 400, apperror.CodeValidation},
		{"backfill: nothing to do", h.BackfillMarkers, backfill(`{}`), 400, apperror.CodeValidation},
		{"backfill: already running", h.BackfillMarkers, backfill(`{"library_id":1}`), 409, "ADMIN:10004"},
		{"detect: body not JSON", h.DetectWithDetector, detect("{"), 400, apperror.CodeValidation},
		{"detect: no file_id", h.DetectWithDetector, detect(`{"detector_name":"fingerprint"}`), 400, apperror.CodeValidation},
		{"detect: no detector_name", h.DetectWithDetector, detect(`{"file_id":1}`), 400, apperror.CodeValidation},
	})

	require.NoError(t, tx.Rollback())
	require.Eventually(t, func() bool { return !markers.IsDetecting() }, 5*time.Second, 10*time.Millisecond)
}
