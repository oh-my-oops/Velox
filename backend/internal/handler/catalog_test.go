package handler

import (
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
)

func TestCatalogHandler_Errors(t *testing.T) {
	h := NewCatalogHandler(nil) // every case fails before the service

	runLibErrCases(t, []libErrCase{
		{"media genres: bad id", h.ListMediaGenres, libReq("GET", "/api/media/x/genres", "", "id", "x"), 400, apperror.CodeValidation},
		{"media credits: bad id", h.ListMediaCredits, libReq("GET", "/api/media/x/credits", "", "id", "x"), 400, apperror.CodeValidation},
		{"series genres: bad id", h.ListSeriesGenres, libReq("GET", "/api/series/x/genres", "", "id", "x"), 400, apperror.CodeValidation},
		{"series credits: bad id", h.ListSeriesCredits, libReq("GET", "/api/series/x/credits", "", "id", "x"), 400, apperror.CodeValidation},
		{"search: no query", h.Search, libReq("GET", "/api/search", ""), 400, apperror.CodeValidation},
	})
}
