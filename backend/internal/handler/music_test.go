package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

type musicHandlerEnv struct {
	mux       *http.ServeMux
	svc       *service.MusicService
	music     *repository.MusicRepo
	playlists *service.MusicPlaylistService
	libID     int64
	artistID  int64
	albumID   int64
}

// newMusicHandlerEnv serves the music routes from a migrated database with
// one music library that users 1 and 2 may see, and one album.
func newMusicHandlerEnv(t *testing.T) *musicHandlerEnv {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "music.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))
	_, err = db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x');
		INSERT INTO libraries (id, name, path, type) VALUES (1, 'Music', '/music', 'music');
		INSERT INTO user_library_access (user_id, library_id) VALUES (1, 1), (2, 1);`)
	require.NoError(t, err)

	ctx := context.Background()
	music := repository.NewMusicRepo(db)
	imageMeta := repository.NewImageMetadataRepo(db)
	artistID, err := music.UpsertArtist(ctx, 1, "Artist", "artist", "")
	require.NoError(t, err)
	albumID, _, err := music.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: 1, ArtistID: &artistID, Title: "Album"}, "artist|album")
	require.NoError(t, err)

	playlists := service.NewMusicPlaylistService(db, repository.NewMusicPlaylistRepo(db), music, imageMeta)
	svc := service.NewMusicService(music, imageMeta, filepath.Join(t.TempDir(), "cache"))
	h := NewMusicHandler(svc, playlists, nil)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, func(repository.AccessItem, string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler { return next }
	})
	return &musicHandlerEnv{mux: mux, svc: svc, music: music, playlists: playlists, libID: 1, artistID: artistID, albumID: albumID}
}

func (e *musicHandlerEnv) addTrack(t *testing.T, title, path string) int64 {
	t.Helper()
	id, err := e.music.UpsertTrack(context.Background(), &model.MusicTrack{
		LibraryID: e.libID, AlbumID: e.albumID, ArtistID: &e.artistID, Title: title, FilePath: path,
	})
	require.NoError(t, err)
	return id
}

// serve sends a request as userID; 0 sends it signed out.
func (e *musicHandlerEnv) serve(method, target, body string, userID int64) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if userID != 0 {
		req = req.WithContext(auth.ContextWithUser(req.Context(), userID, false))
	}
	w := httptest.NewRecorder()
	e.mux.ServeHTTP(w, req)
	return w
}

// downLyrics is an online lyrics service that is down.
type downLyrics struct{}

func (downLyrics) Get(context.Context, string, string, string, float64) (string, error) {
	return "", errors.New("lrclib: unexpected status 503")
}

func TestMusicHandler_ErrorCodes(t *testing.T) {
	ctx := context.Background()
	env := newMusicHandlerEnv(t)
	env.svc.SetLyricsFetcher(downLyrics{})
	dir := t.TempDir()
	song := filepath.Join(dir, "song.flac")
	require.NoError(t, os.WriteFile(song, []byte("fLaC"), 0o644))
	trackID := env.addTrack(t, "Song", song)
	gone := env.addTrack(t, "Gone", filepath.Join(dir, "gone.flac"))

	mine, err := env.playlists.Create(ctx, 1, "Mine", []int64{trackID})
	require.NoError(t, err)
	theirs, err := env.playlists.Create(ctx, 2, "Theirs", nil)
	require.NoError(t, err)

	tests := []struct {
		name         string
		method, path string
		body         string
		userID       int64
		status       int
		code         string
		field        string // the errorTrace field of a validation error
	}{
		{name: "album id not a number", method: http.MethodGet, path: "/api/music/albums/abc", userID: 1, status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "missing album", method: http.MethodGet, path: "/api/music/albums/999", userID: 1, status: 404, code: "MUSIC:10001"},
		{name: "missing artist", method: http.MethodGet, path: "/api/music/artists/999", userID: 1, status: 404, code: "MUSIC:10002"},
		{name: "missing track", method: http.MethodGet, path: "/api/music/tracks/999", userID: 1, status: 404, code: "MUSIC:10003"},
		{name: "unknown track quality", method: http.MethodGet, path: "/api/music/tracks?quality=best", userID: 1, status: 400, code: apperror.CodeValidation, field: "quality"},
		{name: "unknown album quality", method: http.MethodGet, path: "/api/music/albums?quality=best", userID: 1, status: 400, code: apperror.CodeValidation, field: "quality"},
		{name: "stream missing track", method: http.MethodGet, path: "/api/music/tracks/999/stream", userID: 1, status: 404, code: "MUSIC:10003"},
		{name: "lyrics of missing track", method: http.MethodGet, path: "/api/music/tracks/999/lyrics", userID: 1, status: 404, code: "MUSIC:10003"},
		{name: "lyrics lookup failed", method: http.MethodGet, path: fmt.Sprintf("/api/music/tracks/%d/lyrics", trackID), userID: 1, status: 502, code: "MUSIC:10012"},
		{name: "stream file gone", method: http.MethodGet, path: fmt.Sprintf("/api/music/tracks/%d/stream", gone), userID: 1, status: 404, code: "MUSIC:10004"},
		{name: "flac copy of file gone", method: http.MethodGet, path: fmt.Sprintf("/api/music/tracks/%d/stream?format=flac", gone), userID: 1, status: 404, code: "MUSIC:10004"},
		{name: "unsupported format", method: http.MethodGet, path: fmt.Sprintf("/api/music/tracks/%d/stream?format=mp3", trackID), userID: 1, status: 400, code: "MUSIC:10011"},
		{name: "stream key signed out", method: http.MethodPost, path: "/api/music/stream-key", status: 401, code: "AUTH:10003"},
		{name: "playlists signed out", method: http.MethodGet, path: "/api/music/playlists", status: 401, code: "AUTH:10003"},
		{name: "playlist signed out", method: http.MethodGet, path: fmt.Sprintf("/api/music/playlists/%d", mine.ID), status: 401, code: "AUTH:10003"},
		{name: "create body not JSON", method: http.MethodPost, path: "/api/music/playlists", body: "{", userID: 1, status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "create blank name", method: http.MethodPost, path: "/api/music/playlists", body: `{"name":"  "}`, userID: 1, status: 400, code: "MUSIC:10007"},
		{name: "create with unknown track", method: http.MethodPost, path: "/api/music/playlists", body: `{"name":"Mix","track_ids":[999]}`, userID: 1, status: 400, code: "MUSIC:10009"},
		{name: "playlist id not a number", method: http.MethodGet, path: "/api/music/playlists/abc", userID: 1, status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "missing playlist", method: http.MethodGet, path: "/api/music/playlists/999", userID: 1, status: 404, code: "MUSIC:10005"},
		{name: "another user's playlist", method: http.MethodGet, path: fmt.Sprintf("/api/music/playlists/%d", theirs.ID), userID: 1, status: 404, code: "MUSIC:10005"},
		{name: "rename body not JSON", method: http.MethodPatch, path: fmt.Sprintf("/api/music/playlists/%d", mine.ID), body: "{", userID: 1, status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "delete another user's playlist", method: http.MethodDelete, path: fmt.Sprintf("/api/music/playlists/%d", theirs.ID), userID: 1, status: 404, code: "MUSIC:10005"},
		{name: "add no tracks", method: http.MethodPost, path: fmt.Sprintf("/api/music/playlists/%d/tracks", mine.ID), body: `{"track_ids":[]}`, userID: 1, status: 400, code: "MUSIC:10008"},
		{name: "reorder with a stale list", method: http.MethodPut, path: fmt.Sprintf("/api/music/playlists/%d/tracks", mine.ID), body: `{"item_ids":[]}`, userID: 1, status: 400, code: "MUSIC:10010"},
		{name: "item id not a number", method: http.MethodDelete, path: fmt.Sprintf("/api/music/playlists/%d/tracks/abc", mine.ID), userID: 1, status: 400, code: apperror.CodeValidation, field: "itemId"},
		{name: "missing playlist item", method: http.MethodDelete, path: fmt.Sprintf("/api/music/playlists/%d/tracks/999", mine.ID), userID: 1, status: 404, code: "MUSIC:10006"},
		{name: "headphone EQ unavailable", method: http.MethodGet, path: "/api/music/autoeq?search=hd650", userID: 1, status: 502, code: "MUSIC:10013"},
		{name: "headphone profile without path", method: http.MethodGet, path: "/api/music/autoeq/profile", userID: 1, status: 400, code: apperror.CodeValidation, field: "path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.serve(tt.method, tt.path, tt.body, tt.userID)

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.status, resp.Status)
			assert.Equal(t, tt.code, resp.ErrorCode)
			if tt.field != "" {
				require.Len(t, resp.ErrorTrace, 1)
				assert.Equal(t, tt.field, resp.ErrorTrace[0].Field)
			}
		})
	}

	// The audio itself goes out as the file's bytes.
	w := env.serve(http.MethodGet, fmt.Sprintf("/api/music/tracks/%d/stream", trackID), "", 1)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "audio/flac", w.Header().Get("Content-Type"))
	assert.Equal(t, "fLaC", w.Body.String())
}

func TestMusicHandler_ListPages(t *testing.T) {
	ctx := context.Background()
	env := newMusicHandlerEnv(t)
	other, err := env.music.UpsertArtist(ctx, env.libID, "Other", "other", "")
	require.NoError(t, err)
	for _, title := range []string{"Second", "Third"} {
		_, _, err := env.music.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: env.libID, ArtistID: &other, Title: title}, "other|"+title)
		require.NoError(t, err)
	}
	env.addTrack(t, "One", "/music/1.flac")
	env.addTrack(t, "Two", "/music/2.flac")
	env.addTrack(t, "Three", "/music/3.flac")

	tests := []struct {
		target     string
		items      int
		pagination string
	}{
		{"/api/music/albums", 3, `{"page":1,"pageSize":50,"totalPages":1,"total":3}`},
		{"/api/music/albums?page=2&pageSize=2", 1, `{"page":2,"pageSize":2,"totalPages":2,"total":3}`},
		{"/api/music/albums?limit=2&offset=0", 2, `{"page":1,"pageSize":2,"totalPages":2,"total":3}`},
		{"/api/music/albums?pageSize=1000", 3, `{"page":1,"pageSize":500,"totalPages":1,"total":3}`},
		{"/api/music/albums?artist_id=" + fmt.Sprint(other), 2, `{"page":1,"pageSize":50,"totalPages":1,"total":2}`},
		{"/api/music/artists?pageSize=1", 1, `{"page":1,"pageSize":1,"totalPages":2,"total":2}`},
		{"/api/music/artists?page=2&pageSize=1", 1, `{"page":2,"pageSize":1,"totalPages":2,"total":2}`},
		{"/api/music/tracks?limit=1&offset=1", 1, `{"page":2,"pageSize":1,"totalPages":3,"total":3}`},
		{"/api/music/tracks?search=Two", 1, `{"page":1,"pageSize":50,"totalPages":1,"total":1}`},
		{"/api/music/tracks?limit=0", 3, `{"page":1,"pageSize":50,"totalPages":1,"total":3}`},
		// The test tracks have no codec: none is lossless.
		{"/api/music/tracks?quality=lossless", 0, `{"page":1,"pageSize":50,"totalPages":0,"total":0}`},
		{"/api/music/albums?quality=hires", 0, `{"page":1,"pageSize":50,"totalPages":0,"total":0}`},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			w := env.serve(http.MethodGet, tt.target, "", 1)

			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			var body struct {
				Data       []json.RawMessage `json:"data"`
				Pagination json.RawMessage   `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Len(t, body.Data, tt.items)
			assert.JSONEq(t, tt.pagination, string(body.Pagination))
		})
	}
}

func TestMusicHandler_ListeningHistory(t *testing.T) {
	env := newMusicHandlerEnv(t)
	one := env.addTrack(t, "One", "/music/1.flac")
	env.addTrack(t, "Two", "/music/2.flac")

	tests := []struct {
		name         string
		method, path string
		userID       int64
		status       int
		code         string
	}{
		{name: "play signed out", method: http.MethodPost, path: fmt.Sprintf("/api/music/tracks/%d/plays", one), status: 401, code: "AUTH:10003"},
		{name: "play of a missing track", method: http.MethodPost, path: "/api/music/tracks/999/plays", userID: 1, status: 404, code: "MUSIC:10003"},
		{name: "play id not a number", method: http.MethodPost, path: "/api/music/tracks/abc/plays", userID: 1, status: 400, code: apperror.CodeValidation},
		{name: "clear signed out", method: http.MethodDelete, path: "/api/music/plays", status: 401, code: "AUTH:10003"},
		{name: "history signed out", method: http.MethodGet, path: "/api/music/tracks?sort=recent", status: 401, code: "AUTH:10003"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.serve(tt.method, tt.path, "", tt.userID)
			assert.Equal(t, tt.status, w.Code, w.Body.String())
			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.code, resp.ErrorCode)
		})
	}

	history := func(userID int64) []model.MusicTrack {
		t.Helper()
		w := env.serve(http.MethodGet, "/api/music/tracks?sort=most_played", "", userID)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct {
			Data []model.MusicTrack `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Data
	}

	w := env.serve(http.MethodPost, fmt.Sprintf("/api/music/tracks/%d/plays", one), "", 1)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	played := history(1)
	require.Len(t, played, 1)
	assert.Equal(t, "One", played[0].Title)
	assert.Equal(t, 1, played[0].PlayCount)
	assert.NotNil(t, played[0].LastPlayedAt)
	assert.Empty(t, history(2), "each user has their own history")

	w = env.serve(http.MethodDelete, "/api/music/plays", "", 1)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	assert.Empty(t, history(1))
}
