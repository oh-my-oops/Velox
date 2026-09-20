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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thawng/velox/internal/auth"
	"github.com/thawng/velox/internal/model"
	"github.com/thawng/velox/internal/repository"
	"github.com/thawng/velox/internal/service"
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
