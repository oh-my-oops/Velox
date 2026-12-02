package handler

import (
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
)

func TestPretranscodeHandler_Errors(t *testing.T) {
	h := NewPretranscodeHandler(nil) // every case fails before the service

	runLibErrCases(t, []libErrCase{
		{"estimate: no library_id", h.Estimate, libReq("GET", "/api/admin/pretranscode/estimate", ""), 400, apperror.CodeValidation},
		{"toggle: bad id", h.ToggleProfile, libReq("PUT", "/api/admin/pretranscode/profiles/x", `{"enabled":true}`, "id", "x"), 400, apperror.CodeValidation},
		{"toggle: body not JSON", h.ToggleProfile, libReq("PUT", "/api/admin/pretranscode/profiles/1", "{", "id", "1"), 400, apperror.CodeValidation},
		{"settings: body not JSON", h.UpdateSettings, libReq("PUT", "/api/admin/settings/pretranscode", "{"), 400, apperror.CodeValidation},
	})
}
