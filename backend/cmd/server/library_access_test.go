package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/config"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// accessClient calls the server's real HTTP handler as one of its users.
type accessClient struct {
	t       *testing.T
	handler http.Handler
	tokens  map[string]string
}

func (c *accessClient) call(user, method, path string, body any) (int, json.RawMessage) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(c.t, err)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if token := c.tokens[user]; token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	var resp struct {
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return rec.Code, resp.Data
}

func (c *accessClient) login(user string) {
	c.t.Helper()
	code, data := c.call("", http.MethodPost, "/api/auth/login", map[string]string{"username": user, "password": "secret123"})
	require.Equal(c.t, http.StatusOK, code, "login %s", user)
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	require.NoError(c.t, json.Unmarshal(data, &tokens))
	c.tokens[user] = tokens.AccessToken
}

// names returns the given JSON field of every object in a list.
func names(t *testing.T, data json.RawMessage, field string) []string {
	t.Helper()
	var items []map[string]any
	require.NoError(t, json.Unmarshal(data, &items), string(data))
	out := []string{}
	for _, item := range items {
		out = append(out, fmt.Sprint(item[field]))
	}
	return out
}

// A user limited to some libraries sees nothing from the others: lists leave
// it out and its items answer 404, from details to streams. Admins and users
// without limits see everything, new libraries included.
func TestLibraryAccess(t *testing.T) {
	t.Setenv("VELOX_DATA_DIR", t.TempDir())
	t.Setenv("VELOX_TRICKPLAY_ENABLED", "true")
	app, err := newServerApp(config.Load())
	require.NoError(t, err)
	t.Cleanup(app.Close)
	ctx := context.Background()

	_, err = app.services.auth.CreateFirstAdmin(ctx, "admin", "secret123", "Admin")
	require.NoError(t, err)
	library := func(name, libType string) int64 {
		lib, createErr := app.services.library.Create(ctx, name, libType, []string{t.TempDir()})
		require.NoError(t, createErr)
		return lib.ID
	}
	kids, adults, music := library("Kids", "movies"), library("Adults", "movies"), library("Music", "music")
	kid, err := app.services.auth.CreateUser(ctx, "kid", "secret123", "Kid", false)
	require.NoError(t, err)
	_, err = app.services.auth.CreateUser(ctx, "parent", "secret123", "Parent", false)
	require.NoError(t, err)

	// One movie per library, a series and a subtitle in Adults, and a song.
	exec := func(query string, args ...any) int64 {
		res, err := app.db.Exec(query, args...)
		require.NoError(t, err)
		id, err := res.LastInsertId()
		require.NoError(t, err)
		return id
	}
	movie := func(libID int64, title string) (mediaID, fileID int64) {
		mediaID = exec(`INSERT INTO media (library_id, media_type, title, sort_title) VALUES (?, 'movie', ?, ?)`, libID, title, title)
		fileID = exec(`INSERT INTO media_files (media_id, file_path, is_primary, duration) VALUES (?, ?, 1, 60)`, mediaID, fmt.Sprintf("/m/%d.mkv", mediaID))
		return mediaID, fileID
	}
	kidsMovie, kidsFile := movie(kids, "Kids Movie")
	adultMovie, adultFile := movie(adults, "Adult Movie")
	subtitle := exec(`INSERT INTO subtitles (media_file_id, language) VALUES (?, 'en')`, adultFile)
	series := exec(`INSERT INTO series (library_id, title, sort_title) VALUES (?, 'Adult Show', 'Adult Show')`, adults)
	season := exec(`INSERT INTO seasons (series_id, season_number) VALUES (?, 1)`, series)
	episode := exec(`INSERT INTO media (library_id, media_type, title, sort_title) VALUES (?, 'episode', 'Pilot', 'Pilot')`, adults)
	exec(`INSERT INTO episodes (series_id, season_id, media_id, episode_number) VALUES (?, ?, ?, 1)`, series, season, episode)
	artist := exec(`INSERT INTO music_artists (library_id, name, name_key) VALUES (?, 'Singer', 'singer')`, music)
	album := exec(`INSERT INTO music_albums (library_id, artist_id, title, album_key) VALUES (?, ?, 'Hits', 'singer|hits')`, music, artist)
	song := filepath.Join(t.TempDir(), "song.mp3")
	require.NoError(t, os.WriteFile(song, []byte("ID3"), 0o644))
	track := exec(`INSERT INTO music_tracks (library_id, album_id, artist_id, title, file_path, container, codec) VALUES (?, ?, ?, 'Song', ?, 'mp3', 'mp3')`, music, album, artist, song)
	// The kid half-watched and liked the adult movie, and played the song,
	// before being limited.
	exec(`INSERT INTO user_data (user_id, media_id, position, is_favorite, last_played_at) VALUES (?, ?, 30, 1, CURRENT_TIMESTAMP)`, kid.ID, adultMovie)
	exec(`INSERT INTO music_plays (user_id, track_id) VALUES (?, ?)`, kid.ID, track)
	playlist := exec(`INSERT INTO music_playlists (user_id, name) VALUES (?, 'Old songs')`, kid.ID)
	exec(`INSERT INTO music_playlist_tracks (playlist_id, track_id, position) VALUES (?, ?, 0)`, playlist, track)
	// Trickplay for both movies is already made.
	for _, id := range []int64{kidsMovie, adultMovie} {
		require.NoError(t, os.MkdirAll(app.trickplayGen.MediaDir(id), 0o755))
		require.NoError(t, os.WriteFile(app.trickplayGen.VTTPath(id), []byte(fmt.Sprintf(
			"WEBVTT\n\n00:00:00.000 --> 00:00:10.000\n/api/media/%d/trickplay/sprite_1.jpg#xywh=0,0,160,90\n\n", id)), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(app.trickplayGen.MediaDir(id), "sprite_1.jpg"), []byte("jpg"), 0o644))
	}

	c := &accessClient{t: t, handler: app.newHTTPHandler(), tokens: map[string]string{}}
	for _, user := range []string{"admin", "kid", "parent"} {
		c.login(user)
	}

	code, _ := c.call("admin", http.MethodPut, fmt.Sprintf("/api/users/%d/library-access", kid.ID), map[string][]int64{"library_ids": {kids}})
	require.Equal(t, http.StatusOK, code)
	code, data := c.call("admin", http.MethodGet, fmt.Sprintf("/api/users/%d/library-access", kid.ID), nil)
	require.Equal(t, http.StatusOK, code)
	assert.JSONEq(t, fmt.Sprintf(`{"library_ids":[%d]}`, kids), string(data))

	// A new library reaches the users who see everything, not the kid.
	code, _ = c.call("admin", http.MethodPost, "/api/libraries", map[string]any{"name": "New", "type": "movies", "paths": []string{t.TempDir()}})
	require.Equal(t, http.StatusCreated, code)
	for user, want := range map[string][]string{
		"admin":  {"Adults", "Kids", "Music", "New"},
		"parent": {"Adults", "Kids", "Music", "New"},
		"kid":    {"Kids"},
	} {
		code, data := c.call(user, http.MethodGet, "/api/libraries", nil)
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, want, names(t, data, "name"), "libraries of %s", user)
	}

	t.Run("lists leave other libraries out", func(t *testing.T) {
		for _, tc := range []struct {
			path, field string
			want        []string
		}{
			{"/api/media", "title", []string{"Kids Movie"}},
			{"/api/media/alphabet", "letter", []string{"K"}},
			{"/api/series", "title", []string{}},
			{"/api/series/alphabet", "letter", []string{}},
			{"/api/series/search?q=Show", "title", []string{}},
			{"/api/profile/continue-watching", "title", []string{}},
			{"/api/profile/recently-watched", "media_title", []string{}},
			{"/api/profile/favorites", "media_title", []string{}},
			{"/api/profile/favorites/alphabet", "letter", []string{}},
			{"/api/music/albums", "title", []string{}},
			{"/api/music/artists", "name", []string{}},
			{"/api/music/tracks", "title", []string{}},
			{"/api/music/tracks?sort=recent", "title", []string{}},
			{"/api/music/tracks?sort=most_played", "title", []string{}},
		} {
			code, data := c.call("kid", http.MethodGet, tc.path, nil)
			require.Equal(t, http.StatusOK, code, tc.path)
			assert.Equal(t, tc.want, names(t, data, tc.field), tc.path)
		}

		code, data := c.call("kid", http.MethodGet, "/api/search?q=Movie", nil)
		require.Equal(t, http.StatusOK, code)
		var found struct {
			Movies []model.MediaListItem  `json:"movies"`
			Series []model.SeriesListItem `json:"series"`
		}
		require.NoError(t, json.Unmarshal(data, &found))
		require.Len(t, found.Movies, 1)
		assert.Equal(t, "Kids Movie", found.Movies[0].Title)
	})

	t.Run("items in other libraries are not found", func(t *testing.T) {
		for _, route := range []struct{ method, path string }{
			{http.MethodGet, fmt.Sprintf("/api/media/%d", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/files", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/versions", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/genres", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/credits", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/cinema", adultMovie)},
			{http.MethodPost, fmt.Sprintf("/api/stream/%d/url", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/stream/%d", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/stream/%d/hls/master.m3u8", adultMovie)},
			{http.MethodPost, fmt.Sprintf("/api/playback/%d/info", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/profile/progress/%d", adultMovie)},
			{http.MethodPost, fmt.Sprintf("/api/profile/favorites/%d", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/media/%d/subtitles/search", adultMovie)},
			{http.MethodGet, fmt.Sprintf("/api/series/%d", series)},
			{http.MethodGet, fmt.Sprintf("/api/series/%d/seasons", series)},
			{http.MethodGet, fmt.Sprintf("/api/series/%d/cinema", series)},
			// The episode list ignores the series ID, so a visible one doesn't help.
			{http.MethodGet, fmt.Sprintf("/api/series/%d/seasons/%d/episodes", kidsMovie, season)},
			{http.MethodGet, fmt.Sprintf("/api/media-files/%d/subtitles", adultFile)},
			{http.MethodGet, fmt.Sprintf("/api/media-files/%d/subtitles/%d/serve", kidsFile, subtitle)},
			{http.MethodPost, fmt.Sprintf("/api/subtitles/%d/translate", subtitle)},
			{http.MethodGet, fmt.Sprintf("/api/media-files/%d/audio-tracks", adultFile)},
			{http.MethodGet, fmt.Sprintf("/api/music/albums/%d", album)},
			{http.MethodGet, fmt.Sprintf("/api/music/artists/%d", artist)},
			{http.MethodGet, fmt.Sprintf("/api/music/tracks/%d", track)},
			{http.MethodGet, fmt.Sprintf("/api/music/tracks/%d/stream", track)},
			{http.MethodGet, fmt.Sprintf("/api/music/tracks/%d/lyrics", track)},
			{http.MethodPost, fmt.Sprintf("/api/music/tracks/%d/plays", track)},
		} {
			code, _ := c.call("kid", route.method, route.path, nil)
			assert.Equal(t, http.StatusNotFound, code, "%s %s", route.method, route.path)
		}

		code, _ := c.call("kid", http.MethodPost, "/api/music/playlists", map[string]any{"name": "Mine", "track_ids": []int64{track}})
		assert.Equal(t, http.StatusBadRequest, code, "a playlist can't take hidden tracks")
	})

	t.Run("playlists hide tracks from other libraries", func(t *testing.T) {
		code, data := c.call("kid", http.MethodGet, fmt.Sprintf("/api/music/playlists/%d", playlist), nil)
		require.Equal(t, http.StatusOK, code)
		var detail struct {
			TrackCount int               `json:"track_count"`
			Tracks     []json.RawMessage `json:"tracks"`
		}
		require.NoError(t, json.Unmarshal(data, &detail))
		assert.Equal(t, 0, detail.TrackCount)
		assert.Empty(t, detail.Tracks)
		code, data = c.call("kid", http.MethodGet, "/api/music/playlists", nil)
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"0"}, names(t, data, "track_count"))
		// Reordering takes the tracks the kid can see.
		code, _ = c.call("kid", http.MethodPut, fmt.Sprintf("/api/music/playlists/%d/tracks", playlist), map[string][]int64{"item_ids": {}})
		assert.Equal(t, http.StatusNoContent, code)
	})

	t.Run("trickplay needs sign-in and access", func(t *testing.T) {
		get := func(token, path string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			c.handler.ServeHTTP(rec, req)
			return rec
		}
		vtt := func(id int64) string { return fmt.Sprintf("/api/media/%d/trickplay/manifest.vtt", id) }
		sprite := func(id int64) string { return fmt.Sprintf("/api/media/%d/trickplay/sprite_1.jpg", id) }

		assert.Equal(t, http.StatusUnauthorized, get("", vtt(kidsMovie)).Code)
		assert.Equal(t, http.StatusUnauthorized, get("", sprite(kidsMovie)).Code)
		assert.Equal(t, http.StatusNotFound, get(c.tokens["kid"], vtt(adultMovie)).Code)

		rec := get(c.tokens["kid"], vtt(kidsMovie))
		require.Equal(t, http.StatusOK, rec.Code)
		var link string
		for _, line := range strings.Split(rec.Body.String(), "\n") {
			if strings.Contains(line, "#xywh=") {
				link, _, _ = strings.Cut(line, "#")
			}
		}
		require.Contains(t, link, "?api_key=", "sprite links carry a key, since images can't send headers")
		assert.Equal(t, http.StatusOK, get("", link).Code)
		// The kid's key doesn't open the other library's sprites.
		key := link[strings.Index(link, "?"):]
		assert.Equal(t, http.StatusNotFound, get("", sprite(adultMovie)+key).Code)
		assert.Equal(t, http.StatusOK, get(c.tokens["admin"], vtt(adultMovie)).Code)
	})

	t.Run("stopping a stream needs its session unless admin", func(t *testing.T) {
		path := fmt.Sprintf("/api/stream/by-id/%d/session", kidsMovie)
		code, _ := c.call("kid", http.MethodDelete, path, nil)
		assert.Equal(t, http.StatusBadRequest, code, "would stop every viewer")
		code, _ = c.call("kid", http.MethodDelete, path+"?ssid=abc123", nil)
		assert.Equal(t, http.StatusOK, code)
		code, _ = c.call("admin", http.MethodDelete, path, nil)
		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("unknown library is a bad request", func(t *testing.T) {
		code, _ := c.call("admin", http.MethodPut, fmt.Sprintf("/api/users/%d/library-access", kid.ID), map[string][]int64{"library_ids": {kids, 9999}})
		assert.Equal(t, http.StatusBadRequest, code)
		code, data := c.call("admin", http.MethodGet, fmt.Sprintf("/api/users/%d/library-access", kid.ID), nil)
		require.Equal(t, http.StatusOK, code)
		assert.JSONEq(t, fmt.Sprintf(`{"library_ids":[%d]}`, kids), string(data), "access is unchanged")
		code, _ = c.call("admin", http.MethodPut, fmt.Sprintf("/api/users/%d/library-access", kid.ID), map[string][]int64{"library_ids": {kids, kids}})
		assert.Equal(t, http.StatusOK, code, "a repeated ID is fine")
	})

	t.Run("library notifications reach only its users", func(t *testing.T) {
		require.NoError(t, app.services.notification.NotifyScanComplete(ctx, nil, adults, "Adults", 1, 1, 0))
		require.NoError(t, app.services.notification.NotifyLibraryWatcher(ctx, adults, "Adults", 1))
		for user, want := range map[string]int{"admin": 2, "parent": 2, "kid": 0} {
			var n int
			require.NoError(t, app.db.QueryRow(`SELECT COUNT(*) FROM notifications n JOIN users u ON u.id = n.user_id WHERE u.username = ?`, user).Scan(&n))
			assert.Equal(t, want, n, user)
		}
	})

	t.Run("visible items still work", func(t *testing.T) {
		for _, user := range []string{"kid", "admin"} {
			code, _ := c.call(user, http.MethodGet, fmt.Sprintf("/api/media/%d", kidsMovie), nil)
			assert.Equal(t, http.StatusOK, code, user)
		}
		for _, path := range []string{
			fmt.Sprintf("/api/media/%d", adultMovie),
			fmt.Sprintf("/api/series/%d/seasons/%d/episodes", series, season),
			fmt.Sprintf("/api/music/albums/%d", album),
		} {
			code, _ := c.call("admin", http.MethodGet, path, nil)
			assert.Equal(t, http.StatusOK, code, path)
		}
		code, data := c.call("admin", http.MethodGet, "/api/media", nil)
		require.Equal(t, http.StatusOK, code)
		assert.ElementsMatch(t, []string{"Kids Movie", "Adult Movie", "Pilot"}, names(t, data, "title"))
	})
}
