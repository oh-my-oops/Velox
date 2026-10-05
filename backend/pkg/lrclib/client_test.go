package lrclib

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Velox/test", r.Header.Get("User-Agent"))
		assert.Equal(t, "267", r.URL.Query().Get("duration"), "duration is rounded to whole seconds")
		switch r.URL.Query().Get("track_name") {
		case "Synced":
			_, _ = w.Write([]byte(`{"plainLyrics":"plain","syncedLyrics":"[00:01.00]synced"}`))
		case "Plain":
			_, _ = w.Write([]byte(`{"plainLyrics":"plain","syncedLyrics":null}`))
		case "Instrumental":
			_, _ = w.Write([]byte(`{"instrumental":true,"plainLyrics":null,"syncedLyrics":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := New("Velox/test")
	c.baseURL = srv.URL

	tests := []struct {
		title string
		want  string
	}{
		{"Synced", "[00:01.00]synced"},
		{"Plain", "plain"},
		{"Instrumental", ""},
		{"Missing", ""},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			got, err := c.Get(context.Background(), "Artist", tt.title, "Album", 266.6)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
