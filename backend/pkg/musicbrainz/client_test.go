package musicbrainz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := New("Velox/test")
	c.baseURL = srv.URL
	c.limiter = rate.NewLimiter(rate.Inf, 1)
	return c
}

func TestFindArtist(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Velox/test", r.Header.Get("User-Agent"))
		assert.Equal(t, "/artist", r.URL.Path)
		switch r.URL.Query().Get("query") {
		case `"Beyonce"`:
			_, _ = w.Write([]byte(`{"artists":[
				{"id":"low","score":72,"name":"Beyonce Bowels"},
				{"id":"bey","score":100,"name":"Beyoncé","aliases":[{"name":"Beyonce"}]}]}`))
		case `"AC-DC"`:
			_, _ = w.Write([]byte(`{"artists":[{"id":"acdc","score":100,"name":"AC/DC"}]}`))
		case `"Weak"`:
			_, _ = w.Write([]byte(`{"artists":[{"id":"weak","score":80,"name":"Weak"}]}`))
		case `"Say \"Hi\""`:
			_, _ = w.Write([]byte(`{"artists":[]}`))
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})

	tests := []struct {
		name    string
		want    string
		wantErr bool
	}{
		{name: "Beyonce", want: "bey"}, // alias match
		{name: "AC-DC", want: "acdc"},  // punctuation ignored
		{name: "Weak", want: ""},       // score too low
		{name: `Say "Hi"`, want: ""},   // quotes escaped
		{name: "Down", wantErr: true},  // rate limited
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.FindArtist(context.Background(), tt.name)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFindReleaseGroup(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/release-group", r.URL.Path)
		assert.Equal(t, `releasegroup:"Watch the Throne" AND artist:"JAY-Z & Kanye West"`, r.URL.Query().Get("query"))
		_, _ = w.Write([]byte(`{"release-groups":[
			{"id":"other","score":95,"title":"Watch the Throne (Deluxe)","artist-credit":[{"name":"JAY‐Z","joinphrase":" & "},{"name":"Kanye West"}]},
			{"id":"wtt","score":100,"title":"Watch the Throne","artist-credit":[{"name":"JAY‐Z","joinphrase":" & "},{"name":"Kanye West"}]}]}`))
	})

	got, err := c.FindReleaseGroup(context.Background(), "Watch the Throne", "JAY-Z & Kanye West")
	require.NoError(t, err)
	assert.Equal(t, "wtt", got)
}

func TestCoverURL(t *testing.T) {
	c := New("Velox/test")
	assert.Equal(t, "https://coverartarchive.org/release-group/abc/front-500", c.CoverURL("release-group", "abc"))
}
