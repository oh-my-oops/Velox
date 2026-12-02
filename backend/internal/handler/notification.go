package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/notificationerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// NotificationHandler handles notification API endpoints
type NotificationHandler struct {
	svc *service.NotificationService
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// List handles GET /api/notifications
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	unreadOnly := r.URL.Query().Get("unread_only") == "true"
	limit, offset := pageRequest(r, 20, 100)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	notifications, total, err := h.svc.GetByUser(r.Context(), userID, unreadOnly, limit, offset)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list notifications: %w", err))
		return
	}

	unreadCount, _ := h.svc.CountUnread(r.Context(), userID)

	// The page is data.notifications; data keeps its shape for older apps.
	respondPage(w, map[string]any{
		"notifications": notifications,
		"unread_count":  unreadCount,
	}, limit, offset, total)
}

// MarkAsRead handles PATCH /api/notifications/read
func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request"))
		return
	}

	if len(req.IDs) == 0 {
		respondErr(w, r, apperror.Validation("ids", "no notification ids provided"))
		return
	}

	if err := h.svc.MarkAsRead(r.Context(), userID, req.IDs); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondErr(w, r, notificationerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("mark notifications read: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"success": true})
}

// MarkAllAsRead handles PATCH /api/notifications/read-all
func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	if err := h.svc.MarkAllAsRead(r.Context(), userID); err != nil {
		respondErr(w, r, fmt.Errorf("mark all notifications read: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"success": true})
}

// Delete handles POST /api/notifications/delete — bulk delete by IDs in JSON body
func (h *NotificationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request"))
		return
	}

	if len(req.IDs) == 0 {
		respondErr(w, r, apperror.Validation("ids", "no notification ids provided"))
		return
	}

	if err := h.svc.Delete(r.Context(), userID, req.IDs); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondErr(w, r, notificationerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("delete notifications: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"success": true})
}

// DeleteOne handles DELETE /api/notifications/{id} — single delete by path param
func (h *NotificationHandler) DeleteOne(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	if err := h.svc.Delete(r.Context(), userID, []int64{id}); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondErr(w, r, notificationerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("delete notification %d: %w", id, err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UnreadCount handles GET /api/notifications/unread-count
func (h *NotificationHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	count, err := h.svc.CountUnread(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("count unread notifications: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]int64{"count": count})
}

// Types handles GET /api/notifications/types
func (h *NotificationHandler) Types(w http.ResponseWriter, r *http.Request) {
	types := []map[string]string{
		{"value": string(model.NotificationScanComplete), "label": "Scan Complete"},
		{"value": string(model.NotificationMediaAdded), "label": "Media Added"},
		{"value": string(model.NotificationTranscodeComplete), "label": "Transcode Complete"},
		{"value": string(model.NotificationTranscodeFailed), "label": "Transcode Failed"},
		{"value": string(model.NotificationSubtitleDownloaded), "label": "Subtitle Downloaded"},
		{"value": string(model.NotificationIdentifyComplete), "label": "Identify Complete"},
		{"value": string(model.NotificationLibraryWatcher), "label": "Library Watcher"},
	}

	respondJSON(w, http.StatusOK, types)
}
