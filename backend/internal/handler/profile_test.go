package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupPreferencesHandler(t *testing.T) (*ProfileHandler, *repository.UserPreferencesRepo) {
	t.Helper()

	db, err := sql.Open("sqlite3", "file::memory:?_foreign_keys=on")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE user_preferences (
			user_id               INTEGER PRIMARY KEY,
			subtitle_language     TEXT DEFAULT '',
			audio_language        TEXT DEFAULT '',
			max_streaming_quality TEXT DEFAULT 'auto',
			theme                 TEXT DEFAULT 'dark',
			language              TEXT DEFAULT 'en',
			last_live_channel_id  INTEGER
		);
	`)
	require.NoError(t, err)

	prefsRepo := repository.NewUserPreferencesRepo(db)
	svc := service.NewProfileService(nil, prefsRepo, nil)
	return NewProfileHandler(svc), prefsRepo
}

func requestAsUser(t *testing.T, body string, userID int64) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/profile/preferences", strings.NewReader(body))
	return req.WithContext(auth.ContextWithUser(context.Background(), userID, false))
}

// The repository upserts every preference column, so a partial request body must
// be merged onto the stored row. Before this was handled, selecting a Live TV
// channel sent only last_live_channel_id and wiped the user's subtitle, audio,
// quality, theme and language settings.
func TestUpdatePreferences_PartialBodyKeepsOtherFields(t *testing.T) {
	handler, prefsRepo := setupPreferencesHandler(t)
	ctx := context.Background()

	stored := &model.UserPreferences{
		UserID:              7,
		SubtitleLanguage:    "vi",
		AudioLanguage:       "ja",
		MaxStreamingQuality: "1080p",
		Theme:               "light",
		Language:            "vi",
	}
	require.NoError(t, prefsRepo.Update(ctx, stored))

	w := httptest.NewRecorder()
	handler.UpdatePreferences(w, requestAsUser(t, `{"last_live_channel_id": 42}`, 7))
	require.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

	got, err := prefsRepo.Get(ctx, 7)
	require.NoError(t, err)

	assert.Equal(t, "vi", got.SubtitleLanguage)
	assert.Equal(t, "ja", got.AudioLanguage)
	assert.Equal(t, "1080p", got.MaxStreamingQuality)
	assert.Equal(t, "light", got.Theme)
	assert.Equal(t, "vi", got.Language)
	require.NotNil(t, got.LastLiveChannelID)
	assert.Equal(t, int64(42), *got.LastLiveChannelID)
}

func TestUpdatePreferences_FullBodyReplacesEveryField(t *testing.T) {
	handler, prefsRepo := setupPreferencesHandler(t)
	ctx := context.Background()

	require.NoError(t, prefsRepo.Update(ctx, &model.UserPreferences{
		UserID: 7, SubtitleLanguage: "vi", AudioLanguage: "ja",
		MaxStreamingQuality: "1080p", Theme: "light", Language: "vi",
	}))

	body := `{"subtitle_language":"en","audio_language":"en","max_streaming_quality":"auto","theme":"dark","language":"en","last_live_channel_id":null}`
	w := httptest.NewRecorder()
	handler.UpdatePreferences(w, requestAsUser(t, body, 7))
	require.Equal(t, http.StatusOK, w.Code)

	got, err := prefsRepo.Get(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, "en", got.SubtitleLanguage)
	assert.Equal(t, "dark", got.Theme)
	assert.Nil(t, got.LastLiveChannelID, "an explicit null should clear the channel")
}

func TestUpdatePreferences_IgnoresUserIDFromBody(t *testing.T) {
	handler, prefsRepo := setupPreferencesHandler(t)

	// A caller must not be able to write another user's preferences by putting
	// their id in the payload.
	w := httptest.NewRecorder()
	handler.UpdatePreferences(w, requestAsUser(t, `{"user_id": 999, "theme": "light"}`, 7))
	require.Equal(t, http.StatusOK, w.Code)

	got, err := prefsRepo.Get(context.Background(), 7)
	require.NoError(t, err)
	assert.Equal(t, "light", got.Theme)

	// Responses are wrapped in the {"data": ...} envelope.
	var response struct {
		Data model.UserPreferences `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, int64(7), response.Data.UserID,
		"the authenticated user id must win over the one in the body")
}

func TestUpdatePreferences_RejectsUnauthenticated(t *testing.T) {
	handler, _ := setupPreferencesHandler(t)

	req := httptest.NewRequest(http.MethodPut, "/api/profile/preferences", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.UpdatePreferences(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestProfileHandlerErrors(t *testing.T) {
	env := newAccountsEnv(t)
	aliceID := env.createUser(t, "alice", false)
	h := env.profile

	t.Run("not signed in", func(t *testing.T) {
		for _, tt := range []struct {
			name    string
			handler http.HandlerFunc
		}{
			{"get preferences", h.GetPreferences},
			{"update preferences", h.UpdatePreferences},
			{"update profile", h.UpdateProfile},
			{"get profile", h.GetProfile},
			{"get progress", h.GetProgress},
			{"update progress", h.UpdateProgress},
			{"list favorites", h.ListFavorites},
			{"favorites alphabet", h.GetFavoritesAlphabet},
			{"toggle favorite", h.ToggleFavorite},
			{"recently watched", h.ListRecentlyWatched},
			{"continue watching", h.ContinueWatching},
			{"next up", h.NextUp},
			{"dismiss progress", h.DismissProgress},
		} {
			t.Run(tt.name, func(t *testing.T) {
				w := httptest.NewRecorder()
				tt.handler(w, accountsRequest("/", `{}`, 0, "mediaId", "1"))
				assertAccountError(t, w, http.StatusUnauthorized, "AUTH:10003", "")
			})
		}
	})

	const validation = apperror.CodeValidation
	tests := []struct {
		name    string
		handler http.HandlerFunc
		req     *http.Request
		status  int
		code    string
		field   string
	}{
		{"update preferences: body not JSON", h.UpdatePreferences, accountsRequest("/", "{", aliceID), 400, validation, "body"},
		{"update profile: body not JSON", h.UpdateProfile, accountsRequest("/", "{", aliceID), 400, validation, "body"},
		{"update profile: display name empty", h.UpdateProfile, accountsRequest("/", `{"display_name":""}`, aliceID), 400, "PROFILE:10001", ""},
		{"update profile: user gone", h.UpdateProfile, accountsRequest("/", `{"display_name":"Ghost"}`, 999), 404, "USER:10001", ""},
		{"get profile: user gone", h.GetProfile, accountsRequest("/", "", 999), 404, "USER:10001", ""},
		{"update progress: media id not a number", h.UpdateProgress, accountsRequest("/", `{}`, aliceID, "mediaId", "abc"), 400, validation, "mediaId"},
		{"update progress: body not JSON", h.UpdateProgress, accountsRequest("/", "{", aliceID, "mediaId", "1"), 400, validation, "body"},
		{"toggle favorite: media id not a number", h.ToggleFavorite, accountsRequest("/", "", aliceID, "mediaId", "abc"), 400, validation, "mediaId"},
		{"dismiss progress: media id not a number", h.DismissProgress, accountsRequest("/", "", aliceID, "mediaId", "abc"), 400, validation, "mediaId"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, tt.req)
			assertAccountError(t, w, tt.status, tt.code, tt.field)
		})
	}
}

// The favorites list comes in pages. The pagination block counts every
// favorite the user may see, whether the client asks with page/pageSize or,
// like older apps, with limit/offset.
func TestListFavoritesPagination(t *testing.T) {
	env := newAccountsEnv(t)
	exec := func(query string, args ...any) int64 {
		t.Helper()
		res, err := env.db.Exec(query, args...)
		require.NoError(t, err)
		id, err := res.LastInsertId()
		require.NoError(t, err)
		return id
	}
	movie := func(libraryID int64, title string) int64 {
		return exec(`INSERT INTO media (library_id, media_type, title, sort_title) VALUES (?, 'movie', ?, ?)`, libraryID, title, title)
	}

	movies := exec(`INSERT INTO libraries (name, path, type) VALUES ('Movies', '/movies', 'movies')`)
	aliceID := env.createUser(t, "alice", false) // sees the libraries that exist now
	hidden := exec(`INSERT INTO libraries (name, path, type) VALUES ('Hidden', '/hidden', 'movies')`)
	for _, title := range []string{"Dune", "Alien", "Casablanca", "Amelie", "Brazil"} {
		exec(`INSERT INTO user_data (user_id, media_id, is_favorite) VALUES (?, ?, 1)`, aliceID, movie(movies, title))
	}
	exec(`INSERT INTO user_data (user_id, media_id, is_favorite) VALUES (?, ?, 1)`, aliceID, movie(hidden, "Arrival"))
	exec(`INSERT INTO user_data (user_id, media_id, position) VALUES (?, ?, 30)`, aliceID, movie(movies, "Eraserhead"))

	all := []string{"Alien", "Amelie", "Brazil", "Casablanca", "Dune"}
	tests := []struct {
		name, query string
		titles      []string
		pagination  string
	}{
		{"default page", "", all, `{"page":1,"pageSize":50,"totalPages":1,"total":5}`},
		{"first page by limit", "?limit=2", all[:2], `{"page":1,"pageSize":2,"totalPages":3,"total":5}`},
		{"last page by offset", "?limit=2&offset=4", all[4:], `{"page":3,"pageSize":2,"totalPages":3,"total":5}`},
		{"later page", "?page=2&pageSize=2", all[2:4], `{"page":2,"pageSize":2,"totalPages":3,"total":5}`},
		{"page size capped at 100", "?pageSize=500", all, `{"page":1,"pageSize":100,"totalPages":1,"total":5}`},
		{"start letter", "?start_char=A&limit=1", all[:1], `{"page":1,"pageSize":1,"totalPages":2,"total":2}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			env.profile.ListFavorites(w, accountsRequest("/api/profile/favorites"+tt.query, "", aliceID))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			var resp struct {
				Data []struct {
					MediaTitle string `json:"media_title"`
				} `json:"data"`
				Pagination json.RawMessage `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			titles := []string{}
			for _, item := range resp.Data {
				titles = append(titles, item.MediaTitle)
			}
			assert.Equal(t, tt.titles, titles)
			assert.JSONEq(t, tt.pagination, string(resp.Pagination))
		})
	}
}
