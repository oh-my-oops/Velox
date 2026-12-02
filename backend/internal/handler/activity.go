package handler

import (
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/service"
)

// ActivityHandler handles activity log and stats endpoints.
type ActivityHandler struct {
	svc      *service.ActivityService
	mediaSvc *service.MediaService
}

func NewActivityHandler(svc *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{svc: svc}
}

func (h *ActivityHandler) SetMediaService(m *service.MediaService) {
	h.mediaSvc = m
}

// List returns activity log entries with optional filters.
// GET /api/admin/activity?limit=50&user_id=&action=&from=&to=&offset=
func (h *ActivityHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageRequest(r, 50, 0) // 0 or less: the whole list
	filter := model.ActivityFilter{
		Action: r.URL.Query().Get("action"),
		From:   r.URL.Query().Get("from"),
		To:     r.URL.Query().Get("to"),
		Limit:  limit,
		Offset: offset,
	}

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		id, err := parseInt64Query(uid)
		if err == nil {
			filter.UserID = &id
		}
	}

	logs, total, err := h.svc.ListActivity(r.Context(), filter)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list activity: %w", err))
		return
	}
	respondPage(w, logs, limit, offset, total)
}

// GetPlaybackStats returns aggregated playback statistics.
// GET /api/admin/stats/playback
func (h *ActivityHandler) GetPlaybackStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.GetPlaybackStats(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("get playback stats: %w", err))
		return
	}
	if h.mediaSvc != nil && len(stats.MostWatched) > 0 {
		_ = h.mediaSvc.AttachImageResourcesForMostWatched(r.Context(), stats.MostWatched)
	}

	respondJSON(w, http.StatusOK, stats)
}
