package repository

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openCountTestDB opens a migrated database with an admin (user 1), a user
// who may only see library 1 (user 2), libraries 1 and 2 and two genres.
func openCountTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "count.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	_, err = db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash, is_admin) VALUES
			(1, 'admin', 'Admin', 'x', 1), (2, 'kid', 'Kid', 'x', 0);
		INSERT INTO libraries (id, name, path, type) VALUES
			(1, 'Movies', '/movies', 'movies'), (2, 'More', '/more', 'movies');
		INSERT INTO user_library_access (user_id, library_id) VALUES (2, 1);
		INSERT INTO genres (id, name) VALUES (1, 'Drama'), (2, 'Comedy');`)
	require.NoError(t, err)
	return db
}

// The total of a media list counts the media the list holds, whatever the
// filter and page.
func TestMediaRepo_CountFilteredMatchesList(t *testing.T) {
	db := openCountTestDB(t)
	repo := NewMediaRepo(db)
	ctx := context.Background()

	for _, m := range []model.Media{
		{LibraryID: 1, MediaType: "movie", Title: "Alpha", SortTitle: "Alpha", ReleaseDate: "2020-01-01"},
		{LibraryID: 1, MediaType: "movie", Title: "Bravo", SortTitle: "Bravo", ReleaseDate: "2021-05-01"},
		{LibraryID: 1, MediaType: "episode", Title: "Bravo Pilot", SortTitle: "Bravo Pilot", ReleaseDate: "2021-06-01"},
		{LibraryID: 2, MediaType: "movie", Title: "Charlie", SortTitle: "Charlie", ReleaseDate: "2021-07-01"},
	} {
		require.NoError(t, repo.Create(ctx, &m))
	}
	// Alpha has two genres, which must not count it twice.
	_, err := db.Exec(`INSERT INTO media_genres (media_id, genre_id) VALUES (1, 1), (1, 2), (4, 1)`)
	require.NoError(t, err)

	tests := []struct {
		name   string
		filter model.MediaListFilter
		want   int
	}{
		{"all", model.MediaListFilter{}, 4},
		{"library", model.MediaListFilter{LibraryID: 1}, 3},
		{"visible to the user", model.MediaListFilter{AccessUserID: 2}, 3},
		{"type", model.MediaListFilter{MediaType: "movie"}, 3},
		{"search", model.MediaListFilter{Search: "bravo"}, 2},
		{"genre", model.MediaListFilter{Genre: "Drama"}, 2},
		{"year", model.MediaListFilter{Year: "2021"}, 3},
		{"start char", model.MediaListFilter{StartChar: "B"}, 3},
		{"combined", model.MediaListFilter{AccessUserID: 2, MediaType: "movie", Year: "2021"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := repo.ListFiltered(ctx, tt.filter)
			require.NoError(t, err)
			assert.Len(t, list, tt.want)

			page := tt.filter
			page.Limit, page.Offset = 1, 1
			total, err := repo.CountFiltered(ctx, page)
			require.NoError(t, err)
			assert.Equal(t, tt.want, total)
		})
	}
}
