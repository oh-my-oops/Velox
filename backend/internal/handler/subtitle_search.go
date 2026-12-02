package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

// SubtitleSearchHandler handles external subtitle search endpoints.
type SubtitleSearchHandler struct {
	svc *service.SubtitleSearchService
}

// NewSubtitleSearchHandler creates a new subtitle search handler.
func NewSubtitleSearchHandler(svc *service.SubtitleSearchService) *SubtitleSearchHandler {
	return &SubtitleSearchHandler{svc: svc}
}

// Search queries external providers for subtitles.
// GET /api/media/{id}/subtitles/search?lang=en
func (h *SubtitleSearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	mediaID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid media id"))
		return
	}

	lang := r.URL.Query().Get("lang")
	// Optional free-text override; empty means "derive the query from metadata".
	query := r.URL.Query().Get("q")

	// A provider that fails is skipped, so an error here is loading the media.
	results, err := h.svc.Search(r.Context(), mediaID, lang, query)
	if err != nil {
		respondErr(w, r, fmt.Errorf("search subtitles: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, results)
}

// downloadRequest is the body for POST /api/media/{id}/subtitles/download
type downloadRequest struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	Language   string `json:"language"`
}

// Download fetches a subtitle from an external provider and saves it locally.
// POST /api/media/{id}/subtitles/download
func (h *SubtitleSearchHandler) Download(w http.ResponseWriter, r *http.Request) {
	mediaID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid media id"))
		return
	}

	var req downloadRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid JSON body"))
		return
	}

	if req.Provider == "" || req.ExternalID == "" {
		field := "provider"
		if req.Provider != "" {
			field = "external_id"
		}
		respondErr(w, r, apperror.Validation(field, "provider and external_id are required"))
		return
	}

	sub, err := h.svc.Download(r.Context(), mediaID, req.Provider, req.ExternalID, req.Language)
	if err != nil {
		respondErr(w, r, fmt.Errorf("download subtitle for media %d from %s: %w", mediaID, req.Provider, err))
		return
	}

	respondJSON(w, http.StatusOK, sub)
}

// AutoDownloadRequest is the body for POST /api/media/{id}/subtitles/auto-download
type autoDownloadRequest struct {
	Language string `json:"language"`
}

// AutoDownload automatically searches for the best subtitle match and downloads it.
// POST /api/media/{id}/subtitles/auto-download
func (h *SubtitleSearchHandler) AutoDownload(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	mediaID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid media id"))
		return
	}

	subs, err := h.svc.AutoDownloadForUser(r.Context(), mediaID, userID)
	if err != nil {
		respondErr(w, r, autoDownloadError(err))
		return
	}

	respondJSON(w, http.StatusOK, subs)
}

// autoDownloadError tells the user no subtitle matched, also when the best
// match failed to download: either way they get none.
func autoDownloadError(err error) error {
	if errors.Is(err, subtitleerr.NoMatch()) || errors.Is(err, subtitleerr.DownloadFailed()) {
		return subtitleerr.NoMatch()
	}
	return fmt.Errorf("auto-download subtitles: %w", err)
}
