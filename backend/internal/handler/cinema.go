package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/cinemaerr"
	"github.com/oh-my-oops/velox/internal/service"
)

type CinemaHandler struct {
	cinemaSvc *service.CinemaService
}

func NewCinemaHandler(cinemaSvc *service.CinemaService) *CinemaHandler {
	return &CinemaHandler{cinemaSvc: cinemaSvc}
}

func (h *CinemaHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.cinemaSvc.GetSettings(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load cinema settings: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, settings)
}

func (h *CinemaHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled     *bool   `json:"enabled"`
		MaxTrailers *string `json:"max_trailers"`
	}

	if err := parseJSON(r, &body); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid body"))
		return
	}

	if err := h.cinemaSvc.UpdateSettings(r.Context(), service.CinemaSettingsUpdate{
		Enabled:     body.Enabled,
		MaxTrailers: body.MaxTrailers,
	}); err != nil {
		respondErr(w, r, fmt.Errorf("save cinema settings: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *CinemaHandler) MediaCinema(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	items, err := h.cinemaSvc.MediaItems(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list cinema items for media %d: %w", id, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CinemaHandler) SeriesCinema(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	items, err := h.cinemaSvc.SeriesItems(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list cinema items for series %d: %w", id, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CinemaHandler) ServeIntro(w http.ResponseWriter, r *http.Request) {
	introPath, err := h.cinemaSvc.GetIntroPath(r.Context())
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, cinemaerr.IntroNotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("load cinema intro: %w", err))
		return
	}

	http.ServeFile(w, r, introPath)
}

func (h *CinemaHandler) UploadIntro(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			respondErr(w, r, cinemaerr.IntroTooLarge())
			return
		}
		respondErr(w, r, apperror.Validation("body", "invalid multipart form"))
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		respondErr(w, r, apperror.Validation("file", "missing file"))
		return
	}
	defer file.Close()

	introPath, err := h.cinemaSvc.SaveIntro(r.Context(), file)
	if err != nil {
		if errors.Is(err, io.EOF) {
			respondErr(w, r, apperror.Validation("file", "empty file"))
			return
		}
		respondErr(w, r, fmt.Errorf("save cinema intro: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"path": introPath})
}
