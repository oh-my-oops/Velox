package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/service"
)

type AuthHandler struct {
	authSvc     *service.AuthService
	activitySvc *service.ActivityService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) SetActivityService(svc *service.ActivityService) {
	h.activitySvc = svc
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResp struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int      `json:"expires_in"` // seconds
	User         userInfo `json:"user"`
}

type userInfo struct {
	ID          int64             `json:"id"`
	Username    string            `json:"username"`
	DisplayName string            `json:"display_name"`
	IsAdmin     bool              `json:"is_admin"`
	ProfilePath model.ProfilePath `json:"profile_path,omitempty"`
}

// Login validates credentials and returns tokens
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if field := firstEmptyField("username", req.Username, "password", req.Password); field != "" {
		respondErr(w, r, apperror.Validation(field, "username and password are required"))
		return
	}

	// Get client info
	deviceName := r.Header.Get("X-Device-Name")
	ipAddress := clientIP(r)
	userAgent := r.UserAgent()

	user, tokens, err := h.authSvc.Login(r.Context(), req.Username, req.Password, deviceName, ipAddress, userAgent)
	if err != nil {
		respondErr(w, r, fmt.Errorf("login: %w", err))
		return
	}

	// Log successful login
	if h.activitySvc != nil {
		h.activitySvc.Log(&user.ID, "login", ipAddress, nil, "")
	}

	respondJSON(w, http.StatusOK, loginResp{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    900, // 15 minutes
		User:         newUserInfo(user),
	})
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token"`
}

// Refresh rotates refresh token and returns new tokens
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if req.RefreshToken == "" {
		respondErr(w, r, apperror.Validation("refresh_token", "refresh_token is required"))
		return
	}

	deviceName := r.Header.Get("X-Device-Name")
	ipAddress := clientIP(r)
	userAgent := r.UserAgent()

	tokens, err := h.authSvc.Refresh(r.Context(), req.RefreshToken, deviceName, ipAddress, userAgent)
	if err != nil {
		respondErr(w, r, fmt.Errorf("refresh session: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    900,
	})
}

type changePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePassword allows user to change their password
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	var req changePasswordReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if field := firstEmptyField("old_password", req.OldPassword, "new_password", req.NewPassword); field != "" {
		respondErr(w, r, apperror.Validation(field, "old_password and new_password are required"))
		return
	}

	if err := h.authSvc.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		respondErr(w, r, fmt.Errorf("change password of user %d: %w", userID, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "password changed - please login again"})
}

// Me returns current user info
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, isAdmin, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	user, err := h.authSvc.GetUser(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("get user %d: %w", userID, userError(err)))
		return
	}

	respondJSON(w, http.StatusOK, userInfo{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		IsAdmin:     isAdmin,
		ProfilePath: user.AvatarPath,
	})
}

func newUserInfo(user *model.User) userInfo {
	return userInfo{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		IsAdmin:     user.IsAdmin,
		ProfilePath: user.AvatarPath,
	}
}

// firstEmptyField returns the name of the first empty value among name/value
// pairs, or "" when all are set:
//
//	firstEmptyField("username", req.Username, "password", req.Password)
func firstEmptyField(nameValues ...string) string {
	for i := 0; i+1 < len(nameValues); i += 2 {
		if nameValues[i+1] == "" {
			return nameValues[i]
		}
	}
	return ""
}

// Logout invalidates the refresh token
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	if req.RefreshToken != "" {
		if err := h.authSvc.Logout(r.Context(), req.RefreshToken); err != nil {
			respondErr(w, r, fmt.Errorf("logout: %w", err))
			return
		}

		respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
		return
	}

	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, apperror.Validation("refresh_token", "refresh_token is required when no access token is provided"))
		return
	}

	sessionID := auth.SessionIDFromContext(r.Context())
	if sessionID == 0 {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	if err := h.authSvc.RevokeSession(r.Context(), sessionID, userID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			err = autherr.SessionNotFound()
		}
		respondErr(w, r, fmt.Errorf("revoke session %d: %w", sessionID, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// ListSessions returns all active sessions for the current user
func (h *AuthHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	sessions, err := h.authSvc.ListSessions(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list sessions of user %d: %w", userID, err))
		return
	}

	respondJSON(w, http.StatusOK, sessions)
}

// RevokeSession revokes a specific session
func (h *AuthHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	sessionID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid session id"))
		return
	}

	if err := h.authSvc.RevokeSession(r.Context(), sessionID, userID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			err = autherr.SessionNotFound()
		}
		respondErr(w, r, fmt.Errorf("revoke session %d: %w", sessionID, err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "session revoked"})
}
