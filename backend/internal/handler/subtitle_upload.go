package handler

import (
	"fmt"
	"io"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

// Upload stores a user-supplied subtitle file for a media item.
// POST /api/media/{id}/subtitles/upload  (multipart/form-data)
//
// Unlike the other mutating subtitle routes this is not admin-gated: any signed-in
// user may upload, and what they upload is private to them.
func (h *SubtitleHandler) Upload(w http.ResponseWriter, r *http.Request) {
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

	// Bound the request before parsing so an oversized body is rejected without
	// being buffered to disk first.
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxSubtitleUploadBytes)
	if err := r.ParseMultipartForm(service.MaxSubtitleUploadBytes); err != nil {
		respondErr(w, r, subtitleerr.TooLarge())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondErr(w, r, apperror.Validation("file", "missing file field"))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		respondErr(w, r, apperror.Validation("file", "failed to read file"))
		return
	}

	req := service.SubtitleUploadRequest{
		Filename: header.Filename,
		Data:     data,
		Language: r.FormValue("language"),
		Title:    r.FormValue("title"),
		// Absent means private: sharing has to be asked for, never defaulted into.
		IsShared: r.FormValue("is_shared") == "true",
	}

	// A file the user can fix comes back as a subtitleerr code, which the UI
	// shows as it is.
	sub, err := h.svc.UploadSubtitle(r.Context(), mediaID, userID, req)
	if err != nil {
		respondErr(w, r, fmt.Errorf("upload subtitle: %w", err))
		return
	}

	respondJSON(w, http.StatusCreated, sub)
}
