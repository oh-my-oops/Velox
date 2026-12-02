package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

type ProfileHandler struct {
	profileSvc *service.ProfileService
	mediaSvc   *service.MediaService
}

func NewProfileHandler(profileSvc *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{profileSvc: profileSvc}
}

func (h *ProfileHandler) SetMediaService(s *service.MediaService) {
	h.mediaSvc = s
}

// GetPreferences returns user preferences
func (h *ProfileHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	prefs, err := h.profileSvc.GetPreferences(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get preferences of user %d: %w", userID, err))
		return
	}

	respondJSON(w, http.StatusOK, prefs)
}

// UpdatePreferences updates user preferences
func (h *ProfileHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	// Load the stored preferences first and decode the request on top of them.
	// The repository upserts every column, so a body carrying only one field
	// would otherwise blank out the rest — decoding into a populated struct
	// leaves absent fields at their current values.
	prefs, err := h.profileSvc.GetPreferences(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get preferences of user %d: %w", userID, err))
		return
	}

	if err := json.NewDecoder(r.Body).Decode(prefs); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	prefs.UserID = userID

	if err := h.profileSvc.UpdatePreferences(r.Context(), prefs); err != nil {
		respondErr(w, r, fmt.Errorf("update preferences of user %d: %w", userID, err))
		return
	}

	respondJSON(w, http.StatusOK, prefs)
}

// UpdateProfile updates user profile (display_name)
func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	user, err := h.profileSvc.UpdateProfile(r.Context(), userID, req.DisplayName)
	if err != nil {
		respondErr(w, r, fmt.Errorf("update profile of user %d: %w", userID, userError(err)))
		return
	}
	respondJSON(w, http.StatusOK, user)
}

// GetProfile returns the current user's profile
func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	user, err := h.profileSvc.GetProfile(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get profile of user %d: %w", userID, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// GetProgress returns user's watch progress for a media item
func (h *ProfileHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	mediaID, err := parseID(r, "mediaId")
	if err != nil || mediaID <= 0 {
		respondJSON(w, http.StatusOK, nil) // No progress for invalid ID
		return
	}

	progress, err := h.profileSvc.GetProgress(r.Context(), userID, mediaID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondJSON(w, http.StatusOK, nil) // No progress yet
			return
		}
		respondErr(w, r, fmt.Errorf("get progress of media %d: %w", mediaID, err))
		return
	}

	respondJSON(w, http.StatusOK, progress)
}

// UpdateProgress updates watch progress
func (h *ProfileHandler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	mediaID, err := parseID(r, "mediaId")
	if err != nil {
		respondErr(w, r, apperror.Validation("mediaId", "invalid media id"))
		return
	}

	var req struct {
		Position  float64 `json:"position"`
		Completed bool    `json:"completed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if err := h.profileSvc.UpdateProgress(r.Context(), userID, mediaID, req.Position, req.Completed); err != nil {
		respondErr(w, r, fmt.Errorf("update progress of media %d: %w", mediaID, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "progress updated"})
}

// ListFavorites returns one page of the user's favorite items
func (h *ProfileHandler) ListFavorites(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	limit, offset := pageRequest(r, 50, 100)
	limit, offset = service.ClampFavoritesPage(limit, offset)
	startChar := r.URL.Query().Get("start_char")

	favorites, total, err := h.profileSvc.ListFavorites(r.Context(), userID, limit, offset, startChar)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list favorites of user %d: %w", userID, err))
		return
	}

	if h.mediaSvc != nil {
		_ = h.mediaSvc.AttachImageResourcesForUserData(r.Context(), favorites)
	}

	respondPage(w, favorites, limit, offset, total)
}

// GetFavoritesAlphabet returns alphabet counts for favorites
func (h *ProfileHandler) GetFavoritesAlphabet(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	counts, err := h.profileSvc.GetFavoritesAlphabet(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get favorites alphabet of user %d: %w", userID, err))
		return
	}

	respondJSON(w, http.StatusOK, counts)
}

// ToggleFavorite toggles favorite status
func (h *ProfileHandler) ToggleFavorite(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	mediaID, err := parseID(r, "mediaId")
	if err != nil {
		respondErr(w, r, apperror.Validation("mediaId", "invalid media id"))
		return
	}

	isFavorite, err := h.profileSvc.ToggleFavorite(r.Context(), userID, mediaID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("toggle favorite of media %d: %w", mediaID, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]bool{"is_favorite": isFavorite})
}

// ListRecentlyWatched returns recently watched items
func (h *ProfileHandler) ListRecentlyWatched(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	limit := parseIntQuery(r, "limit", 20)

	items, err := h.profileSvc.ListRecentlyWatched(r.Context(), userID, limit)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list recently watched of user %d: %w", userID, err))
		return
	}

	if h.mediaSvc != nil {
		_ = h.mediaSvc.AttachImageResourcesForUserData(r.Context(), items)
	}

	respondJSON(w, http.StatusOK, items)
}

// ContinueWatching returns in-progress items
func (h *ProfileHandler) ContinueWatching(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	limit := parseIntQuery(r, "limit", 20)

	items, err := h.profileSvc.ContinueWatching(r.Context(), userID, limit)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list continue watching of user %d: %w", userID, err))
		return
	}

	if h.mediaSvc != nil {
		_ = h.mediaSvc.AttachImageResourcesForContinueWatching(r.Context(), items)
	}

	respondJSON(w, http.StatusOK, items)
}

// NextUp returns the next unwatched episode for each series
func (h *ProfileHandler) NextUp(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	limit := parseIntQuery(r, "limit", 20)

	items, err := h.profileSvc.NextUp(r.Context(), userID, limit)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list next up of user %d: %w", userID, err))
		return
	}

	if h.mediaSvc != nil {
		_ = h.mediaSvc.AttachImageResourcesForNextUp(r.Context(), items)
	}

	respondJSON(w, http.StatusOK, items)
}

// DismissProgress resets progress for a media item (preserves favorite/rating)
func (h *ProfileHandler) DismissProgress(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	mediaID, err := parseID(r, "mediaId")
	if err != nil {
		respondErr(w, r, apperror.Validation("mediaId", "invalid media id"))
		return
	}

	if err := h.profileSvc.DismissProgress(r.Context(), userID, mediaID); err != nil {
		respondErr(w, r, fmt.Errorf("dismiss progress of media %d: %w", mediaID, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "progress dismissed"})
}
