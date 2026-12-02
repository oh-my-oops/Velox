package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/usererr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/service"
)

type UserHandler struct {
	authSvc *service.AuthService
}

func NewUserHandler(authSvc *service.AuthService) *UserHandler {
	return &UserHandler{authSvc: authSvc}
}

// userError answers the service's generic not-found as USER:10001 and passes
// any other error on as it is.
func userError(err error) error {
	if errors.Is(err, service.ErrNotFound) {
		return usererr.NotFound()
	}
	return err
}

// List returns all users (admin only)
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.authSvc.ListUsers(r.Context())
	if err != nil {
		respondErr(w, r, fmt.Errorf("list users: %w", err))
		return
	}

	// json:"-" tag on PasswordHash already handles hiding it
	respondJSON(w, http.StatusOK, users)
}

type createUserReq struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	IsAdmin     bool   `json:"is_admin"`
}

// Create creates a new user (admin only)
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if field := firstEmptyField("username", req.Username, "password", req.Password, "display_name", req.DisplayName); field != "" {
		respondErr(w, r, apperror.Validation(field, "username, password and display_name are required"))
		return
	}

	user, err := h.authSvc.CreateUser(r.Context(), req.Username, req.Password, req.DisplayName, req.IsAdmin)
	if err != nil {
		respondErr(w, r, fmt.Errorf("create user: %w", err))
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

type updateUserReq struct {
	DisplayName string `json:"display_name"`
	IsAdmin     *bool  `json:"is_admin,omitempty"`
}

// Update updates a user (admin only)
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	user, err := h.authSvc.GetUser(r.Context(), id)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get user %d: %w", id, userError(err)))
		return
	}

	var req updateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if req.DisplayName != "" {
		user.DisplayName = req.DisplayName
	}
	if req.IsAdmin != nil {
		user.IsAdmin = *req.IsAdmin
	}

	if err := h.authSvc.UpdateUser(r.Context(), user); err != nil {
		respondErr(w, r, fmt.Errorf("update user %d: %w", id, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, user)
}

type resetPasswordReq struct {
	Password string `json:"password"`
}

// ResetPassword sets a new password for a user who forgot theirs and signs
// them out everywhere (admin only)
func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	var req resetPasswordReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if req.Password == "" {
		respondErr(w, r, apperror.Validation("password", "password is required"))
		return
	}

	if err := h.authSvc.ResetPassword(r.Context(), id, req.Password); err != nil {
		respondErr(w, r, fmt.Errorf("reset password of user %d: %w", id, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "password reset"})
}

// Delete deletes a user (admin only)
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	// Get current user from context
	currentUserID, _, _ := auth.UserFromContext(r.Context())

	if err := h.authSvc.DeleteUser(r.Context(), id, currentUserID); err != nil {
		respondErr(w, r, fmt.Errorf("delete user %d: %w", id, userError(err)))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type setLibraryAccessReq struct {
	LibraryIDs []int64 `json:"library_ids"`
}

// GetLibraryAccess returns which libraries a user can access (admin only)
func (h *UserHandler) GetLibraryAccess(w http.ResponseWriter, r *http.Request) {
	userID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	ids, err := h.authSvc.GetLibraryAccess(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get library access of user %d: %w", userID, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, map[string][]int64{"library_ids": ids})
}

// SetLibraryAccess sets which libraries a user can access (admin only)
func (h *UserHandler) SetLibraryAccess(w http.ResponseWriter, r *http.Request) {
	userID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	var req setLibraryAccessReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if err := h.authSvc.SetLibraryAccess(r.Context(), userID, req.LibraryIDs); err != nil {
		respondErr(w, r, fmt.Errorf("set library access of user %d: %w", userID, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "library access updated"})
}
