package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
)

func TestResolveTMDbSize(t *testing.T) {
	tests := []struct {
		imageType string
		width     string
		want      string
		ok        bool
	}{
		{"poster", "500", "w500", true},
		{"poster", "400", "w500", true},
		{"poster", "0", "w500", true},
		{"poster", "invalid", "w500", true},
		{"poster", "original", "original", true},
		{"poster", "9999", "original", true},

		{"backdrop", "780", "w780", true},
		{"backdrop", "500", "w780", true},
		{"backdrop", "0", "w780", true},

		{"still", "185", "w185", true},
		{"logo", "154", "w154", true},

		{"unknown", "500", "", false},
	}

	for _, tt := range tests {
		got, ok := resolveTMDbSize(tt.imageType, tt.width)
		if ok != tt.ok || got != tt.want {
			t.Errorf("resolveTMDbSize(%q, %q) = %q, %v; want %q, %v", tt.imageType, tt.width, got, ok, tt.want, tt.ok)
		}
	}
}

// tmdbStub answers the image client's requests in place of TMDb.
type tmdbStub func(*http.Request) (*http.Response, error)

func (f tmdbStub) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestImageHandler_Errors(t *testing.T) {
	tmdb := func(status int, err error) *ImageHandler {
		return &ImageHandler{client: &http.Client{Transport: tmdbStub(func(*http.Request) (*http.Response, error) {
			if err != nil {
				return nil, err
			}
			return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		})}}
	}
	poster := func() *http.Request {
		return libReq("GET", "/api/images/tmdb/poster/abc.jpg", "", "type", "poster", "path", "abc.jpg")
	}

	runLibErrCases(t, []libErrCase{
		{"path climbs out", tmdb(200, nil).Serve, libReq("GET", "/api/images/tmdb/poster/x", "", "type", "poster", "path", "../x.jpg"), 400, apperror.CodeValidation},
		{"unknown type", tmdb(200, nil).Serve, libReq("GET", "/api/images/tmdb/banner/x.jpg", "", "type", "banner", "path", "x.jpg"), 400, apperror.CodeValidation},
		{"tmdb unreachable", tmdb(0, errors.New("dial tcp: i/o timeout")).Serve, poster(), 502, "IMAGE:10001"},
		{"tmdb has no such image", tmdb(404, nil).Serve, poster(), 404, "IMAGE:10002"},
		{"tmdb fails", tmdb(503, nil).Serve, poster(), 503, "IMAGE:10002"},
		{"tmdb asks for a sign-in", tmdb(401, nil).Serve, poster(), 502, "IMAGE:10002"},
	})
}
