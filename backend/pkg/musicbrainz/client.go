// Package musicbrainz finds MusicBrainz ids for artists and albums, and album
// art on the Cover Art Archive. MusicBrainz allows one request per second and
// asks every app to send a User-Agent naming itself.
package musicbrainz

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"golang.org/x/time/rate"
)

const (
	baseURL     = "https://musicbrainz.org/ws/2"
	coverArtURL = "https://coverartarchive.org"

	// minScore is the lowest search score (0-100) accepted as a match.
	minScore = 90
)

type Client struct {
	http        *http.Client
	userAgent   string
	baseURL     string
	coverArtURL string
	limiter     *rate.Limiter
}

func New(userAgent string) *Client {
	return &Client{
		http:        &http.Client{Timeout: 15 * time.Second},
		userAgent:   userAgent,
		baseURL:     baseURL,
		coverArtURL: coverArtURL,
		limiter:     rate.NewLimiter(rate.Every(time.Second), 1),
	}
}

// FindArtist returns the MBID of the artist called name, or "" when no search
// result is a confident match: its name or one of its aliases must equal name
// (ignoring case and punctuation) and MusicBrainz must score it 90+.
func (c *Client) FindArtist(ctx context.Context, name string) (string, error) {
	var res struct {
		Artists []struct {
			ID      string `json:"id"`
			Score   int    `json:"score"`
			Name    string `json:"name"`
			Aliases []struct {
				Name string `json:"name"`
			} `json:"aliases"`
		} `json:"artists"`
	}
	// No field prefix: searches names, sort names and aliases.
	if err := c.search(ctx, "artist", phrase(name), &res); err != nil {
		return "", err
	}

	want := matchKey(name)
	for _, a := range res.Artists {
		if a.Score < minScore {
			continue
		}
		if matchKey(a.Name) == want {
			return a.ID, nil
		}
		for _, alias := range a.Aliases {
			if matchKey(alias.Name) == want {
				return a.ID, nil
			}
		}
	}
	return "", nil
}

// FindReleaseGroup returns the MBID of the album (release group) with this
// title and artist credit, or "" when no search result is a confident match.
func (c *Client) FindReleaseGroup(ctx context.Context, title, artist string) (string, error) {
	var res struct {
		ReleaseGroups []struct {
			ID           string `json:"id"`
			Score        int    `json:"score"`
			Title        string `json:"title"`
			ArtistCredit []struct {
				Name       string `json:"name"`
				JoinPhrase string `json:"joinphrase"`
			} `json:"artist-credit"`
		} `json:"release-groups"`
	}
	query := "releasegroup:" + phrase(title) + " AND artist:" + phrase(artist)
	if err := c.search(ctx, "release-group", query, &res); err != nil {
		return "", err
	}

	for _, rg := range res.ReleaseGroups {
		if rg.Score < minScore || matchKey(rg.Title) != matchKey(title) {
			continue
		}
		var credit strings.Builder
		for _, ac := range rg.ArtistCredit {
			credit.WriteString(ac.Name + ac.JoinPhrase)
		}
		if matchKey(credit.String()) == matchKey(artist) {
			return rg.ID, nil
		}
	}
	return "", nil
}

// CoverURL is the Cover Art Archive address of the 500px front cover of a
// release or release group (kind "release" or "release-group").
func (c *Client) CoverURL(kind, mbid string) string {
	return c.coverArtURL + "/" + kind + "/" + url.PathEscape(mbid) + "/front-500"
}

func (c *Client) search(ctx context.Context, entity, query string, out any) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	q := url.Values{"query": {query}, "limit": {"5"}, "fmt": {"json"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+entity+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("musicbrainz request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("musicbrainz: unexpected status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("musicbrainz: decode response: %w", err)
	}
	return nil
}

// phrase quotes s as a Lucene phrase.
func phrase(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// matchKey reduces a name to lowercase letters and digits, so "AC/DC" matches
// "AC-DC". Names made only of symbols ("!!!") are kept as they are.
func matchKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return strings.TrimSpace(s)
	}
	return b.String()
}
