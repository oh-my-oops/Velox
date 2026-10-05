package handler

import (
	"errors"
	"net/http"

	"github.com/thawng/velox/internal/auth"
	"github.com/thawng/velox/internal/model"
	"github.com/thawng/velox/internal/service"
)

type MediaHandler struct {
	svc *service.MediaService
}

func NewMediaHandler(svc *service.MediaService) *MediaHandler {
	return &MediaHandler{svc: svc}
}

func (h *MediaHandler) List(w http.ResponseWriter, r *http.Request) {
	// Always use ListFiltered — returns MediaListItem[] (superset of Media[])
	userID, _, _ := auth.UserFromContext(r.Context())
	filter := model.MediaListFilter{
		UserID:       userID,
		AccessUserID: userID,
		LibraryID:    int64(parseIntQuery(r, "library_id", 0)),
		MediaType:    r.URL.Query().Get("type"),
		Search:       r.URL.Query().Get("search"),
		Genre:        r.URL.Query().Get("genre"),
		Year:         r.URL.Query().Get("year"),
		Sort:         r.URL.Query().Get("sort"),
		Limit:        parseIntQuery(r, "limit", 50),
		Offset:       parseIntQuery(r, "offset", 0),
		StartChar:    r.URL.Query().Get("start_char"),
	}

	items, err := h.svc.ListFiltered(r.Context(), filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.svc.AttachImageResourcesForList(r.Context(), items)
	respondJSON(w, http.StatusOK, items)
}

func (h *MediaHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	m, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondError(w, http.StatusNotFound, "media not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.svc.AttachImageResources(r.Context(), m)
	respondJSON(w, http.StatusOK, m)
}

func (h *MediaHandler) GetWithFiles(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	m, err := h.svc.GetWithFiles(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondError(w, http.StatusNotFound, "media not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.svc.AttachImageResources(r.Context(), &m.Media)
	respondJSON(w, http.StatusOK, m)
}

// GetVersions returns all physical files for a media item.
// Used by the player to let the user switch between versions (e.g. 1080p vs 4K remux).
func (h *MediaHandler) GetVersions(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	files, err := h.svc.ListVersions(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondError(w, http.StatusNotFound, "media not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, files)
}

func (h *MediaHandler) GetAlphabet(w http.ResponseWriter, r *http.Request) {
	userID, _, _ := auth.UserFromContext(r.Context())
	filter := model.MediaListFilter{
		AccessUserID: userID,
		LibraryID:    int64(parseIntQuery(r, "library_id", 0)),
		MediaType:    r.URL.Query().Get("type"),
		Genre:        r.URL.Query().Get("genre"),
		Year:         r.URL.Query().Get("year"),
	}

	alphabet, err := h.svc.GetAlphabet(r.Context(), filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, alphabet)
}
