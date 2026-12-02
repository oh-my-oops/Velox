package repository_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationRepo_CountByUserMatchesList(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "notifications.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))
	_, err = db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x')`)
	require.NoError(t, err)

	repo := repository.NewNotificationRepo(db)
	user1, user2 := int64(1), int64(2)
	for _, n := range []struct {
		user *int64
		read bool
	}{{&user1, false}, {&user1, false}, {&user1, true}, {&user2, false}} {
		require.NoError(t, repo.Create(ctx, &model.Notification{
			UserID: n.user, Type: model.NotificationScanComplete, Title: "Scan Complete", Data: json.RawMessage(`{}`), Read: n.read,
		}))
	}

	tests := []struct {
		name   string
		filter model.NotificationFilter
		want   int
	}{
		{"user", model.NotificationFilter{UserID: &user1}, 3},
		{"user unread", model.NotificationFilter{UserID: &user1, UnreadOnly: true}, 2},
		{"other user", model.NotificationFilter{UserID: &user2}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, err := repo.GetByUser(ctx, tt.filter)
			require.NoError(t, err)
			tt.filter.Limit, tt.filter.Offset = 1, 1
			n, err := repo.CountByUser(ctx, tt.filter)
			require.NoError(t, err)
			assert.Len(t, items, tt.want)
			assert.Equal(t, tt.want, n)
		})
	}
}
