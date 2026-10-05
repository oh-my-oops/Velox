// Package theaudiodb reads artist photos and biographies from TheAudioDB
// (https://www.theaudiodb.com) by MusicBrainz id, using the free public key.
package theaudiodb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

// The free key allows 30 requests a minute.
const baseURL = "https://www.theaudiodb.com/api/v1/json/123"

type Client struct {
	http    *http.Client
	baseURL string
	limiter *rate.Limiter
}

func New() *Client {
	return &Client{
		http:    &http.Client{Timeout: 15 * time.Second},
		baseURL: baseURL,
		limiter: rate.NewLimiter(rate.Every(2*time.Second), 1),
	}
}

type Artist struct {
	ThumbURL  string // square photo
	Biography string // English
}

// ArtistByMBID returns what TheAudioDB knows about an artist, or nil when it
// doesn't know them.
func (c *Client) ArtistByMBID(ctx context.Context, mbid string) (*Artist, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/artist-mb.php?i="+url.QueryEscape(mbid), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("theaudiodb request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("theaudiodb: unexpected status %d", resp.StatusCode)
	}

	var res struct {
		Artists []struct {
			Thumb       string `json:"strArtistThumb"`
			BiographyEN string `json:"strBiographyEN"`
			Biography   string `json:"strBiography"`
		} `json:"artists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("theaudiodb: decode response: %w", err)
	}
	if len(res.Artists) == 0 {
		return nil, nil
	}

	a := res.Artists[0]
	bio := a.BiographyEN
	if bio == "" {
		// Newer records keep the English text here.
		bio = a.Biography
	}
	return &Artist{ThumbURL: a.Thumb, Biography: strings.TrimSpace(bio)}, nil
}
