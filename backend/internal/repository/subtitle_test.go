package repository

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testUserAlice = int64(1)
	testUserBob   = int64(2)
)

func setupSubtitleTestDB(t *testing.T) (*sql.DB, *SubtitleRepo) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file::memory:?_foreign_keys=on")
	require.NoError(t, err)

	// Mirrors migration 006 + the columns added by migrations 047 and 048.
	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL
	);

	CREATE TABLE media_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_path TEXT DEFAULT ''
	);

	CREATE TABLE subtitles (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		media_file_id   INTEGER NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
		language        TEXT DEFAULT '',
		codec           TEXT DEFAULT '',
		title           TEXT DEFAULT '',
		is_embedded     INTEGER DEFAULT 1,
		stream_index    INTEGER DEFAULT -1,
		file_path       TEXT DEFAULT '',
		is_forced       INTEGER DEFAULT 0,
		is_default      INTEGER DEFAULT 0,
		is_sdh          INTEGER DEFAULT 0,
		uploaded_by     INTEGER REFERENCES users(id) ON DELETE CASCADE,
		is_shared       INTEGER NOT NULL DEFAULT 0,
		created_at      TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX idx_sub_uploaded_by ON subtitles(uploaded_by);

	INSERT INTO users (id, username) VALUES (1, 'alice'), (2, 'bob');
	INSERT INTO media_files (id, file_path) VALUES (10, '/media/movie.mkv');
	`
	_, err = db.Exec(schema)
	require.NoError(t, err)

	t.Cleanup(func() { _ = db.Close() })
	return db, NewSubtitleRepo(db)
}

// seedVisibilityFixture inserts one public subtitle, one private upload for each
// of alice and bob, and one upload bob shared with everyone, all on the same
// media file.
func seedVisibilityFixture(t *testing.T, repo *SubtitleRepo) {
	t.Helper()
	ctx := context.Background()

	alice, bob := testUserAlice, testUserBob
	subs := []*model.Subtitle{
		{MediaFileID: 10, Language: "en", Codec: "subrip", Title: "public", StreamIndex: -1, FilePath: "/subs/public.srt"},
		{MediaFileID: 10, Language: "vi", Codec: "subrip", Title: "alice", StreamIndex: -1, FilePath: "/subs/alice.srt", UploadedBy: &alice, CreatedAt: "2026-08-15T10:00:00Z"},
		{MediaFileID: 10, Language: "fr", Codec: "subrip", Title: "bob", StreamIndex: -1, FilePath: "/subs/bob.srt", UploadedBy: &bob, CreatedAt: "2026-08-15T11:00:00Z"},
		{MediaFileID: 10, Language: "de", Codec: "subrip", Title: "bob-shared", StreamIndex: -1, FilePath: "/subs/bob-shared.srt", UploadedBy: &bob, IsShared: true, CreatedAt: "2026-08-15T12:00:00Z"},
	}
	for _, s := range subs {
		require.NoError(t, repo.Create(ctx, s))
	}
}

func titlesOf(subs []model.Subtitle) []string {
	out := make([]string, 0, len(subs))
	for _, s := range subs {
		out = append(out, s.Title)
	}
	return out
}

func TestListByMediaFileID_Visibility(t *testing.T) {
	tests := []struct {
		name   string
		userID int64
		want   []string
	}{
		{name: "owner sees public, shared and own upload", userID: testUserAlice, want: []string{"public", "bob-shared", "alice"}},
		{name: "sharer sees public and both of their own", userID: testUserBob, want: []string{"public", "bob-shared", "bob"}},
		// The query takes no admin flag, so an administrator is just another
		// user here: a private upload is not theirs to read.
		{name: "stranger sees public and shared only", userID: 999, want: []string{"public", "bob-shared"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, repo := setupSubtitleTestDB(t)
			seedVisibilityFixture(t, repo)

			got, err := repo.ListByMediaFileID(context.Background(), 10, tt.userID)
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, titlesOf(got))
		})
	}
}

func TestListSystemByMediaFileID_ExcludesUploads(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	seedVisibilityFixture(t, repo)

	got, err := repo.ListSystemByMediaFileID(context.Background(), 10)
	require.NoError(t, err)

	// Background jobs (auto-translate, auto-download) run on this list. Shared
	// uploads are excluded too: a user must not be able to suppress the server's
	// own downloads or seed a translation with a file nobody vetted.
	assert.Equal(t, []string{"public"}, titlesOf(got))
}

func TestCreateAndGet_RoundTripsUploadedBy(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	ctx := context.Background()

	alice := testUserAlice
	sub := &model.Subtitle{
		MediaFileID: 10, Language: "vi", Codec: "subrip", StreamIndex: -1,
		FilePath: "/subs/a.srt", UploadedBy: &alice, CreatedAt: "2026-08-15T10:00:00Z",
	}
	require.NoError(t, repo.Create(ctx, sub))
	require.NotZero(t, sub.ID)

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	require.NotNil(t, got.UploadedBy)
	assert.Equal(t, testUserAlice, *got.UploadedBy)
	assert.Equal(t, "2026-08-15T10:00:00Z", got.CreatedAt)
}

func TestCreateAndGet_RoundTripsIsShared(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	ctx := context.Background()

	alice := testUserAlice
	sub := &model.Subtitle{
		MediaFileID: 10, Language: "vi", Codec: "subrip", StreamIndex: -1,
		FilePath: "/subs/shared.srt", UploadedBy: &alice, IsShared: true,
	}
	require.NoError(t, repo.Create(ctx, sub))

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	assert.True(t, got.IsShared)
	require.NotNil(t, got.UploadedBy, "sharing must not erase who owns the upload")
	assert.Equal(t, testUserAlice, *got.UploadedBy)
}

func TestCreateAndGet_UploadIsPrivateByDefault(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	ctx := context.Background()

	alice := testUserAlice
	sub := &model.Subtitle{
		MediaFileID: 10, Language: "vi", Codec: "subrip", StreamIndex: -1,
		FilePath: "/subs/a.srt", UploadedBy: &alice,
	}
	require.NoError(t, repo.Create(ctx, sub))

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	assert.False(t, got.IsShared, "an upload must never be shared unless asked for")
}

func TestCreateAndGet_PublicSubtitleHasNilUploader(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	ctx := context.Background()

	sub := &model.Subtitle{MediaFileID: 10, Language: "en", Codec: "subrip", StreamIndex: -1, FilePath: "/subs/p.srt"}
	require.NoError(t, repo.Create(ctx, sub))

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	assert.Nil(t, got.UploadedBy, "a subtitle with no uploader must stay public")
}

func TestUpdate_CannotTransferOwnership(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	ctx := context.Background()

	alice, bob := testUserAlice, testUserBob
	sub := &model.Subtitle{
		MediaFileID: 10, Language: "vi", Codec: "subrip", StreamIndex: -1,
		FilePath: "/subs/a.srt", UploadedBy: &alice,
	}
	require.NoError(t, repo.Create(ctx, sub))

	// Attempt to reassign the upload to bob through the generic update path.
	sub.UploadedBy = &bob
	sub.Title = "renamed"
	require.NoError(t, repo.Update(ctx, sub))

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	assert.Equal(t, "renamed", got.Title, "ordinary fields should still update")
	require.NotNil(t, got.UploadedBy)
	assert.Equal(t, testUserAlice, *got.UploadedBy, "ownership must not be transferable via Update")
}

func TestCountUploadsByUser(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	seedVisibilityFixture(t, repo)
	ctx := context.Background()

	n, err := repo.CountUploadsByUser(ctx, 10, testUserAlice)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	n, err = repo.CountUploadsByUser(ctx, 10, 999)
	require.NoError(t, err)
	assert.Equal(t, 0, n, "public subtitles must not count toward anyone's quota")
}

func TestListUploadPathsByUser(t *testing.T) {
	_, repo := setupSubtitleTestDB(t)
	seedVisibilityFixture(t, repo)

	paths, err := repo.ListUploadPathsByUser(context.Background(), testUserAlice)
	require.NoError(t, err)
	assert.Equal(t, []string{"/subs/alice.srt"}, paths)
}

func TestDeletingUserCascadesTheirUploads(t *testing.T) {
	db, repo := setupSubtitleTestDB(t)
	seedVisibilityFixture(t, repo)
	ctx := context.Background()

	_, err := db.Exec("DELETE FROM users WHERE id = ?", testUserAlice)
	require.NoError(t, err)

	got, err := repo.ListByMediaFileID(ctx, 10, testUserBob)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"public", "bob", "bob-shared"}, titlesOf(got),
		"alice's upload row should cascade away with her account")
}
