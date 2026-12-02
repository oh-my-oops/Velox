package metadata

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/pkg/nameparser"
	"github.com/oh-my-oops/velox/pkg/tmdb"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(t *testing.T, status int, body any) *http.Response {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(string(b))),
	}
}

// TMDb knows these titles only by their English names, so the first name of "X aka Y" finds nothing.
func TestMatchFallsBackToAltTitle(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		searchPath  string
		wantTMDbID  int
		wantQueries []string
	}{
		{
			name:        "movie",
			filename:    "Yip.Man.AKA.Ip.Man.2008.1080p.BluRay.x264-RO.mkv",
			searchPath:  "/3/search/movie",
			wantTMDbID:  14756,
			wantQueries: []string{"Yip Man", "Ip Man"},
		},
		{
			name:        "TV show",
			filename:    "Soi Day Chuyen Dinh Menh aka My Lucky Star 2007 S01E02 ViE 1080p WEB-DL.mkv",
			searchPath:  "/3/search/tv",
			wantTMDbID:  6710,
			wantQueries: []string{"Soi Day Chuyen Dinh Menh", "My Lucky Star"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queries []string
			rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case tt.searchPath:
					query := req.URL.Query().Get("query")
					queries = append(queries, query)
					results := []map[string]any{}
					switch query {
					case "Ip Man":
						results = append(results, map[string]any{"id": 14756, "title": "Ip Man", "release_date": "2008-12-12"})
					case "My Lucky Star":
						results = append(results, map[string]any{"id": 6710, "name": "My Lucky Star", "first_air_date": "2007-03-01"})
					}
					return jsonResponse(t, http.StatusOK, map[string]any{"page": 1, "results": results}), nil
				case "/3/movie/14756":
					return jsonResponse(t, http.StatusOK, map[string]any{"id": 14756, "title": "Ip Man", "release_date": "2008-12-12"}), nil
				case "/3/tv/6710":
					return jsonResponse(t, http.StatusOK, map[string]any{"id": 6710, "name": "My Lucky Star", "first_air_date": "2007-03-01"}), nil
				case "/3/tv/6710/season/1":
					return jsonResponse(t, http.StatusNotFound, map[string]any{}), nil
				}
				t.Errorf("unexpected TMDb request: %s", req.URL.String())
				return jsonResponse(t, http.StatusNotFound, map[string]any{}), nil
			})
			m := NewMatcher(tmdb.NewWithHTTPClient("test-token", &http.Client{Transport: rt}))
			parsed := nameparser.Parse(tt.filename)

			var found bool
			var tmdbID int
			if parsed.MediaType == "episode" {
				got, err := m.MatchTVShow(context.Background(), parsed, "fshare://TEST")
				if err != nil {
					t.Fatalf("MatchTVShow: %v", err)
				}
				found, tmdbID = got.Found, got.TMDbID
			} else {
				got, err := m.MatchMovie(context.Background(), parsed, "fshare://TEST")
				if err != nil {
					t.Fatalf("MatchMovie: %v", err)
				}
				found, tmdbID = got.Found, got.TMDbID
			}

			if !found || tmdbID != tt.wantTMDbID {
				t.Errorf("match = (found %v, tmdb %d), want tmdb %d", found, tmdbID, tt.wantTMDbID)
			}
			if !slices.Equal(queries, tt.wantQueries) {
				t.Errorf("queries = %q, want %q", queries, tt.wantQueries)
			}
		})
	}
}
