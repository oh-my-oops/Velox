package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/webhookerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// validateEvents checks that events is a valid JSON string array and returns it normalized.
func validateEvents(raw string) (string, bool) {
	if raw == "" {
		return "[]", true
	}
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return "", false
	}
	b, _ := json.Marshal(arr)
	return string(b), true
}

// WebhookHandler handles webhook CRUD endpoints.
type WebhookHandler struct {
	svc *service.WebhookService
}

func NewWebhookHandler(svc *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{svc: svc}
}

// List returns all webhooks.
// GET /api/admin/webhooks
func (h *WebhookHandler) List(w http.ResponseWriter, r *http.Request) {
	hooks, err := h.svc.List(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("list webhooks: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, hooks)
}

type createWebhookReq struct {
	URL    string `json:"url"`
	Events string `json:"events"` // JSON array string, e.g. '["scan.complete","media.added"]'
	Secret string `json:"secret"`
	Active *bool  `json:"active"`
}

// Create adds a new webhook.
// POST /api/admin/webhooks
func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createWebhookReq
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if req.URL == "" {
		respondErr(w, r, apperror.Validation("url", "url is required"))
		return
	}
	events, ok := validateEvents(req.Events)
	if !ok {
		respondErr(w, r, apperror.Validation("events", "events must be a JSON array of strings"))
		return
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}

	webhook := &model.Webhook{
		URL:    req.URL,
		Events: events,
		Secret: req.Secret,
		Active: active,
	}

	if err := h.svc.Create(r.Context(), webhook); err != nil {
		respondErr(w, r, fmt.Errorf("create webhook: %w", err))
		return
	}
	respondJSON(w, http.StatusCreated, webhook)
}

type updateWebhookReq struct {
	URL    *string `json:"url"`
	Events *string `json:"events"`
	Secret *string `json:"secret"`
	Active *bool   `json:"active"`
}

// Update modifies an existing webhook.
// PUT /api/admin/webhooks/{id}
func (h *WebhookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	existing, err := h.svc.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		respondErr(w, r, webhookerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get webhook: %w", err))
		return
	}

	var req updateWebhookReq
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if req.URL != nil {
		existing.URL = *req.URL
	}
	if req.Events != nil {
		events, ok := validateEvents(*req.Events)
		if !ok {
			respondErr(w, r, apperror.Validation("events", "events must be a JSON array of strings"))
			return
		}
		existing.Events = events
	}
	if req.Secret != nil {
		existing.Secret = *req.Secret
	}
	if req.Active != nil {
		existing.Active = *req.Active
	}

	if err := h.svc.Update(r.Context(), existing); err != nil {
		respondErr(w, r, fmt.Errorf("update webhook: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, existing)
}

// Delete removes a webhook.
// DELETE /api/admin/webhooks/{id}
func (h *WebhookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		respondErr(w, r, fmt.Errorf("delete webhook: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
