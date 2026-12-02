package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/clouderr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/cloudstorage"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

// StorageProviderHandler exposes CRUD + auth flow for cloud storage providers.
// Disabled (nil registry) when VELOX_CLOUD_SOURCES_ENABLED=false.
type StorageProviderHandler struct {
	registry     *cloudstorage.Registry
	providerRepo *repository.StorageProviderRepo
	libraryRepo  *repository.LibraryRepo
	cryptoKey    []byte
}

func NewStorageProviderHandler(
	registry *cloudstorage.Registry,
	providerRepo *repository.StorageProviderRepo,
	libraryRepo *repository.LibraryRepo,
	cryptoKey []byte,
) *StorageProviderHandler {
	return &StorageProviderHandler{
		registry:     registry,
		providerRepo: providerRepo,
		libraryRepo:  libraryRepo,
		cryptoKey:    cryptoKey,
	}
}

// Enabled reports whether cloud storage is wired up.
func (h *StorageProviderHandler) Enabled() bool {
	return h != nil && h.registry != nil
}

// providerView is the outward shape returned to the admin UI. It deliberately
// omits credentials_encrypted and derives health status on the server so the
// frontend doesn't need the same time-math logic.
type providerView struct {
	ID               int64      `json:"id"`
	ProviderType     string     `json:"provider_type"`
	DisplayName      string     `json:"display_name"`
	AccountEmail     string     `json:"account_email"`
	AccountType      *string    `json:"account_type,omitempty"`
	QuotaBytes       *int64     `json:"quota_bytes,omitempty"`
	UsedBytes        *int64     `json:"used_bytes,omitempty"`
	AccountExpiresAt *time.Time `json:"account_expires_at,omitempty"`
	TokenExpiresAt   *time.Time `json:"token_expires_at,omitempty"`
	LastRefreshAt    *time.Time `json:"last_refresh_at,omitempty"`
	LastError        *string    `json:"last_error,omitempty"`
	Health           string     `json:"health"`
	CreatedAt        time.Time  `json:"created_at"`
}

func toView(p *model.StorageProvider, now time.Time) providerView {
	return providerView{
		ID:               p.ID,
		ProviderType:     p.ProviderType,
		DisplayName:      p.DisplayName,
		AccountEmail:     p.AccountEmail,
		AccountType:      p.AccountType,
		QuotaBytes:       p.QuotaBytes,
		UsedBytes:        p.UsedBytes,
		AccountExpiresAt: p.AccountExpiresAt,
		TokenExpiresAt:   p.TokenExpiresAt,
		LastRefreshAt:    p.LastRefreshAt,
		LastError:        p.LastError,
		Health:           string(p.ComputeHealth(now)),
		CreatedAt:        p.CreatedAt,
	}
}

// --- Driver catalog ---

// ListDrivers returns registered drivers (for the admin UI type dropdown).
func (h *StorageProviderHandler) ListDrivers(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	respondJSON(w, http.StatusOK, h.registry.List())
}

// --- Provider CRUD ---

type createProviderRequest struct {
	ProviderType string `json:"provider_type"`
	DisplayName  string `json:"display_name"`
	Auth         struct {
		Flow     string `json:"flow"` // "password" | "oauth"
		Email    string `json:"email,omitempty"`
		Password string `json:"password,omitempty"`
		Code     string `json:"code,omitempty"`         // OAuth only
		Redirect string `json:"redirect_uri,omitempty"` // OAuth only
	} `json:"auth"`
}

// Create logs in the provider via its driver, then persists an encrypted
// credentials row. Failing VIP accounts (fshare Fee tier) are rejected at
// create time rather than at first playback.
func (h *StorageProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	var req createProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid body"))
		return
	}
	if req.ProviderType == "" || req.DisplayName == "" {
		field := "provider_type"
		if req.ProviderType != "" {
			field = "display_name"
		}
		respondErr(w, r, apperror.Validation(field, "provider_type and display_name are required"))
		return
	}

	driver, err := h.registry.Get(req.ProviderType)
	if err != nil {
		respondErr(w, r, apperror.Validation("provider_type", "unknown provider type"))
		return
	}

	ctx := r.Context()
	var creds *cloudstorage.Credentials
	switch req.Auth.Flow {
	case "password":
		pwDriver, ok := driver.(cloudstorage.PasswordAuthDriver)
		if !ok {
			respondErr(w, r, apperror.Validation("auth.flow", "driver does not support password auth"))
			return
		}
		if req.Auth.Email == "" || req.Auth.Password == "" {
			field := "auth.email"
			if req.Auth.Email != "" {
				field = "auth.password"
			}
			respondErr(w, r, apperror.Validation(field, "email and password are required"))
			return
		}
		creds, err = pwDriver.AuthenticatePassword(ctx, req.Auth.Email, req.Auth.Password)
	case "oauth":
		oauthDriver, ok := driver.(cloudstorage.OAuthDriver)
		if !ok {
			respondErr(w, r, apperror.Validation("auth.flow", "driver does not support oauth"))
			return
		}
		creds, err = oauthDriver.ExchangeCode(ctx, req.Auth.Code, req.Auth.Redirect)
	default:
		respondErr(w, r, apperror.Validation("auth.flow", "auth.flow must be 'password' or 'oauth'"))
		return
	}
	if err != nil {
		respondErr(w, r, cloudError(err))
		return
	}

	// Fetch AccountInfo eagerly so we can gate non-VIP accounts + populate the
	// admin UI card without a second round-trip.
	provider, err := driver.NewProvider(creds)
	if err != nil {
		respondErr(w, r, fmt.Errorf("new %s provider: %w", driver.Type(), err))
		return
	}
	info, err := provider.GetAccountInfo(ctx)
	if err != nil {
		respondErr(w, r, cloudError(err))
		return
	}
	if driver.Type() == "fshare" && info.AccountType != "Vip" {
		respondErr(w, r, clouderr.VIPRequired())
		return
	}

	blob, err := cloudstorage.EncryptCredentials(h.cryptoKey, creds)
	if err != nil {
		respondErr(w, r, fmt.Errorf("encrypt credentials: %w", err))
		return
	}

	sp := &model.StorageProvider{
		UserID:               userID,
		ProviderType:         driver.Type(),
		DisplayName:          req.DisplayName,
		AccountEmail:         info.Email,
		CredentialsEncrypted: blob,
		AccountType:          &info.AccountType,
	}
	if info.QuotaBytes > 0 {
		q := info.QuotaBytes
		sp.QuotaBytes = &q
	}
	if !info.ExpiresAt.IsZero() {
		exp := info.ExpiresAt
		sp.AccountExpiresAt = &exp
	}
	if !creds.ExpiresAt.IsZero() {
		exp := creds.ExpiresAt
		sp.TokenExpiresAt = &exp
	}
	now := time.Now()
	sp.LastRefreshAt = &now
	sp.LastCheckAt = &now

	if err := h.providerRepo.Create(ctx, sp); err != nil {
		respondErr(w, r, fmt.Errorf("save storage provider: %w", err))
		return
	}
	respondJSON(w, http.StatusCreated, toView(sp, now))
}

// List returns all providers for the calling user.
func (h *StorageProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	providers, err := h.providerRepo.ListByUser(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list providers of user %d: %w", userID, err))
		return
	}
	now := time.Now()
	out := make([]providerView, 0, len(providers))
	for _, p := range providers {
		out = append(out, toView(p, now))
	}
	respondJSON(w, http.StatusOK, out)
}

// Delete removes a provider and nulls out storage_provider_id on its libraries.
func (h *StorageProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	if err := h.providerRepo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondErr(w, r, clouderr.ProviderNotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("delete provider %d: %w", id, err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Refresh re-runs the auth flow and updates the stored credentials. Useful for
// manually kicking a stale provider without waiting for the scheduler.
func (h *StorageProviderHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	ctx := r.Context()

	sp, err := h.providerRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondErr(w, r, clouderr.ProviderNotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("get provider %d: %w", id, err))
		return
	}
	driver, err := h.registry.Get(sp.ProviderType)
	if err != nil {
		respondErr(w, r, fmt.Errorf("%w: %w", clouderr.UnsupportedProvider(), err))
		return
	}
	creds, err := cloudstorage.DecryptCredentials(h.cryptoKey, sp.CredentialsEncrypted)
	if err != nil {
		respondErr(w, r, fmt.Errorf("decrypt credentials of provider %d: %w", sp.ID, err))
		return
	}

	var fresh *cloudstorage.Credentials
	switch d := driver.(type) {
	case cloudstorage.PasswordAuthDriver:
		if creds.Email == "" || creds.Password == "" {
			respondErr(w, r, clouderr.CredentialsIncomplete())
			return
		}
		fresh, err = d.AuthenticatePassword(ctx, creds.Email, creds.Password)
	case cloudstorage.OAuthDriver:
		fresh, err = d.RefreshToken(ctx, creds)
	default:
		respondErr(w, r, clouderr.RefreshNotSupported())
		return
	}
	if err != nil {
		respondErr(w, r, cloudError(err))
		return
	}

	blob, err := cloudstorage.EncryptCredentials(h.cryptoKey, fresh)
	if err != nil {
		respondErr(w, r, fmt.Errorf("encrypt credentials: %w", err))
		return
	}
	if err := h.providerRepo.UpdateCredentials(ctx, sp.ID, blob, fresh.ExpiresAt); err != nil {
		respondErr(w, r, fmt.Errorf("save credentials of provider %d: %w", sp.ID, err))
		return
	}

	// Re-fetch the refreshed row so the response reflects new token_expires_at.
	if updated, err := h.providerRepo.GetByID(ctx, sp.ID); err == nil {
		sp = updated
	}
	respondJSON(w, http.StatusOK, toView(sp, time.Now()))
}

// ValidateURL lets the admin UI test a folder URL against a saved provider.
// Returns the resolved folder ID + how many items are inside.
func (h *StorageProviderHandler) ValidateURL(w http.ResponseWriter, r *http.Request) {
	if !h.Enabled() {
		respondErr(w, r, clouderr.Disabled())
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid body"))
		return
	}

	ctx := r.Context()
	sp, err := h.providerRepo.GetByID(ctx, id)
	if err != nil {
		respondErr(w, r, clouderr.ProviderNotFound())
		return
	}
	driver, err := h.registry.Get(sp.ProviderType)
	if err != nil {
		respondErr(w, r, fmt.Errorf("%w: %w", clouderr.UnsupportedProvider(), err))
		return
	}
	creds, err := cloudstorage.DecryptCredentials(h.cryptoKey, sp.CredentialsEncrypted)
	if err != nil {
		respondErr(w, r, fmt.Errorf("decrypt credentials of provider %d: %w", sp.ID, err))
		return
	}
	provider, err := driver.NewProvider(creds)
	if err != nil {
		respondErr(w, r, fmt.Errorf("new %s provider: %w", sp.ProviderType, err))
		return
	}
	folderID, err := provider.ParseFolderURL(body.URL)
	if err != nil {
		respondErr(w, r, clouderr.InvalidURL())
		return
	}
	items, err := provider.ListFolder(ctx, folderID)
	if err != nil {
		respondErr(w, r, cloudError(err))
		return
	}

	// Show the first 3 names as a sanity check for the admin.
	sample := make([]string, 0, 3)
	for i := 0; i < len(items) && i < 3; i++ {
		sample = append(sample, items[i].Name)
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"folder_id":    folderID,
		"item_count":   len(items),
		"sample_names": sample,
	})
}

// cloudError turns an error from a cloud driver or provider into the CLOUD
// error the client gets. Shared with stream_url.go. An error that is none of
// the cloudstorage ones is the provider failing: a 502 that keeps err in the
// chain for the log.
func cloudError(err error) error {
	switch {
	case errors.Is(err, cloudstorage.ErrInvalidCredentials):
		return clouderr.InvalidCredentials()
	case errors.Is(err, cloudstorage.ErrSessionExpired):
		return clouderr.SessionExpired()
	case errors.Is(err, cloudstorage.ErrAccountNotPremium):
		return clouderr.VIPRequired()
	case errors.Is(err, cloudstorage.ErrRateLimit):
		return clouderr.RateLimited()
	case errors.Is(err, cloudstorage.ErrInvalidURL):
		return clouderr.InvalidURL()
	case errors.Is(err, cloudstorage.ErrFileNotFound):
		return clouderr.FileNotFound()
	default:
		return fmt.Errorf("%w: %w", clouderr.ProviderFailed(), err)
	}
}
