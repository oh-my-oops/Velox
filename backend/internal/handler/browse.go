package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/libraryerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

type BrowseHandler struct {
	browseSvc *service.BrowseService
	mediaSvc  *service.MediaService
}

func NewBrowseHandler(browseSvc *service.BrowseService) *BrowseHandler {
	return &BrowseHandler{browseSvc: browseSvc}
}

func (h *BrowseHandler) SetMediaService(m *service.MediaService) {
	h.mediaSvc = m
}

func (h *BrowseHandler) Browse(w http.ResponseWriter, r *http.Request) {
	libraryIDStr := r.URL.Query().Get("library_id")
	relativePath := r.URL.Query().Get("path")

	if strings.Contains(relativePath, "..") {
		respondErr(w, r, apperror.Validation("path", "invalid path"))
		return
	}

	libraryID := int64(0)
	if libraryIDStr != "" && libraryIDStr != "0" {
		parsedID, err := strconv.ParseInt(libraryIDStr, 10, 64)
		if err != nil || parsedID == 0 {
			respondErr(w, r, apperror.Validation("library_id", "invalid library_id"))
			return
		}
		libraryID = parsedID
	}

	userID, isAdmin, _ := auth.UserFromContext(r.Context())
	result, err := h.browseSvc.Browse(r.Context(), userID, isAdmin, libraryID, relativePath)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, libraryerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("browse library: %w", err))
		return
	}

	if h.mediaSvc != nil && len(result.Media) > 0 {
		_ = h.mediaSvc.AttachImageResourcesForList(r.Context(), result.Media)
	}

	respondJSON(w, http.StatusOK, result)
}
