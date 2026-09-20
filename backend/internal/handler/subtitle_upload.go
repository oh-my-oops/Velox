package handler

import (
	"errors"
	"io"
	"net/http"

	"github.com/thawng/velox/internal/auth"
	"github.com/thawng/velox/internal/service"
)

// Upload stores a user-supplied subtitle file for a media item.
// POST /api/media/{id}/subtitles/upload  (multipart/form-data)
//
// Unlike the other mutating subtitle routes this is not admin-gated: any signed-in
// user may upload, and what they upload is private to them.
func (h *SubtitleHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	mediaID, err := parseID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid media id")
		return
	}

	// Bound the request before parsing so an oversized body is rejected without
	// being buffered to disk first.
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxSubtitleUploadBytes)
	if err := r.ParseMultipartForm(service.MaxSubtitleUploadBytes); err != nil {
		respondError(w, http.StatusRequestEntityTooLarge, "file too large (max 2MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		respondError(w, http.StatusBadRequest, "failed to read file")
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

	sub, err := h.svc.UploadSubtitle(r.Context(), mediaID, userID, req)
	if err != nil {
		status, msg := subtitleUploadErrorResponse(err)
		respondError(w, status, msg)
		return
	}

	respondJSON(w, http.StatusCreated, sub)
}

// subtitleUploadErrorResponse maps upload failures to a status and a message the
// UI can show directly. Anything unrecognised is treated as a server error.
func subtitleUploadErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrSubtitleTooLarge):
		return http.StatusRequestEntityTooLarge, "file too large (max 2MB)"

	case errors.Is(err, service.ErrSubtitleBadExtension):
		return http.StatusBadRequest, "only .srt and .vtt files are supported"

	case errors.Is(err, service.ErrSubtitleNotText):
		return http.StatusBadRequest, "this file does not look like a subtitle"

	case errors.Is(err, service.ErrSubtitleBadEncoding):
		return http.StatusBadRequest, "could not read the text encoding — please re-save the file as UTF-8"

	case errors.Is(err, service.ErrSubtitleQuotaExceeded):
		return http.StatusTooManyRequests, "upload limit reached for this title (max 5 per user)"

	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound, "media not found"

	default:
		return http.StatusInternalServerError, err.Error()
	}
}
