package opensubs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// redirectTransport sends every request to the test server, keeping the path.
type redirectTransport struct{ target *url.URL }

func (rt redirectTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme = rt.target.Scheme
	r.URL.Host = rt.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

func TestClient_Download(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		fileStatus int
		wantErr    bool
	}{
		{"subtitle file served", http.StatusOK, false},
		{"subtitle link refused", http.StatusForbidden, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mux := http.NewServeMux()
			mux.HandleFunc("POST /api/v1/login", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"token":"tok"}`))
			})
			// Mirrors the real API: no Accept header gets a 503 HTML page.
			mux.HandleFunc("POST /api/v1/download", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Accept") == "" {
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = w.Write([]byte("<html>Error 503</html>"))
					return
				}
				_, _ = w.Write([]byte(`{"link":"https://www.opensubtitles.com/file/1","file_name":"movie.vi.srt"}`))
			})
			mux.HandleFunc("GET /file/1", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.fileStatus)
				_, _ = w.Write([]byte("1\n00:00:01,000 --> 00:00:02,000\nXin chào\n"))
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()

			target, err := url.Parse(srv.URL)
			require.NoError(t, err)
			c := New("key", "user", "pass")
			c.http = &http.Client{Transport: redirectTransport{target: target}}

			data, name, err := c.Download(context.Background(), "42")
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "movie.vi.srt", name)
			assert.Contains(t, string(data), "Xin chào")
		})
	}
}
