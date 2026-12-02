package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/service/m3uparser"
)

var liveTVTestSecret = []byte("livetv-test-secret")

// newLiveTVTestMux serves the live TV routes from a migrated database that
// holds one active playlist (id 1).
func newLiveTVTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "livetv.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))
	_, err = db.Exec(`INSERT INTO live_playlists (id, name, url, is_active) VALUES (1, 'IPTV', 'http://iptv.invalid/list.m3u', 1)`)
	require.NoError(t, err)

	repo := repository.NewLiveTVRepo(db)
	h := NewLiveTVHandler(repo, service.NewLiveTVService(repo, m3uparser.New()), nil, liveTVTestSecret)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux, db
}

// signedProxyPath is the proxy link the server would mint for u.
func signedProxyPath(u string, exp int64) string {
	v := url.Values{}
	v.Set("u", u)
	v.Set("exp", strconv.FormatInt(exp, 10))
	v.Set("sig", signProxyURL(liveTVTestSecret, u, exp, upstreamHeaders{}))
	return "/api/livetv/proxy?" + v.Encode()
}

func TestLiveTVHandler_ErrorCodes(t *testing.T) {
	mux, db := newLiveTVTestMux(t)

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream secret page", http.StatusNotFound)
	}))
	t.Cleanup(failing.Close)
	locked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "sign in", http.StatusUnauthorized)
	}))
	t.Cleanup(locked.Close)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close() // nothing listens there any more

	_, err := db.Exec(`INSERT INTO live_channels (id, playlist_id, name, stream_url) VALUES
		(1, 1, 'No URL', ''),
		(2, 1, 'Bad URL', 'http://bad host/live.m3u8'),
		(3, 1, 'Failing source', ?),
		(4, 1, 'Gone source', ?),
		(5, 1, 'Locked source', ?)`, failing.URL+"/live.m3u8", gone.URL+"/live.m3u8", locked.URL+"/live.m3u8")
	require.NoError(t, err)

	future := time.Now().Add(time.Hour).Unix()
	tests := []struct {
		name         string
		method, path string
		body         string
		signedOut    bool
		status       int
		code         string
		field        string // the errorTrace field of a validation error
	}{
		{name: "channel id not a number", method: http.MethodGet, path: "/api/livetv/channels/abc", status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "missing channel", method: http.MethodGet, path: "/api/livetv/channels/999", status: 404, code: "LIVETV:10001"},
		{name: "toggle missing channel", method: http.MethodPost, path: "/api/livetv/channels/999/toggle-hidden", status: 404, code: "LIVETV:10001"},
		{name: "toggle id not a number", method: http.MethodPost, path: "/api/livetv/channels/abc/toggle-hidden", status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "recent channels signed out", method: http.MethodGet, path: "/api/livetv/channels/recent", signedOut: true, status: 401, code: "AUTH:10003"},
		{name: "create body not JSON", method: http.MethodPost, path: "/api/livetv/playlists", body: "{", status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "playlist id not a number", method: http.MethodPut, path: "/api/livetv/playlists/abc", body: "{}", status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "update body not JSON", method: http.MethodPut, path: "/api/livetv/playlists/1", body: "{", status: 400, code: apperror.CodeValidation, field: "body"},
		{name: "update missing playlist", method: http.MethodPut, path: "/api/livetv/playlists/999", body: "{}", status: 404, code: "LIVETV:10002"},
		{name: "delete missing playlist", method: http.MethodDelete, path: "/api/livetv/playlists/999", status: 404, code: "LIVETV:10002"},
		{name: "sync missing playlist", method: http.MethodPost, path: "/api/livetv/playlists/999/sync", status: 404, code: "LIVETV:10002"},
		{name: "stream id not a number", method: http.MethodGet, path: "/api/livetv/stream/abc", status: 400, code: apperror.CodeValidation, field: "channelId"},
		{name: "stream missing channel", method: http.MethodGet, path: "/api/livetv/stream/999", status: 404, code: "LIVETV:10001"},
		{name: "channel without stream url", method: http.MethodGet, path: "/api/livetv/stream/1", status: 502, code: "LIVETV:10003"},
		{name: "stream url can't be requested", method: http.MethodGet, path: "/api/livetv/stream/2", status: 400, code: "LIVETV:10004"},
		{name: "source answers an error", method: http.MethodGet, path: "/api/livetv/stream/3", status: 404, code: "LIVETV:10008"},
		{name: "source asks for a sign-in", method: http.MethodGet, path: "/api/livetv/stream/5", status: 502, code: "LIVETV:10008"},
		{name: "source unreachable", method: http.MethodGet, path: "/api/livetv/stream/4", status: 502, code: "LIVETV:10007"},
		{name: "proxy without signature", method: http.MethodGet, path: "/api/livetv/proxy?u=http%3A%2F%2Fcdn%2Fa.ts&exp=1", status: 400, code: apperror.CodeValidation, field: "sig"},
		{name: "proxy exp not a number", method: http.MethodGet, path: "/api/livetv/proxy?u=http%3A%2F%2Fcdn%2Fa.ts&sig=00&exp=soon", status: 400, code: apperror.CodeValidation, field: "exp"},
		{name: "proxy link expired", method: http.MethodGet, path: signedProxyPath("http://cdn.invalid/a.ts", time.Now().Add(-time.Minute).Unix()), status: 403, code: "LIVETV:10005"},
		{name: "proxy link tampered", method: http.MethodGet, path: strings.Replace(signedProxyPath("http://cdn.invalid/a.ts", future), "a.ts", "b.ts", 1), status: 403, code: "LIVETV:10006"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			// Stream requests stay anonymous, as from an external player.
			if !tt.signedOut && !strings.HasPrefix(tt.path, "/api/livetv/stream/") {
				req = req.WithContext(auth.ContextWithUser(req.Context(), 1, true))
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			var resp apperror.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), w.Body.String())
			assert.Equal(t, tt.status, resp.Status)
			assert.Equal(t, tt.code, resp.ErrorCode)
			if tt.field != "" {
				require.Len(t, resp.ErrorTrace, 1)
				assert.Equal(t, tt.field, resp.ErrorTrace[0].Field)
			}
			assert.NotContains(t, w.Body.String(), "upstream secret page", "the source's text stays out")
		})
	}
}

// The manifest and its segments go out as the source's bytes, not wrapped.
func TestLiveTVHandler_StreamStaysRaw(t *testing.T) {
	mux, db := newLiveTVTestMux(t)
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/live.m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			fmt.Fprint(w, "#EXTM3U\n#EXTINF:10.0,\nseg1.ts\n")
		case "/seg1.ts":
			w.Header().Set("Content-Type", "video/mp2t")
			fmt.Fprint(w, "segment-bytes")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(source.Close)
	_, err := db.Exec(`INSERT INTO live_channels (id, playlist_id, name, stream_url) VALUES (1, 1, 'Live', ?)`, source.URL+"/live.m3u8")
	require.NoError(t, err)

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/livetv/stream/1", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "application/vnd.apple.mpegurl", w.Header().Get("Content-Type"))
	lines := strings.Split(w.Body.String(), "\n")
	require.GreaterOrEqual(t, len(lines), 3)
	assert.Equal(t, "#EXTM3U", lines[0])
	require.True(t, strings.HasPrefix(lines[2], "/api/livetv/proxy?"), w.Body.String())

	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, lines[2], nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "segment-bytes", w.Body.String())
	assert.Equal(t, "video/mp2t", w.Header().Get("Content-Type"))
}

func TestLiveTVHandler_ChannelsPage(t *testing.T) {
	mux, db := newLiveTVTestMux(t)
	_, err := db.Exec(`INSERT INTO live_channels (playlist_id, name, group_title, stream_url) VALUES
		(1, 'Sport 1', 'Sports', 'http://s/1'),
		(1, 'Sport 2', 'Sports', 'http://s/2'),
		(1, 'Sport 3', 'Sports', 'http://s/3'),
		(1, 'News 1', 'News', 'http://n/1')`)
	require.NoError(t, err)

	tests := []struct {
		query      string
		items      int
		pagination string
	}{
		{"", 4, `{"page":1,"pageSize":100,"totalPages":1,"total":4}`},
		{"?page=1&pageSize=3", 3, `{"page":1,"pageSize":3,"totalPages":2,"total":4}`},
		{"?page=2&pageSize=3", 1, `{"page":2,"pageSize":3,"totalPages":2,"total":4}`},
		{"?limit=2&offset=2", 2, `{"page":2,"pageSize":2,"totalPages":2,"total":4}`},
		{"?group=Sports&page=2&pageSize=2", 1, `{"page":2,"pageSize":2,"totalPages":2,"total":3}`},
		{"?limit=0", 4, `{"page":1,"pageSize":100,"totalPages":1,"total":4}`},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/livetv/channels"+tt.query, nil)
			req = req.WithContext(auth.ContextWithUser(req.Context(), 1, false))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			var body struct {
				Data       []json.RawMessage `json:"data"`
				Pagination json.RawMessage   `json:"pagination"`
				StatusCode int               `json:"statusCode"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Len(t, body.Data, tt.items)
			assert.JSONEq(t, tt.pagination, string(body.Pagination))
			assert.Equal(t, http.StatusOK, body.StatusCode)
		})
	}
}
