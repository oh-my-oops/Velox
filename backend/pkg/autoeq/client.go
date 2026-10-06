// Package autoeq reads headphone equalizer profiles from AutoEq
// (https://github.com/jaakkopasanen/AutoEq), which turned the measurements of
// thousands of headphones into EQ settings that make each sound neutral.
package autoeq

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://raw.githubusercontent.com/jaakkopasanen/AutoEq/master/results"

// maxBody bounds a download; the index is under 1 MB.
const maxBody = 8 << 20

// ErrNotFound means AutoEq has no file at that path.
var ErrNotFound = errors.New("autoeq: not found")

type Client struct {
	http      *http.Client
	userAgent string
	baseURL   string
}

func New(userAgent string) *Client {
	return &Client{
		http:      &http.Client{Timeout: 30 * time.Second},
		userAgent: userAgent,
		baseURL:   baseURL,
	}
}

// Headphone is one measured headphone. A model measured by several sources
// is listed once per source.
type Headphone struct {
	Name   string `json:"name"`
	Source string `json:"source"`        // who measured it, e.g. "oratory1990"
	Rig    string `json:"rig,omitempty"` // the measurement rig, for sources with several
	Path   string `json:"path"`          // names the profile: "oratory1990/over-ear/Sennheiser HD 650"
}

// Filter is one band of a parametric EQ.
type Filter struct {
	Type string  `json:"type"` // "peaking" | "lowshelf" | "highshelf"
	Freq float64 `json:"freq"` // Hz
	Gain float64 `json:"gain"` // dB
	Q    float64 `json:"q"`
}

// Profile is the EQ of one headphone. Preamp (dB) lowers the volume so the
// boosts don't clip.
type Profile struct {
	Name    string   `json:"name"`
	Preamp  float64  `json:"preamp"`
	Filters []Filter `json:"filters"`
}

// indexLineRe matches an entry of INDEX.md, e.g.
// "- [Sennheiser HD 650](./crinacle/GRAS%2043AG-7%20over-ear/Sennheiser%20HD%20650) by crinacle on GRAS 43AG-7".
// Names may contain parentheses, so the link ends at the last ") by ".
var indexLineRe = regexp.MustCompile(`^- \[(.+)\]\(\./(.+)\) by (.+)$`)

// Index lists every headphone AutoEq has a profile for, in its order: by
// name, then the most trusted source first.
func (c *Client) Index(ctx context.Context) ([]Headphone, error) {
	body, err := c.get(ctx, "INDEX.md")
	if err != nil {
		return nil, err
	}
	var list []Headphone
	for _, line := range strings.Split(string(body), "\n") {
		m := indexLineRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		p, err := url.PathUnescape(m[2])
		if err != nil {
			continue
		}
		source, rig, _ := strings.Cut(m[3], " on ")
		list = append(list, Headphone{Name: m[1], Source: source, Rig: rig, Path: p})
	}
	if len(list) == 0 {
		return nil, errors.New("autoeq: no headphones in the index")
	}
	return list, nil
}

// Profile returns the parametric EQ of the headphone at p, a Headphone.Path.
func (c *Client) Profile(ctx context.Context, p string) (*Profile, error) {
	name := path.Base(p)
	body, err := c.get(ctx, p+"/"+name+" ParametricEQ.txt")
	if err != nil {
		return nil, err
	}
	profile, err := parseProfile(string(body))
	if err != nil {
		return nil, err
	}
	profile.Name = name
	return profile, nil
}

var (
	preampRe = regexp.MustCompile(`^Preamp:\s*(-?[\d.]+)\s*dB`)
	// "Filter 1: ON LSC Fc 105 Hz Gain 6.4 dB Q 0.70"
	filterRe    = regexp.MustCompile(`^Filter\s+\d+:\s+ON\s+(\w+)\s+Fc\s+([\d.]+)\s*Hz\s+Gain\s+(-?[\d.]+)\s*dB\s+Q\s+([\d.]+)`)
	filterTypes = map[string]string{
		"PK": "peaking", "PEQ": "peaking",
		"LSC": "lowshelf", "LS": "lowshelf",
		"HSC": "highshelf", "HS": "highshelf",
	}
)

// parseProfile reads an Equalizer APO "ParametricEQ.txt" file.
func parseProfile(text string) (*Profile, error) {
	p := &Profile{Filters: []Filter{}}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if m := preampRe.FindStringSubmatch(line); m != nil {
			p.Preamp, _ = strconv.ParseFloat(m[1], 64)
			continue
		}
		m := filterRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		typ, ok := filterTypes[m[1]]
		freq, err1 := strconv.ParseFloat(m[2], 64)
		gain, err2 := strconv.ParseFloat(m[3], 64)
		q, err3 := strconv.ParseFloat(m[4], 64)
		if !ok || err1 != nil || err2 != nil || err3 != nil || freq <= 0 || freq > 24000 || q <= 0 {
			continue
		}
		p.Filters = append(p.Filters, Filter{Type: typ, Freq: freq, Gain: gain, Q: q})
	}
	if len(p.Filters) == 0 {
		return nil, errors.New("autoeq: no filters in the profile")
	}
	return p, nil
}

// get downloads a file under results/; p is unescaped.
func (c *Client) get(ctx context.Context, p string) ([]byte, error) {
	segments := strings.Split(p, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+strings.Join(segments, "/"), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("autoeq request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("autoeq: unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("autoeq: read response: %w", err)
	}
	return body, nil
}
