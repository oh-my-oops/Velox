package service

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	uploadTestAlice = int64(1)
	uploadTestBob   = int64(2)
	uploadTestMedia = int64(100)
)

// validSRT is the smallest input that satisfies both the extension check and the
// cue-parsing check.
const validSRT = "1\n00:00:01,000 --> 00:00:04,000\nHello there\n\n2\n00:00:05,000 --> 00:00:08,000\nSecond line\n"

func setupUploadTestService(t *testing.T) (*SubtitleService, string) {
	t.Helper()

	db, err := sql.Open("sqlite3", "file::memory:?_foreign_keys=on")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL
	);
	CREATE TABLE libraries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		media_type TEXT NOT NULL,
		paths TEXT NOT NULL DEFAULT '[]'
	);
	CREATE TABLE media (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		library_id INTEGER NOT NULL REFERENCES libraries(id),
		media_type TEXT NOT NULL,
		title TEXT NOT NULL,
		sort_title TEXT NOT NULL
	);
	CREATE TABLE media_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
		file_path TEXT NOT NULL UNIQUE,
		file_size INTEGER DEFAULT 0,
		duration REAL DEFAULT 0,
		width INTEGER DEFAULT 0,
		height INTEGER DEFAULT 0,
		video_codec TEXT DEFAULT '',
		video_profile TEXT DEFAULT '',
		video_level INTEGER DEFAULT 0,
		video_fps REAL DEFAULT 0,
		audio_codec TEXT DEFAULT '',
		container TEXT DEFAULT '',
		bitrate INTEGER DEFAULT 0,
		is_hdr INTEGER NOT NULL DEFAULT 0,
		dv_profile INTEGER NOT NULL DEFAULT 0,
		color_transfer TEXT NOT NULL DEFAULT '',
		color_primaries TEXT NOT NULL DEFAULT '',
		fingerprint TEXT DEFAULT '',
		is_primary INTEGER DEFAULT 1,
		added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_verified_at DATETIME DEFAULT CURRENT_TIMESTAMP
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

	INSERT INTO users (id, username) VALUES (1, 'alice'), (2, 'bob');
	INSERT INTO libraries (id, name, media_type) VALUES (1, 'Movies', 'movie');
	INSERT INTO media (id, library_id, media_type, title, sort_title) VALUES (100, 1, 'movie', 'Test', 'test');
	INSERT INTO media_files (id, media_id, file_path, is_primary) VALUES (500, 100, '/library/movie.mkv', 1);
	`
	_, err = db.Exec(schema)
	require.NoError(t, err)

	cacheDir := t.TempDir()
	svc := NewSubtitleService(db,
		repository.NewSubtitleRepo(db),
		repository.NewMediaFileRepo(db),
		repository.NewMediaRepo(db),
		nil,
	)
	svc.SetCacheDir(cacheDir)
	return svc, cacheDir
}

func srtUpload(name string) SubtitleUploadRequest {
	return SubtitleUploadRequest{
		Filename: name,
		Data:     []byte(validSRT),
		Language: "vi",
	}
}

func TestUploadSubtitle_StoresPrivateSubtitle(t *testing.T) {
	svc, cacheDir := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("vietsub.srt"))
	require.NoError(t, err)

	assert.Equal(t, "subrip", sub.Codec)
	assert.Equal(t, "vi", sub.Language)
	assert.False(t, sub.IsEmbedded)
	assert.Equal(t, -1, sub.StreamIndex)
	assert.False(t, sub.IsDefault, "an upload must not silently become the default track")
	require.NotNil(t, sub.UploadedBy)
	assert.Equal(t, uploadTestAlice, *sub.UploadedBy)
	assert.False(t, sub.IsShared, "an upload stays private unless sharing was requested")
	assert.NotEmpty(t, sub.CreatedAt)

	// File landed inside the upload directory, not next to the library file.
	assert.True(t, strings.HasPrefix(sub.FilePath, filepath.Join(cacheDir, "uploaded")),
		"upload should be stored under the upload dir, got %s", sub.FilePath)
	written, err := os.ReadFile(sub.FilePath)
	require.NoError(t, err)
	assert.Equal(t, validSRT, string(written))
}

func TestUploadSubtitle_HonoursSharing(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	req := srtUpload("shared.srt")
	req.IsShared = true

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, req)
	require.NoError(t, err)

	assert.True(t, sub.IsShared)
	require.NotNil(t, sub.UploadedBy, "sharing publishes the file but keeps the owner")
	assert.Equal(t, uploadTestAlice, *sub.UploadedBy)
}

func TestUploadSubtitle_GivesEachUploadAUniquePath(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	// Same filename from two users must not collide: subtitles has a unique
	// index on (media_file_id, file_path) for external subtitles.
	first, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("vietsub.srt"))
	require.NoError(t, err)
	second, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestBob, srtUpload("vietsub.srt"))
	require.NoError(t, err)

	assert.NotEqual(t, first.FilePath, second.FilePath)
}

func TestUploadSubtitle_ConvertsVietnameseEncodingToUTF8(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	// "Tôi rất vui" in Windows-1258 inside an otherwise ASCII cue.
	var data []byte
	data = append(data, "1\n00:00:01,000 --> 00:00:04,000\n"...)
	data = append(data, 'T', 0xF4, 'i', ' ', 'r', 0xE2, 0xEC, 't', ' ', 'v', 'u', 'i')
	data = append(data, "\n"...)

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, SubtitleUploadRequest{
		Filename: "vi.srt", Data: data, Language: "vi",
	})
	require.NoError(t, err)

	written, err := os.ReadFile(sub.FilePath)
	require.NoError(t, err)
	assert.Contains(t, string(written), "Tôi rất vui",
		"Windows-1258 upload should be stored as readable UTF-8")
}

func TestUploadSubtitle_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     SubtitleUploadRequest
		wantErr error
	}{
		{
			name:    "rejects unsupported extension",
			req:     SubtitleUploadRequest{Filename: "subs.ass", Data: []byte(validSRT), Language: "vi"},
			wantErr: subtitleerr.BadExtension(),
		},
		{
			name:    "rejects executable renamed to .srt",
			req:     SubtitleUploadRequest{Filename: "evil.srt", Data: []byte("MZ\x90\x00\x03binary"), Language: "vi"},
			wantErr: subtitleerr.NotText(),
		},
		{
			name:    "rejects an HTML error page",
			req:     SubtitleUploadRequest{Filename: "subs.srt", Data: []byte("<!DOCTYPE html><html><head></head><body>nope</body></html>"), Language: "vi"},
			wantErr: subtitleerr.NotText(),
		},
		{
			name:    "rejects text without any cue",
			req:     SubtitleUploadRequest{Filename: "notes.srt", Data: []byte("just some prose with no timings at all"), Language: "vi"},
			wantErr: subtitleerr.NotText(),
		},
		{
			name:    "rejects an empty file",
			req:     SubtitleUploadRequest{Filename: "empty.srt", Data: nil, Language: "vi"},
			wantErr: subtitleerr.NotText(),
		},
		{
			name:    "rejects a file over the size cap",
			req:     SubtitleUploadRequest{Filename: "huge.srt", Data: make([]byte, MaxSubtitleUploadBytes+1), Language: "vi"},
			wantErr: subtitleerr.TooLarge(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, cacheDir := setupUploadTestService(t)

			_, err := svc.UploadSubtitle(context.Background(), uploadTestMedia, uploadTestAlice, tt.req)
			require.ErrorIs(t, err, tt.wantErr)

			// A rejected upload must not leave anything on disk.
			entries, _ := os.ReadDir(filepath.Join(cacheDir, "uploaded"))
			assert.Empty(t, entries, "rejected upload should not write a file")
		})
	}
}

func TestUploadSubtitle_RequiresLanguage(t *testing.T) {
	svc, _ := setupUploadTestService(t)

	_, err := svc.UploadSubtitle(context.Background(), uploadTestMedia, uploadTestAlice,
		SubtitleUploadRequest{Filename: "a.srt", Data: []byte(validSRT)})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "language")
}

func TestUploadSubtitle_EnforcesPerUserQuota(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	for i := 0; i < MaxSubtitleUploadsPerUser; i++ {
		_, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("sub.srt"))
		require.NoError(t, err, "upload %d should succeed", i+1)
	}

	_, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("sub.srt"))
	require.ErrorIs(t, err, subtitleerr.QuotaExceeded())

	// The quota is per user, so another account is unaffected.
	_, err = svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestBob, srtUpload("sub.srt"))
	assert.NoError(t, err)
}

func TestDelete_OwnerCanDeleteOwnUploadAndFileGoesAway(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	require.NoError(t, svc.Delete(ctx, sub.ID, uploadTestAlice, false))

	_, err = svc.Get(ctx, sub.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.NoFileExists(t, sub.FilePath)
}

func TestDelete_OtherUserCannotDeleteSomeoneElsesUpload(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	// Reported as missing, not forbidden: a 403 would confirm the subtitle exists.
	err = svc.Delete(ctx, sub.ID, uploadTestBob, false)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.FileExists(t, sub.FilePath, "the file must survive a rejected delete")
}

// An admin's reach stops at what a user published. A private upload is not
// theirs to remove any more than it is theirs to read.
func TestDelete_AdminCannotDeleteAnotherUsersPrivateUpload(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	err = svc.Delete(ctx, sub.ID, uploadTestBob, true)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.FileExists(t, sub.FilePath)
}

func TestDelete_AdminCanDeleteASharedUpload(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	req := srtUpload("shared.srt")
	req.IsShared = true
	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, req)
	require.NoError(t, err)

	// Published to everyone, so moderating it is within an admin's remit.
	require.NoError(t, svc.Delete(ctx, sub.ID, uploadTestBob, true))
	assert.NoFileExists(t, sub.FilePath)
}

// Sharing widens who can see an upload, never who can remove it.
func TestDelete_SharedUploadStaysDeletableOnlyByItsOwner(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	req := srtUpload("shared.srt")
	req.IsShared = true
	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, req)
	require.NoError(t, err)

	// Forbidden rather than not-found: Bob can already see this one, so there is
	// nothing left to conceal from him.
	err = svc.Delete(ctx, sub.ID, uploadTestBob, false)
	assert.ErrorIs(t, err, ErrForbidden)
	assert.FileExists(t, sub.FilePath)

	require.NoError(t, svc.Delete(ctx, sub.ID, uploadTestAlice, false))
	assert.NoFileExists(t, sub.FilePath)
}

func TestDelete_RegularUserCannotDeletePublicSubtitle(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	pub := &model.Subtitle{
		MediaFileID: 500, Language: "en", Codec: "subrip",
		StreamIndex: -1, FilePath: "/library/movie.en.srt",
	}
	require.NoError(t, svc.Create(ctx, pub))

	err := svc.Delete(ctx, pub.ID, uploadTestAlice, false)
	assert.ErrorIs(t, err, ErrForbidden)
}

// The guard that matters most: a subtitle row can point at a real file in the
// library (a sidecar .srt next to the video). Deleting the row must never take
// that file with it.
func TestDelete_NeverRemovesFilesOutsideTheUploadDirectory(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	libraryDir := t.TempDir()
	sidecar := filepath.Join(libraryDir, "movie.en.srt")
	require.NoError(t, os.WriteFile(sidecar, []byte(validSRT), 0o644))

	pub := &model.Subtitle{
		MediaFileID: 500, Language: "en", Codec: "subrip",
		StreamIndex: -1, FilePath: sidecar,
	}
	require.NoError(t, svc.Create(ctx, pub))

	// Admin delete: the row goes, the library file stays.
	require.NoError(t, svc.Delete(ctx, pub.ID, uploadTestAlice, true))

	_, err := svc.Get(ctx, pub.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.FileExists(t, sidecar, "a file outside the upload dir must never be deleted")
}

func TestDelete_IgnoresPathTraversalOutOfTheUploadDirectory(t *testing.T) {
	svc, cacheDir := setupUploadTestService(t)
	ctx := context.Background()

	victim := filepath.Join(t.TempDir(), "important.mkv")
	require.NoError(t, os.WriteFile(victim, []byte("video"), 0o644))

	// A path that starts inside the upload dir but climbs back out.
	traversal := filepath.Join(cacheDir, "uploaded", "500", "..", "..", "..",
		filepath.Base(filepath.Dir(victim)), "important.mkv")

	sub := &model.Subtitle{
		MediaFileID: 500, Language: "en", Codec: "subrip",
		StreamIndex: -1, FilePath: traversal,
	}
	require.NoError(t, svc.Create(ctx, sub))
	require.NoError(t, svc.Delete(ctx, sub.ID, uploadTestAlice, true))

	assert.FileExists(t, victim, "path traversal must not reach outside the upload dir")
}

func TestDeleteUploadsForUser_RemovesOnlyThatUsersFiles(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	aliceSub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)
	bobSub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestBob, srtUpload("b.srt"))
	require.NoError(t, err)

	require.NoError(t, svc.DeleteUploadsForUser(ctx, uploadTestAlice))

	assert.NoFileExists(t, aliceSub.FilePath)
	assert.FileExists(t, bobSub.FilePath)
}

func TestServeContent_HidesOtherUsersUpload(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	// Owner can read it.
	data, err := svc.ServeContent(ctx, sub.ID, uploadTestAlice)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Hello there")

	// Another user cannot, and gets a not-found rather than a permission error.
	_, err = svc.ServeContent(ctx, sub.ID, uploadTestBob)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestListByMediaFile_ScopesToRequestingUser(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	_, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	aliceView, err := svc.ListByMediaFile(ctx, 500, uploadTestAlice)
	require.NoError(t, err)
	assert.Len(t, aliceView, 1)

	bobView, err := svc.ListByMediaFile(ctx, 500, uploadTestBob)
	require.NoError(t, err)
	assert.Empty(t, bobView, "another user must not see the upload")
}
