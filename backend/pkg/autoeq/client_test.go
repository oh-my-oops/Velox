package autoeq

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testIndex = `# Index
This is a list of all equalization profiles.

- [1MORE Aero (ANC Off)](./HypetheSonics/GRAS%20RA0045%20in-ear/1MORE%20Aero%20(ANC%20Off)) by HypetheSonics on GRAS RA0045
- [Sennheiser HD 650](./oratory1990/over-ear/Sennheiser%20HD%20650) by oratory1990
not an entry
`

const testProfile = "Preamp: -6.1 dB\r\n" +
	"Filter 1: ON LSC Fc 105 Hz Gain 6.4 dB Q 0.70\r\n" +
	"Filter 2: ON PK Fc 8800 Hz Gain 5.1 dB Q 1.42\r\n" +
	"Filter 3: OFF PK Fc 118 Hz Gain -3.1 dB Q 0.50\r\n" +
	"Filter 4: ON HSC Fc 10000 Hz Gain -2.1 dB Q 0.70\r\n"

func testServer(t *testing.T) *Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Velox/test", r.Header.Get("User-Agent"))
		switch r.URL.EscapedPath() {
		case "/INDEX.md":
			_, _ = w.Write([]byte(testIndex))
		case "/HypetheSonics/GRAS%20RA0045%20in-ear/1MORE%20Aero%20%28ANC%20Off%29/1MORE%20Aero%20%28ANC%20Off%29%20ParametricEQ.txt":
			_, _ = w.Write([]byte(testProfile))
		case "/broken/over-ear/Broken/Broken%20ParametricEQ.txt":
			w.WriteHeader(http.StatusBadGateway)
		case "/empty/over-ear/Empty/Empty%20ParametricEQ.txt":
			_, _ = w.Write([]byte("Preamp: -1 dB\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c := New("Velox/test")
	c.baseURL = srv.URL
	return c
}

func TestIndex(t *testing.T) {
	list, err := testServer(t).Index(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []Headphone{
		{Name: "1MORE Aero (ANC Off)", Source: "HypetheSonics", Rig: "GRAS RA0045", Path: "HypetheSonics/GRAS RA0045 in-ear/1MORE Aero (ANC Off)"},
		{Name: "Sennheiser HD 650", Source: "oratory1990", Path: "oratory1990/over-ear/Sennheiser HD 650"},
	}, list)
}

func TestProfile(t *testing.T) {
	c := testServer(t)

	p, err := c.Profile(context.Background(), "HypetheSonics/GRAS RA0045 in-ear/1MORE Aero (ANC Off)")
	require.NoError(t, err)
	assert.Equal(t, &Profile{
		Name:   "1MORE Aero (ANC Off)",
		Preamp: -6.1,
		Filters: []Filter{
			{Type: "lowshelf", Freq: 105, Gain: 6.4, Q: 0.7},
			{Type: "peaking", Freq: 8800, Gain: 5.1, Q: 1.42},
			{Type: "highshelf", Freq: 10000, Gain: -2.1, Q: 0.7},
		},
	}, p, "switched-off filters are left out")

	_, err = c.Profile(context.Background(), "nobody/over-ear/Missing")
	assert.ErrorIs(t, err, ErrNotFound)

	_, err = c.Profile(context.Background(), "broken/over-ear/Broken")
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)

	_, err = c.Profile(context.Background(), "empty/over-ear/Empty")
	assert.Error(t, err, "a profile without filters is broken")
}
