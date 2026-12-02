package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/libraryerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/service"
)

type LibraryHandler struct {
	svc         *service.LibraryService
	activitySvc *service.ActivityService
}

func NewLibraryHandler(svc *service.LibraryService) *LibraryHandler {
	return &LibraryHandler{svc: svc}
}

func (h *LibraryHandler) SetActivityService(svc *service.ActivityService) {
	h.activitySvc = svc
}

func (h *LibraryHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _, _ := auth.UserFromContext(r.Context())
	libs, err := h.svc.ListVisible(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list libraries: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, libs)
}

type createLibraryReq struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
	Type  string   `json:"type"`

	// Cloud-backed library (Plan W). Present together or both nil.
	StorageProviderID *int64  `json:"storage_provider_id,omitempty"`
	SourceURL         *string `json:"source_url,omitempty"`
}

func (h *LibraryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createLibraryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if req.Name == "" {
		respondErr(w, r, apperror.Validation("name", "name is required"))
		return
	}

	// Cloud library path
	if req.StorageProviderID != nil && req.SourceURL != nil && *req.SourceURL != "" {
		if req.Type == model.LibraryTypeMusic {
			respondErr(w, r, libraryerr.MusicNeedsLocalFolders())
			return
		}
		lib, err := h.svc.CreateCloud(r.Context(), req.Name, req.Type, *req.StorageProviderID, *req.SourceURL)
		if err != nil {
			respondErr(w, r, fmt.Errorf("create cloud library: %w", err))
			return
		}
		respondJSON(w, http.StatusCreated, lib)
		return
	}

	// Local library path — existing flow.
	if len(req.Paths) == 0 {
		respondErr(w, r, apperror.Validation("paths", "at least one path is required"))
		return
	}
	for _, p := range req.Paths {
		info, err := os.Stat(p)
		if err != nil || !info.IsDir() {
			respondErr(w, r, libraryerr.PathNotFolder())
			return
		}
	}

	lib, err := h.svc.Create(r.Context(), req.Name, req.Type, req.Paths)
	if err != nil {
		respondErr(w, r, fmt.Errorf("create library: %w", err))
		return
	}
	respondJSON(w, http.StatusCreated, lib)
}

func (h *LibraryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		respondErr(w, r, fmt.Errorf("delete library: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *LibraryHandler) Scan(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	// Run scan in background, return job immediately
	force := r.URL.Query().Get("force") == "true"
	job, err := h.svc.Scan(r.Context(), id, force)
	if err != nil {
		respondErr(w, r, fmt.Errorf("scan library: %w", err))
		return
	}

	// Log library scan activity
	if h.activitySvc != nil {
		userID, _, ok := auth.UserFromContext(r.Context())
		if ok {
			h.activitySvc.Log(&userID, "library_scan", clientIP(r), nil, fmt.Sprintf(`{"library_id":%d,"force":%v}`, id, force))
		}
	}

	// Pipeline.Run blocks — run in goroutine would lose the job reference.
	// Instead, Pipeline creates the job synchronously (status=queued),
	// then runs stages. Caller gets the job ID to poll status.
	respondJSON(w, http.StatusAccepted, job)
}

func (h *LibraryHandler) ScanStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	jobs, err := h.svc.ScanJobs(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list scan jobs: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, jobs)
}
