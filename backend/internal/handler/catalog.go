package handler

import (
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

type CatalogHandler struct {
	catalogSvc *service.CatalogService
	mediaSvc   *service.MediaService
}

func NewCatalogHandler(catalogSvc *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{catalogSvc: catalogSvc}
}

func (h *CatalogHandler) SetMediaService(m *service.MediaService) {
	h.mediaSvc = m
}

func (h *CatalogHandler) ListGenres(w http.ResponseWriter, r *http.Request) {
	typeFilter := r.URL.Query().Get("type")
	genres, err := h.catalogSvc.ListGenres(r.Context(), typeFilter)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list genres: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, genres)
}

func (h *CatalogHandler) ListMediaGenres(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	genres, err := h.catalogSvc.ListMediaGenres(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list media genres: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, genres)
}

func (h *CatalogHandler) ListMediaCredits(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	credits, err := h.catalogSvc.ListMediaCredits(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list media credits: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, credits)
}

func (h *CatalogHandler) ListSeriesGenres(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	genres, err := h.catalogSvc.ListSeriesGenres(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list series genres: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, genres)
}

func (h *CatalogHandler) ListSeriesCredits(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	credits, err := h.catalogSvc.ListSeriesCredits(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list series credits: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, credits)
}

func (h *CatalogHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		respondErr(w, r, apperror.Validation("q", "query required (use ?q=search_term)"))
		return
	}

	limit := parseIntQuery(r, "limit", 20)

	userID, _, _ := auth.UserFromContext(r.Context())
	result, err := h.catalogSvc.Search(r.Context(), query, limit, userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("search catalog: %w", err))
		return
	}

	if h.mediaSvc != nil {
		if len(result.Movies) > 0 {
			_ = h.mediaSvc.AttachImageResourcesForList(r.Context(), result.Movies)
		}
		if len(result.Series) > 0 {
			_ = h.mediaSvc.AttachImageResourcesForSeriesList(r.Context(), result.Series)
		}
	}

	respondJSON(w, http.StatusOK, result)
}
