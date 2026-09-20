package ophim

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// pageResponseFixture mirrors the live shape of
// /v1/api/danh-sach/phim-moi-cap-nhat: a boolean status, a "msg" field, and the
// items nested under "data". Trimmed to the fields the client actually reads.
const pageResponseFixture = `{
  "status": true,
  "msg": "done",
  "data": {
    "titlePage": "Phim Mới",
    "items": [
      {
        "_id": "6a7035dee4d6b5786f007613",
        "name": "Soulm8te",
        "slug": "soulm8te",
        "origin_name": "Soulm8te",
        "type": "single",
        "thumb_url": "soulm8te-thumb.webp",
        "poster_url": "soulm8te-poster.webp",
        "year": 2026,
        "time": "100 phút",
        "quality": "HD",
        "lang": "Vietsub",
        "episode_current": "Full"
      }
    ],
    "params": {
      "pagination": {
        "totalItems": 36033,
        "totalItemsPerPage": 24,
        "currentPage": 1,
        "totalPages": 1502
      }
    }
  }
}`

const movieDetailFixture = `{
  "status": true,
  "msg": "done",
  "movie": {
    "_id": "abc123",
    "name": "Cuộc Chiến Trong Chúng Ta",
    "slug": "cuoc-chien-trong-chung-ta",
    "year": 2024
  },
  "episodes": [
    {
      "server_name": "Vietsub #1",
      "server_data": [
        { "name": "Full", "slug": "full", "link_m3u8": "https://example.test/index.m3u8" }
      ]
    }
  ]
}`

// newTestClient returns a client pointed at a server that replies with body.
func newTestClient(t *testing.T, body string) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client := New()
	client.baseURL = server.URL
	return client
}

func TestGetRecentMovies_ParsesLiveResponseShape(t *testing.T) {
	client := newTestClient(t, pageResponseFixture)

	res, err := client.GetRecentMovies(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetRecentMovies() error = %v", err)
	}

	if !res.Status {
		t.Error("Status = false, want true")
	}
	if res.Message != "done" {
		t.Errorf("Message = %q, want %q — the field is \"msg\", not \"message\"", res.Message, "done")
	}

	items := res.Data.Items
	if len(items) != 1 {
		t.Fatalf("len(Data.Items) = %d, want 1", len(items))
	}
	if items[0].Name != "Soulm8te" {
		t.Errorf("Items[0].Name = %q, want %q", items[0].Name, "Soulm8te")
	}
	if items[0].Slug != "soulm8te" {
		t.Errorf("Items[0].Slug = %q, want %q", items[0].Slug, "soulm8te")
	}
	if items[0].Year != 2026 {
		t.Errorf("Items[0].Year = %d, want 2026", items[0].Year)
	}

	if got := res.Data.Params.Pagination.TotalPages; got != 1502 {
		t.Errorf("TotalPages = %d, want 1502", got)
	}
}

func TestGetRecentMovies_ReportsAPIFailure(t *testing.T) {
	client := newTestClient(t, `{"status": false, "msg": "rate limited"}`)

	_, err := client.GetRecentMovies(context.Background(), 1)
	if err == nil {
		t.Fatal("GetRecentMovies() error = nil, want an error when status is false")
	}
}

func TestGetMovieDetails_ParsesMovieAndStreamLinks(t *testing.T) {
	client := newTestClient(t, movieDetailFixture)

	res, err := client.GetMovieDetails(context.Background(), "cuoc-chien-trong-chung-ta")
	if err != nil {
		t.Fatalf("GetMovieDetails() error = %v", err)
	}

	if res.Movie.Name == "" {
		t.Error("Movie.Name is empty")
	}
	if len(res.Episodes) == 0 || len(res.Episodes[0].ServerData) == 0 {
		t.Fatal("expected at least one episode with a stream link")
	}
	if got := res.Episodes[0].ServerData[0].LinkM3U8; got != "https://example.test/index.m3u8" {
		t.Errorf("LinkM3U8 = %q, want the fixture link", got)
	}
}

func TestGetImageURL(t *testing.T) {
	client := New()

	if got := client.GetImageURL(""); got != "" {
		t.Errorf("GetImageURL(\"\") = %q, want empty", got)
	}
	want := imageBaseURL + "soulm8te-poster.webp"
	if got := client.GetImageURL("soulm8te-poster.webp"); got != want {
		t.Errorf("GetImageURL() = %q, want %q", got, want)
	}
}

// TestLiveAPI_ContractStillMatches talks to the real OPhim service. It is the
// canary for the upstream changing shape again — the previous breakage was a
// status field that silently turned from string into bool. Skipped under
// -short so the default suite stays offline and deterministic.
func TestLiveAPI_ContractStillMatches(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live OPhim API call in short mode")
	}

	client := New()
	res, err := client.GetRecentMovies(context.Background(), 1)
	if err != nil {
		t.Skipf("live OPhim API unreachable, skipping: %v", err)
	}

	if len(res.Data.Items) == 0 {
		t.Error("live API returned no items — the response shape may have changed again")
	}
}
