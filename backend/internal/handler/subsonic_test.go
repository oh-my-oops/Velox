package handler

import (
	"bytes"
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/storage"
)

type subsonicEnv struct {
	db      *sql.DB
	h       *SubsonicHandler
	authSvc *service.AuthService
	users   *repository.UserRepo
	music   *repository.MusicRepo
	dataDir string

	sharedAlbum, privateAlbum int64
	sharedTrack, privateTrack int64
	sharedFile                string
}

// newSubsonicEnv has two users, alice and bob, created through AuthService
// (so their Subsonic passwords are stored), a "Music" library both may see
// and a "Private" one only alice may see, one album and track in each.
func newSubsonicEnv(t *testing.T) *subsonicEnv {
	t.Helper()
	ctx := context.Background()
	dataDir := t.TempDir()
	db, err := database.Open(filepath.Join(dataDir, "velox.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	users := repository.NewUserRepo(db)
	authSvc := service.NewAuthService(users, repository.NewRefreshTokenRepo(db), repository.NewSessionRepo(db),
		auth.NewJWTManager([]byte("0123456789abcdef0123456789abcdef")), db)
	box, err := auth.LoadOrCreateSecretBox(dataDir)
	require.NoError(t, err)
	authSvc.SetSubsonicBox(box)
	_, err = authSvc.CreateUser(ctx, "alice", "alicepass1", "Alice", false)
	require.NoError(t, err)
	_, err = authSvc.CreateUser(ctx, "bob", "bobpass123", "Bob", false)
	require.NoError(t, err)
	_, err = db.Exec(`
		INSERT INTO libraries (id, name, path, type) VALUES (1, 'Music', '/music', 'music'), (2, 'Private', '/private', 'music'), (3, 'Movies', '/movies', 'movies');
		INSERT INTO user_library_access (user_id, library_id) VALUES (1, 1), (1, 2), (1, 3), (2, 1), (2, 3);`)
	require.NoError(t, err)

	music := repository.NewMusicRepo(db)
	images := storage.NewImageStorage(dataDir)
	env := &subsonicEnv{db: db, authSvc: authSvc, users: users, music: music, dataDir: dataDir}
	media := t.TempDir()
	addAlbum := func(libID int64, title string) (albumID, trackID int64, file string) {
		artistID, err := music.UpsertArtist(ctx, libID, title+" Artist", strings.ToLower(title)+" artist", "")
		require.NoError(t, err)
		albumID, _, err = music.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistID, Title: title, Genre: "Pop", Year: 2020}, title)
		require.NoError(t, err)
		file = filepath.Join(media, title+".flac")
		require.NoError(t, os.WriteFile(file, []byte("fLaC0123456789"), 0o644))
		trackID, err = music.UpsertTrack(ctx, &model.MusicTrack{
			LibraryID: libID, AlbumID: albumID, ArtistID: &artistID, ArtistName: title + " Artist",
			Title: title + " Song", FilePath: file, FileSize: 14, Duration: 61.5, Bitrate: 900000, Genre: "Pop",
		})
		require.NoError(t, err)
		cover, _, err := images.Save("album", albumID, "cover", tinyJPEG(t))
		require.NoError(t, err)
		require.NoError(t, music.SetAlbumCover(ctx, albumID, cover))
		return albumID, trackID, file
	}
	env.sharedAlbum, env.sharedTrack, env.sharedFile = addAlbum(1, "Shared")
	env.privateAlbum, env.privateTrack, _ = addAlbum(2, "Private")

	imageMeta := repository.NewImageMetadataRepo(db)
	musicSvc := service.NewMusicService(music, imageMeta, filepath.Join(dataDir, "cache"))
	playlists := service.NewMusicPlaylistService(db, repository.NewMusicPlaylistRepo(db), music, imageMeta)
	libraries := service.NewLibraryService(repository.NewLibraryRepo(db), users, repository.NewScanJobRepo(db), nil)
	env.h = NewSubsonicHandler(authSvc, musicSvc, playlists, images, users.CanSee, libraries, "0.4.2")
	return env
}

// tokenParams signs in as user with md5(password + salt).
func tinyJPEG(t *testing.T) []byte {
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 4, 4)), nil))
	return buf.Bytes()
}

// coverBytes is the stored cover of an album.
func (e *subsonicEnv) coverBytes(t *testing.T, albumID int64) string {
	data, err := os.ReadFile(storage.NewImageStorage(e.dataDir).AbsPath("album", albumID, "cover.jpg"))
	require.NoError(t, err)
	return string(data)
}

func tokenParams(user, password string) url.Values {
	sum := md5.Sum([]byte(password + "s4lt"))
	return url.Values{"u": {user}, "t": {hex.EncodeToString(sum[:])}, "s": {"s4lt"}, "v": {"1.16.1"}, "c": {"test"}}
}

func alice() url.Values { return tokenParams("alice", "alicepass1") }
func bob() url.Values   { return tokenParams("bob", "bobpass123") }

func (e *subsonicEnv) raw(endpoint string, params url.Values, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/rest/"+endpoint+"?"+params.Encode(), nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return w
}

// call sends a JSON request and returns the "subsonic-response" object.
func (e *subsonicEnv) call(t *testing.T, endpoint string, params url.Values, extra ...string) map[string]any {
	t.Helper()
	p := url.Values{}
	for k, v := range params {
		p[k] = v
	}
	p.Set("f", "json")
	for i := 0; i+1 < len(extra); i += 2 {
		p.Add(extra[i], extra[i+1])
	}
	w := e.raw(endpoint, p)
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	return body["subsonic-response"]
}

func errorCode(resp map[string]any) int {
	if resp["status"] != "failed" {
		return -1
	}
	return int(resp["error"].(map[string]any)["code"].(float64))
}

// ids collects the "id" of each object in resp[container][list].
func ids(resp map[string]any, container, list string) []string {
	var out []string
	c, _ := resp[container].(map[string]any)
	items, _ := c[list].([]any)
	for _, it := range items {
		out = append(out, it.(map[string]any)["id"].(string))
	}
	return out
}

func id(n int64) string { return fmt.Sprint(n) }

func TestSubsonic_Auth(t *testing.T) {
	env := newSubsonicEnv(t)
	ctx := context.Background()

	plain := func(user, pass string) url.Values { return url.Values{"u": {user}, "p": {pass}} }
	tests := []struct {
		name   string
		params url.Values
		code   int // -1: ok
	}{
		{"token", alice(), -1},
		{"username is case-insensitive", tokenParams("ALICE", "alicepass1"), -1},
		{"wrong token", tokenParams("alice", "nope"), 40},
		{"unknown user", tokenParams("carol", "alicepass1"), 40},
		{"plain password", plain("alice", "alicepass1"), -1},
		{"hex password", plain("alice", "enc:"+hex.EncodeToString([]byte("alicepass1"))), -1},
		{"wrong plain password", plain("alice", "alicepass2"), 40},
		{"no user", url.Values{"p": {"alicepass1"}}, 10},
		{"no credentials", url.Values{"u": {"alice"}}, 10},
		{"token without salt", url.Values{"u": {"alice"}, "t": {"abc"}}, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, errorCode(env.call(t, "ping", tt.params)))
		})
	}

	t.Run("no stored password yet: 41, then a password sign in stores it", func(t *testing.T) {
		_, err := env.db.Exec(`UPDATE users SET subsonic_password = '' WHERE username = 'bob'`)
		require.NoError(t, err)
		assert.Equal(t, 41, errorCode(env.call(t, "ping", bob())))
		assert.Equal(t, -1, errorCode(env.call(t, "ping", plain("bob", "bobpass123"))))
		assert.Equal(t, -1, errorCode(env.call(t, "ping", bob())))
	})

	t.Run("a Velox sign in stores it", func(t *testing.T) {
		_, err := env.db.Exec(`UPDATE users SET subsonic_password = '' WHERE username = 'bob'`)
		require.NoError(t, err)
		_, _, err = env.authSvc.Login(ctx, "bob", "bobpass123", "test", "127.0.0.1", "test")
		require.NoError(t, err)
		assert.Equal(t, -1, errorCode(env.call(t, "ping", bob())))
	})

	t.Run("the stored password is encrypted", func(t *testing.T) {
		var stored string
		require.NoError(t, env.db.QueryRow(`SELECT subsonic_password FROM users WHERE username = 'alice'`).Scan(&stored))
		assert.NotEmpty(t, stored)
		assert.NotContains(t, stored, "alicepass1")
	})

	t.Run("a new password replaces the old one", func(t *testing.T) {
		user, err := env.users.GetByUsername(ctx, "bob")
		require.NoError(t, err)
		require.NoError(t, env.authSvc.ChangePassword(ctx, user.ID, "bobpass123", "bobpass456"))
		assert.Equal(t, 40, errorCode(env.call(t, "ping", bob())))
		assert.Equal(t, -1, errorCode(env.call(t, "ping", tokenParams("bob", "bobpass456"))))
	})
}

func TestSubsonic_XML(t *testing.T) {
	env := newSubsonicEnv(t)

	w := env.raw("ping.view", alice())
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/xml")
	assert.Contains(t, w.Body.String(), `<subsonic-response xmlns="http://subsonic.org/restapi" status="ok" version="1.16.1" type="velox" serverVersion="0.4.2" openSubsonic="true"></subsonic-response>`)

	w = env.raw("getAlbum", url.Values{"id": {id(env.sharedAlbum)}, "u": alice()["u"], "t": alice()["t"], "s": alice()["s"]})
	body := w.Body.String()
	assert.Contains(t, body, `<album id="`+id(env.sharedAlbum)+`" name="Shared"`)
	assert.Contains(t, body, `<song id="`+id(env.sharedTrack)+`" parent="`+id(env.sharedAlbum)+`" isDir="false" title="Shared Song"`)
	assert.Contains(t, body, `suffix="flac"`)
	assert.Contains(t, body, `bitRate="900"`)

	w = env.raw("ping", tokenParams("alice", "bad"))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `status="failed"`)
	assert.Contains(t, w.Body.String(), `<error code="40" message="Wrong username or password"></error>`)
}

func TestSubsonic_LibraryAccess(t *testing.T) {
	env := newSubsonicEnv(t)

	folders := env.call(t, "getMusicFolders", bob())
	list := folders["musicFolders"].(map[string]any)["musicFolder"].([]any)
	require.Len(t, list, 1, "bob sees Music only, and no movie library")
	assert.Equal(t, "Music", list[0].(map[string]any)["name"])
	assert.Len(t, env.call(t, "getMusicFolders", alice())["musicFolders"].(map[string]any)["musicFolder"], 2)

	// An empty query lists everything the user may see.
	for _, q := range []string{"", `""`} {
		r := env.call(t, "search3", bob(), "query", q)
		assert.Equal(t, []string{id(env.sharedTrack)}, ids(r, "searchResult3", "song"))
		assert.Equal(t, []string{id(env.sharedAlbum)}, ids(r, "searchResult3", "album"))
		assert.Len(t, ids(r, "searchResult3", "artist"), 1)
	}
	assert.Len(t, ids(env.call(t, "search3", alice(), "query", ""), "searchResult3", "song"), 2)
	assert.Equal(t, []string{id(env.privateTrack)}, ids(env.call(t, "search3", alice(), "query", "private"), "searchResult3", "song"))

	for _, c := range []struct{ endpoint, param string }{
		{"getAlbum", id(env.privateAlbum)},
		{"getSong", id(env.privateTrack)},
		{"stream", id(env.privateTrack)},
		{"getCoverArt", "al-" + id(env.privateAlbum)},
		{"getLyricsBySongId", id(env.privateTrack)},
	} {
		assert.Equal(t, 70, errorCode(env.call(t, c.endpoint, bob(), "id", c.param)), c.endpoint)
	}
	assert.Equal(t, 70, errorCode(env.call(t, "star", bob(), "albumId", id(env.privateAlbum))))
	assert.Equal(t, -1, errorCode(env.call(t, "getAlbum", alice(), "id", id(env.privateAlbum))))

	artists := env.call(t, "getArtists", bob())["artists"].(map[string]any)
	index := artists["index"].([]any)
	require.Len(t, index, 1)
	assert.Equal(t, "S", index[0].(map[string]any)["name"])
}

func TestSubsonic_StreamAndCoverArt(t *testing.T) {
	env := newSubsonicEnv(t)

	params := alice()
	params.Set("id", id(env.sharedTrack))
	w := env.raw("stream", params, "Range", "bytes=4-7")
	assert.Equal(t, http.StatusPartialContent, w.Code)
	assert.Equal(t, "audio/flac", w.Header().Get("Content-Type"))
	assert.Equal(t, "0123", w.Body.String())

	w = env.raw("download", params)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "fLaC0123456789", w.Body.String())

	for _, cover := range []string{"al-" + id(env.sharedAlbum), id(env.sharedAlbum), "tr-" + id(env.sharedTrack)} {
		params.Set("id", cover)
		w = env.raw("getCoverArt", params)
		assert.Equal(t, http.StatusOK, w.Code, cover)
		assert.Equal(t, env.coverBytes(t, env.sharedAlbum), w.Body.String(), cover)
	}

	require.NoError(t, os.Remove(env.sharedFile))
	assert.Equal(t, 70, errorCode(env.call(t, "stream", alice(), "id", id(env.sharedTrack))))
}

func TestSubsonic_StarredAndLists(t *testing.T) {
	env := newSubsonicEnv(t)

	assert.Equal(t, -1, errorCode(env.call(t, "star", alice(), "id", id(env.sharedTrack), "albumId", id(env.privateAlbum))))
	starred := env.call(t, "getStarred2", alice())
	assert.Equal(t, []string{id(env.sharedTrack)}, ids(starred, "starred2", "song"))
	assert.Equal(t, []string{id(env.privateAlbum)}, ids(starred, "starred2", "album"))
	assert.Empty(t, ids(starred, "starred2", "artist"))
	song := starred["starred2"].(map[string]any)["song"].([]any)[0].(map[string]any)
	assert.NotEmpty(t, song["starred"])
	assert.Equal(t, []string{id(env.privateAlbum)}, ids(env.call(t, "getAlbumList2", alice(), "type", "starred"), "albumList2", "album"))
	assert.Empty(t, ids(env.call(t, "getStarred2", bob()), "starred2", "song"), "favorites are per user")

	// Starring twice keeps one favorite; unstar removes it.
	env.call(t, "star", alice(), "id", id(env.sharedTrack))
	assert.Len(t, ids(env.call(t, "getStarred2", alice()), "starred2", "song"), 1)
	env.call(t, "unstar", alice(), "id", id(env.sharedTrack))
	assert.Empty(t, ids(env.call(t, "getStarred2", alice()), "starred2", "song"))

	// Listening history.
	assert.Empty(t, ids(env.call(t, "getAlbumList2", alice(), "type", "recent"), "albumList2", "album"))
	env.call(t, "scrobble", alice(), "id", id(env.sharedTrack), "submission", "false")
	assert.Empty(t, ids(env.call(t, "getAlbumList2", alice(), "type", "recent"), "albumList2", "album"), "now playing is not a play")
	env.call(t, "scrobble", alice(), "id", id(env.sharedTrack))
	assert.Equal(t, []string{id(env.sharedAlbum)}, ids(env.call(t, "getAlbumList2", alice(), "type", "recent"), "albumList2", "album"))
	assert.Equal(t, []string{id(env.sharedAlbum)}, ids(env.call(t, "getAlbumList2", alice(), "type", "frequent"), "albumList2", "album"))

	assert.Len(t, ids(env.call(t, "getAlbumList2", alice(), "type", "byYear", "fromYear", "2021", "toYear", "2019"), "albumList2", "album"), 2)
	assert.Empty(t, ids(env.call(t, "getAlbumList2", alice(), "type", "byYear", "fromYear", "1990", "toYear", "1999"), "albumList2", "album"))
	assert.Len(t, ids(env.call(t, "getAlbumList2", bob(), "type", "byGenre", "genre", "pop"), "albumList2", "album"), 1)
	assert.Len(t, ids(env.call(t, "getAlbumList2", alice(), "type", "newest"), "albumList2", "album"), 2)
	assert.Equal(t, 10, errorCode(env.call(t, "getAlbumList2", alice())))
	assert.Equal(t, []string{id(env.sharedTrack)}, ids(env.call(t, "getRandomSongs", bob()), "randomSongs", "song"))

	genres := env.call(t, "getGenres", bob())["genres"].(map[string]any)["genre"].([]any)
	require.Len(t, genres, 1)
	assert.Equal(t, map[string]any{"value": "Pop", "songCount": 1.0, "albumCount": 1.0}, genres[0])
}

func TestSubsonic_Playlists(t *testing.T) {
	env := newSubsonicEnv(t)
	shared, private := id(env.sharedTrack), id(env.privateTrack)

	created := env.call(t, "createPlaylist", alice(), "name", "Mix", "songId", shared, "songId", private, "songId", shared)
	require.Equal(t, -1, errorCode(created))
	pl := created["playlist"].(map[string]any)
	plID := pl["id"].(string)
	assert.Equal(t, "alice", pl["owner"])
	assert.Equal(t, []string{shared, private, shared}, ids(created, "playlist", "entry"))

	assert.Equal(t, []string{plID}, ids(env.call(t, "getPlaylists", alice()), "playlists", "playlist"))
	assert.Empty(t, ids(env.call(t, "getPlaylists", bob()), "playlists", "playlist"))
	assert.Equal(t, 70, errorCode(env.call(t, "getPlaylist", bob(), "id", plID)))
	assert.Equal(t, 70, errorCode(env.call(t, "deletePlaylist", bob(), "id", plID)))
	assert.NotEqual(t, -1, errorCode(env.call(t, "createPlaylist", bob(), "name", "Sneaky", "songId", private)),
		"a song bob may not see")

	// Remove by position (before the call), then append.
	assert.Equal(t, -1, errorCode(env.call(t, "updatePlaylist", alice(), "playlistId", plID, "name", "Mix 2",
		"songIndexToRemove", "0", "songIndexToRemove", "2", "songIdToAdd", shared)))
	got := env.call(t, "getPlaylist", alice(), "id", plID)
	assert.Equal(t, "Mix 2", got["playlist"].(map[string]any)["name"])
	assert.Equal(t, []string{private, shared}, ids(got, "playlist", "entry"))

	// createPlaylist with playlistId replaces the songs.
	replaced := env.call(t, "createPlaylist", alice(), "playlistId", plID, "songId", shared)
	assert.Equal(t, []string{shared}, ids(replaced, "playlist", "entry"))

	params := alice()
	params.Set("id", "pl-"+plID)
	w := env.raw("getCoverArt", params)
	assert.Equal(t, env.coverBytes(t, env.sharedAlbum), w.Body.String())

	assert.Equal(t, -1, errorCode(env.call(t, "deletePlaylist", alice(), "id", plID)))
	assert.Empty(t, ids(env.call(t, "getPlaylists", alice()), "playlists", "playlist"))
}

func TestSubsonic_Lyrics(t *testing.T) {
	env := newSubsonicEnv(t)
	lrc := strings.TrimSuffix(env.sharedFile, ".flac") + ".lrc"
	require.NoError(t, os.WriteFile(lrc, []byte("[00:01.50]Hello\n[00:03.00]World\n"), 0o644))

	r := env.call(t, "getLyricsBySongId", alice(), "id", id(env.sharedTrack))
	list := r["lyricsList"].(map[string]any)["structuredLyrics"].([]any)
	require.Len(t, list, 1)
	l := list[0].(map[string]any)
	assert.Equal(t, true, l["synced"])
	assert.Equal(t, "Shared Song", l["displayTitle"])
	assert.Equal(t, []any{
		map[string]any{"start": 1500.0, "value": "Hello"},
		map[string]any{"start": 3000.0, "value": "World"},
	}, l["line"])

	plain := env.call(t, "getLyrics", alice(), "artist", "shared artist", "title", "shared song")
	assert.Equal(t, "Hello\nWorld", plain["lyrics"].(map[string]any)["value"])

	// No lyrics anywhere (no online lookup configured): an empty list.
	r = env.call(t, "getLyricsBySongId", alice(), "id", id(env.privateTrack))
	assert.Empty(t, r["lyricsList"].(map[string]any)["structuredLyrics"])
}

func TestSubsonic_UnknownEndpoint(t *testing.T) {
	env := newSubsonicEnv(t)
	r := env.call(t, "getPodcasts", alice())
	assert.Equal(t, 70, errorCode(r))
}

func TestSubsonic_SimilarSongs2(t *testing.T) {
	env := newSubsonicEnv(t)
	artistOf := func(albumID int64) string {
		return env.call(t, "getAlbum", alice(), "id", id(albumID))["album"].(map[string]any)["artistId"].(string)
	}
	shared, private := artistOf(env.sharedAlbum), artistOf(env.privateAlbum)

	// The artist's own songs come first, then the same genre.
	got := ids(env.call(t, "getSimilarSongs2", alice(), "id", shared, "count", "5"), "similarSongs2", "song")
	assert.Equal(t, []string{id(env.sharedTrack), id(env.privateTrack)}, got)
	assert.Len(t, ids(env.call(t, "getSimilarSongs2", alice(), "id", shared, "count", "1"), "similarSongs2", "song"), 1)

	// Never a song from a library the user may not see.
	assert.Equal(t, []string{id(env.sharedTrack)}, ids(env.call(t, "getSimilarSongs2", bob(), "id", shared), "similarSongs2", "song"))
	assert.Equal(t, 70, errorCode(env.call(t, "getSimilarSongs2", bob(), "id", private)))
	assert.Equal(t, 10, errorCode(env.call(t, "getSimilarSongs2", bob())))
}
