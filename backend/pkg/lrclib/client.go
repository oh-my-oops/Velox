// Package lrclib looks up song lyrics on LRCLIB (https://lrclib.net), a free
// lyrics database with time-synced (LRC) lyrics. No API key is needed.
package lrclib

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://lrclib.net/api"

type Client struct {
	http      *http.Client
	userAgent string
	baseURL   string
}

// New creates a client. LRCLIB asks every app to send a User-Agent naming
// itself, its version and its homepage.
func New(userAgent string) *Client {
	return &Client{
		http:      &http.Client{Timeout: 15 * time.Second},
		userAgent: userAgent,
		baseURL:   baseURL,
	}
}

type lyricsRecord struct {
	Instrumental bool   `json:"instrumental"`
	PlainLyrics  string `json:"plainLyrics"`
	SyncedLyrics string `json:"syncedLyrics"`
}

// Get returns the lyrics of a track: LRC text when LRCLIB has time-synced
// lyrics, plain text otherwise, and "" when it has none. Duration (seconds)
// must be within a couple of seconds of LRCLIB's record to match.
func (c *Client) Get(ctx context.Context, artist, title, album string, duration float64) (string, error) {
	q := url.Values{}
	q.Set("artist_name", artist)
	q.Set("track_name", title)
	q.Set("album_name", album)
	q.Set("duration", strconv.Itoa(int(math.Round(duration))))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/get?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("lrclib request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("lrclib: unexpected status %d", resp.StatusCode)
	}

	var rec lyricsRecord
	if err := json.NewDecoder(resp.Body).Decode(&rec); err != nil {
		return "", fmt.Errorf("lrclib: decode response: %w", err)
	}
	if rec.Instrumental {
		return "", nil
	}
	if rec.SyncedLyrics != "" {
		return rec.SyncedLyrics, nil
	}
	return rec.PlainLyrics, nil
}
