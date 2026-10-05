package theaudiodb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestArtistByMBID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/artist-mb.php", r.URL.Path)
		switch r.URL.Query().Get("i") {
		case "en":
			_, _ = w.Write([]byte(`{"artists":[{"strArtistThumb":"https://img/a.jpg","strBiographyEN":" English bio ","strBiography":"other"}]}`))
		case "fallback":
			_, _ = w.Write([]byte(`{"artists":[{"strArtistThumb":null,"strBiographyEN":null,"strBiography":"Bio"}]}`))
		case "unknown":
			_, _ = w.Write([]byte(`{"artists":null}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer srv.Close()

	c := New()
	c.baseURL = srv.URL
	c.limiter = rate.NewLimiter(rate.Inf, 1)
	ctx := context.Background()

	a, err := c.ArtistByMBID(ctx, "en")
	require.NoError(t, err)
	assert.Equal(t, &Artist{ThumbURL: "https://img/a.jpg", Biography: "English bio"}, a)

	a, err = c.ArtistByMBID(ctx, "fallback")
	require.NoError(t, err)
	assert.Equal(t, &Artist{Biography: "Bio"}, a)

	a, err = c.ArtistByMBID(ctx, "unknown")
	require.NoError(t, err)
	assert.Nil(t, a)

	_, err = c.ArtistByMBID(ctx, "limited")
	assert.Error(t, err)
}
