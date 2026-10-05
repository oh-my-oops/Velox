package handler

import "testing"

func TestAdminHandler_SyncOphimWithoutScanner(t *testing.T) {
	h := NewAdminHandler(nil, nil, nil)

	runLibErrCases(t, []libErrCase{
		{"no ophim scanner", h.SyncOphim, libReq("POST", "/api/admin/ophim/sync", ""), 501, "ADMIN:10001"},
	})
}
