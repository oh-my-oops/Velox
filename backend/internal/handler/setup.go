package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/setuperr"
	"github.com/oh-my-oops/velox/internal/service"
)

type SetupHandler struct {
	setupSvc *service.SetupService
}

func NewSetupHandler(setupSvc *service.SetupService) *SetupHandler {
	return &SetupHandler{setupSvc: setupSvc}
}

// Status returns whether the system is configured
func (h *SetupHandler) Status(w http.ResponseWriter, r *http.Request) {
	configured, err := h.setupSvc.Status(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("check setup status: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"configured": configured})
}

type setupReq struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// Setup creates the first admin user (only works when not configured)
func (h *SetupHandler) Setup(w http.ResponseWriter, r *http.Request) {
	// Check if already configured
	configured, err := h.setupSvc.Status(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("check setup status: %w", err))
		return
	}
	if configured {
		respondErr(w, r, setuperr.AlreadyDone())
		return
	}

	var req setupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if field := firstEmptyField("username", req.Username, "password", req.Password, "display_name", req.DisplayName); field != "" {
		respondErr(w, r, apperror.Validation(field, "username, password and display_name are required"))
		return
	}

	user, err := h.setupSvc.CreateFirstAdmin(r.Context(), req.Username, req.Password, req.DisplayName)
	if err != nil {
		respondErr(w, r, fmt.Errorf("create first admin: %w", err))
		return
	}

	// Don't return password hash
	user.PasswordHash = ""
	respondJSON(w, http.StatusCreated, user)
}

// WizardStatus returns whether the setup wizard has been completed.
// GET /api/setup/wizard
func (h *SetupHandler) WizardStatus(w http.ResponseWriter, r *http.Request) {
	completed, err := h.setupSvc.WizardCompleted(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("load wizard status: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"completed": completed})
}

// CompleteWizard marks the setup wizard as completed.
// POST /api/setup/wizard/complete
func (h *SetupHandler) CompleteWizard(w http.ResponseWriter, r *http.Request) {
	if err := h.setupSvc.CompleteWizard(r.Context()); err != nil {
		respondErr(w, r, fmt.Errorf("save wizard status: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"completed": true})
}
