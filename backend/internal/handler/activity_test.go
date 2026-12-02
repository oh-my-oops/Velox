package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestActivityHandler_ListPages(t *testing.T) {
	db := openLibTestDB(t)
	_, err := db.Exec(`INSERT INTO activity_log (user_id, action, created_at) VALUES
		(1, 'login', '2026-01-01 10:00:00'),
		(1, 'login', '2026-01-02 10:00:00'),
		(1, 'login', '2026-01-03 10:00:00'),
		(1, 'library_scan', '2026-01-04 10:00:00')`)
	require.NoError(t, err)

	svc := service.NewActivityService(repository.NewActivityRepo(db))
	t.Cleanup(svc.Close)
	h := NewActivityHandler(svc)

	tests := []struct {
		name  string
		query string
		days  []string
		page  pagination
	}{
		{"first page", "?action=login&page=1&pageSize=2", []string{"2026-01-03", "2026-01-02"}, pagination{Page: 1, PageSize: 2, TotalPages: 2, Total: 3}},
		{"last page", "?action=login&page=2&pageSize=2", []string{"2026-01-01"}, pagination{Page: 2, PageSize: 2, TotalPages: 2, Total: 3}},
		{"old limit and offset", "?limit=3&offset=3", []string{"2026-01-01"}, pagination{Page: 2, PageSize: 3, TotalPages: 2, Total: 4}},
		{"default page size", "?action=login", []string{"2026-01-03", "2026-01-02", "2026-01-01"}, pagination{Page: 1, PageSize: 50, TotalPages: 1, Total: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.List(w, libReq("GET", "/api/admin/activity"+tt.query, ""))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			var got struct {
				Data       []model.ActivityLog `json:"data"`
				Pagination pagination          `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			days := make([]string, len(got.Data))
			for i, a := range got.Data {
				days[i] = a.CreatedAt[:10]
			}
			assert.Equal(t, tt.days, days)
			assert.Equal(t, tt.page, got.Pagination)
		})
	}
}
