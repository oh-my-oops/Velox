package repository

import (
	"context"
	"testing"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The total of the activity log counts the entries the list holds, whatever
// the filter and page.
func TestActivityRepo_CountMatchesList(t *testing.T) {
	db := openCountTestDB(t)
	repo := NewActivityRepo(db)
	ctx := context.Background()

	_, err := db.Exec(`INSERT INTO activity_log (user_id, action, created_at) VALUES
		(1, 'login', '2026-01-01 10:00:00'),
		(1, 'playback_start', '2026-01-02 10:00:00'),
		(2, 'login', '2026-01-03 10:00:00'),
		(2, 'login', '2026-01-04 10:00:00')`)
	require.NoError(t, err)

	kid := int64(2)
	tests := []struct {
		name   string
		filter model.ActivityFilter
		want   int
	}{
		{"all", model.ActivityFilter{}, 4},
		{"user", model.ActivityFilter{UserID: &kid}, 2},
		{"action", model.ActivityFilter{Action: "login"}, 3},
		{"from", model.ActivityFilter{From: "2026-01-02"}, 3},
		{"to", model.ActivityFilter{To: "2026-01-02 23:59:59"}, 2},
		{"combined", model.ActivityFilter{UserID: &kid, Action: "login", From: "2026-01-04"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := repo.List(ctx, tt.filter)
			require.NoError(t, err)
			assert.Len(t, list, tt.want)

			page := tt.filter
			page.Limit, page.Offset = 1, 1
			total, err := repo.Count(ctx, page)
			require.NoError(t, err)
			assert.Equal(t, tt.want, total)
		})
	}
}
