package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/service"
)

// SettingsServiceInterface defines the methods needed by the settings handler.
type SettingsServiceInterface interface {
	GetOpenSubtitles(ctx context.Context) (*service.OpenSubtitlesSettings, error)
	UpdateOpenSubtitles(ctx context.Context, apiKey, username, password string) (*service.OpenSubtitlesSettings, error)
	GetTMDb(ctx context.Context) (*service.APIKeySettings, error)
	UpdateTMDb(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetAniList(ctx context.Context) (*service.APIKeySettings, error)
	UpdateAniList(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetOMDb(ctx context.Context) (*service.APIKeySettings, error)
	UpdateOMDb(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetTVDB(ctx context.Context) (*service.APIKeySettings, error)
	UpdateTVDB(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetPlayback(ctx context.Context) (*service.PlaybackSettings, error)
	UpdatePlayback(ctx context.Context, mode string) (*service.PlaybackSettings, error)
	GetFanart(ctx context.Context) (*service.APIKeySettings, error)
	UpdateFanart(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetAutoSubtitles(ctx context.Context) (*service.AutoSubtitleSettings, error)
	UpdateAutoSubtitles(ctx context.Context, languages string) (*service.AutoSubtitleSettings, error)
	GetSubdl(ctx context.Context) (*service.APIKeySettings, error)
	UpdateSubdl(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetDeepL(ctx context.Context) (*service.APIKeySettings, error)
	UpdateDeepL(ctx context.Context, apiKey string) (*service.APIKeySettings, error)
	GetAITranslation(ctx context.Context) (*service.AITranslationSettings, error)
	UpdateAITranslation(ctx context.Context, provider, apiKey, baseURL, model string) (*service.AITranslationSettings, error)
	GetAutoTranslate(ctx context.Context) (*service.AutoTranslateSettings, error)
	UpdateAutoTranslate(ctx context.Context, enabled bool, languages string) (*service.AutoTranslateSettings, error)
}

// SettingsHandler handles admin settings endpoints.
type SettingsHandler struct {
	settingsSvc SettingsServiceInterface
}

// NewSettingsHandler creates a new settings handler.
func NewSettingsHandler(settingsSvc SettingsServiceInterface) *SettingsHandler {
	return &SettingsHandler{settingsSvc: settingsSvc}
}

// openSubsResponse is the JSON shape for GET /api/admin/settings/opensubtitles.
type openSubsResponse struct {
	APIKey      string `json:"api_key"`
	Username    string `json:"username"`
	PasswordSet bool   `json:"password_set"`
}

// openSubsRequest is the JSON shape for PUT /api/admin/settings/opensubtitles.
type openSubsRequest struct {
	APIKey   string `json:"api_key"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// GetOpenSubtitles returns the current OpenSubtitles configuration.
// GET /api/admin/settings/opensubtitles
func (h *SettingsHandler) GetOpenSubtitles(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetOpenSubtitles(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load OpenSubtitles settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateOpenSubtitles saves OpenSubtitles credentials.
// PUT /api/admin/settings/opensubtitles
func (h *SettingsHandler) UpdateOpenSubtitles(w http.ResponseWriter, r *http.Request) {
	var req openSubsRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateOpenSubtitles(r.Context(), req.APIKey, req.Username, req.Password)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save OpenSubtitles settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// tmdbResponse is the JSON shape for GET /api/admin/settings/tmdb.
type tmdbResponse struct {
	APIKey     string `json:"api_key"`
	HasBuiltin bool   `json:"has_builtin"` // true if VELOX_TMDB_API_KEY env var is set
}

// tmdbRequest is the JSON shape for PUT /api/admin/settings/tmdb.
type tmdbRequest struct {
	APIKey string `json:"api_key"`
}

// GetAniList returns the current AniList configuration.
// GET /api/admin/settings/anilist
func (h *SettingsHandler) GetAniList(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetAniList(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load AniList settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateAniList saves the AniList bearer token.
// PUT /api/admin/settings/anilist
func (h *SettingsHandler) UpdateAniList(w http.ResponseWriter, r *http.Request) {
	var req tmdbRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateAniList(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save AniList api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// GetTMDb returns the current TMDb configuration.
// GET /api/admin/settings/tmdb
func (h *SettingsHandler) GetTMDb(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetTMDb(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load TMDb settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateTMDb saves the TMDb API key.
// PUT /api/admin/settings/tmdb
func (h *SettingsHandler) UpdateTMDb(w http.ResponseWriter, r *http.Request) {
	var req tmdbRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateTMDb(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save TMDb api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// omdbResponse is the JSON shape for GET /api/admin/settings/omdb.
type omdbResponse struct {
	APIKey     string `json:"api_key"`
	HasBuiltin bool   `json:"has_builtin"` // true if VELOX_OMDB_API_KEY env var is set
}

// omdbRequest is the JSON shape for PUT /api/admin/settings/omdb.
type omdbRequest struct {
	APIKey string `json:"api_key"`
}

// GetOMDb returns the current OMDb configuration.
// GET /api/admin/settings/omdb
func (h *SettingsHandler) GetOMDb(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetOMDb(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load OMDb settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateOMDb saves the OMDb API key.
// PUT /api/admin/settings/omdb
func (h *SettingsHandler) UpdateOMDb(w http.ResponseWriter, r *http.Request) {
	var req omdbRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateOMDb(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save OMDb api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// tvdbResponse is the JSON shape for GET /api/admin/settings/tvdb.
type tvdbResponse struct {
	APIKey     string `json:"api_key"`
	HasBuiltin bool   `json:"has_builtin"` // true if VELOX_TVDB_API_KEY env var is set
}

// tvdbRequest is the JSON shape for PUT /api/admin/settings/tvdb.
type tvdbRequest struct {
	APIKey string `json:"api_key"`
}

// GetTVDB returns the current TheTVDB configuration.
// GET /api/admin/settings/tvdb
func (h *SettingsHandler) GetTVDB(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetTVDB(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load TheTVDB settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateTVDB saves the TheTVDB API key.
// PUT /api/admin/settings/tvdb
func (h *SettingsHandler) UpdateTVDB(w http.ResponseWriter, r *http.Request) {
	var req tvdbRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateTVDB(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save TheTVDB api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// playbackResponse is the JSON shape for GET /api/admin/settings/playback.
type playbackResponse struct {
	PlaybackMode string `json:"playback_mode"` // "auto" or "direct_play"
}

// playbackRequest is the JSON shape for PUT /api/admin/settings/playback.
type playbackRequest struct {
	PlaybackMode string `json:"playback_mode"`
}

// GetPlayback returns the current playback policy.
// GET /api/admin/settings/playback
func (h *SettingsHandler) GetPlayback(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetPlayback(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load playback settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdatePlayback saves the playback policy.
// PUT /api/admin/settings/playback
func (h *SettingsHandler) UpdatePlayback(w http.ResponseWriter, r *http.Request) {
	var req playbackRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdatePlayback(r.Context(), req.PlaybackMode)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save playback settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// fanartResponse is the JSON shape for GET /api/admin/settings/fanart.
type fanartResponse struct {
	APIKey     string `json:"api_key"`
	HasBuiltin bool   `json:"has_builtin"` // true if VELOX_FANART_API_KEY env var is set
}

// fanartRequest is the JSON shape for PUT /api/admin/settings/fanart.
type fanartRequest struct {
	APIKey string `json:"api_key"`
}

// GetFanart returns the current fanart.tv configuration.
// GET /api/admin/settings/fanart
func (h *SettingsHandler) GetFanart(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetFanart(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load fanart.tv settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateFanart saves the fanart.tv API key.
// PUT /api/admin/settings/fanart
func (h *SettingsHandler) UpdateFanart(w http.ResponseWriter, r *http.Request) {
	var req fanartRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateFanart(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save fanart.tv api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// autoSubResponse is the JSON shape for GET /api/admin/settings/auto-subtitles.
type autoSubResponse struct {
	Languages string `json:"languages"` // comma-separated: "en,vi"
}

// autoSubRequest is the JSON shape for PUT /api/admin/settings/auto-subtitles.
type autoSubRequest struct {
	Languages string `json:"languages"`
}

// GetAutoSubtitles returns the auto-download subtitle configuration.
// GET /api/admin/settings/auto-subtitles
func (h *SettingsHandler) GetAutoSubtitles(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetAutoSubtitles(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load auto-subtitle settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateAutoSubtitles saves the auto-download subtitle configuration.
// PUT /api/admin/settings/auto-subtitles
func (h *SettingsHandler) UpdateAutoSubtitles(w http.ResponseWriter, r *http.Request) {
	var req autoSubRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateAutoSubtitles(r.Context(), req.Languages)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save auto-subtitle settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// subdlResponse is the JSON shape for GET /api/admin/settings/subdl.
type subdlResponse struct {
	APIKey     string `json:"api_key"`
	HasBuiltin bool   `json:"has_builtin"` // true if VELOX_SUBDL_API_KEY env var is set
}

// subdlRequest is the JSON shape for PUT /api/admin/settings/subdl.
type subdlRequest struct {
	APIKey string `json:"api_key"`
}

// GetSubdl returns the current Subdl configuration.
// GET /api/admin/settings/subdl
func (h *SettingsHandler) GetSubdl(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetSubdl(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load Subdl settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateSubdl saves the Subdl API key.
// PUT /api/admin/settings/subdl
func (h *SettingsHandler) UpdateSubdl(w http.ResponseWriter, r *http.Request) {
	var req subdlRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateSubdl(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save Subdl api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// deeplResponse is the JSON shape for GET /api/admin/settings/deepl.
type deeplResponse struct {
	APIKey string `json:"api_key"`
}

type aiTranslationRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
	Model    string `json:"model"`
}

// GetDeepL returns the current DeepL configuration.
// GET /api/admin/settings/deepl
func (h *SettingsHandler) GetDeepL(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetDeepL(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load DeepL settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateDeepL saves the DeepL API key.
// PUT /api/admin/settings/deepl
func (h *SettingsHandler) UpdateDeepL(w http.ResponseWriter, r *http.Request) {
	var req deeplResponse
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}
	settings, err := h.settingsSvc.UpdateDeepL(r.Context(), req.APIKey)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save DeepL api_key: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// GetAITranslation returns the current AI subtitle translation configuration.
// GET /api/admin/settings/ai-translation
func (h *SettingsHandler) GetAITranslation(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetAITranslation(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load AI translation settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateAITranslation saves AI subtitle translation settings.
// PUT /api/admin/settings/ai-translation
func (h *SettingsHandler) UpdateAITranslation(w http.ResponseWriter, r *http.Request) {
	var req aiTranslationRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateAITranslation(
		r.Context(),
		req.Provider,
		req.APIKey,
		req.BaseURL,
		req.Model,
	)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save AI translation settings: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, settings)
}

// autoTranslateResponse is the JSON shape for GET /api/admin/settings/auto-translate.
type autoTranslateResponse struct {
	Enabled   bool   `json:"enabled"`
	Languages string `json:"languages"` // comma-separated: "en,vi"
}

// autoTranslateRequest is the JSON shape for PUT /api/admin/settings/auto-translate.
type autoTranslateRequest struct {
	Enabled   bool   `json:"enabled"`
	Languages string `json:"languages"`
}

// GetAutoTranslate returns the auto-translate subtitle configuration.
// GET /api/admin/settings/auto-translate
func (h *SettingsHandler) GetAutoTranslate(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsSvc.GetAutoTranslate(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load auto-translate settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

// UpdateAutoTranslate saves the auto-translate subtitle configuration.
// PUT /api/admin/settings/auto-translate
func (h *SettingsHandler) UpdateAutoTranslate(w http.ResponseWriter, r *http.Request) {
	var req autoTranslateRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	settings, err := h.settingsSvc.UpdateAutoTranslate(r.Context(), req.Enabled, req.Languages)
	if err != nil {
		respondErr(w, r, fmt.Errorf("save auto-translate settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}
