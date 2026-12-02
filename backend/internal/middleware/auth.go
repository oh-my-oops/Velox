package middleware

import (
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/auth"
)

// AuthConfig holds auth middleware configuration
type AuthConfig struct {
	JWTManager *auth.JWTManager
	// SkipPaths are paths that don't require authentication
	SkipPaths map[string]bool
}

// RequireAuth returns a middleware that requires valid JWT authentication.
// If an APIKeyStore is provided, api_key query params are also accepted.
// skipPaths are exact path matches; paths ending with "/*" are treated as prefix matches.
func RequireAuth(jwtManager *auth.JWTManager, apiKeyStore *auth.APIKeyStore, skipPaths ...string) func(http.Handler) http.Handler {
	skipMap := make(map[string]bool)
	var skipPrefixes []string
	var skipPatterns []string
	for _, p := range skipPaths {
		trimmed := strings.TrimSuffix(p, "/*")
		if strings.Contains(trimmed, "*") {
			// Mid-path glob pattern like "/api/media/*/trickplay/*"
			skipPatterns = append(skipPatterns, p)
		} else if strings.HasSuffix(p, "/*") {
			// Simple prefix like "/api/images/*"
			skipPrefixes = append(skipPrefixes, strings.TrimSuffix(p, "*"))
		} else {
			skipMap[p] = true
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if path should be skipped (exact match)
			if skipMap[r.URL.Path] {
				next.ServeHTTP(w, withOptionalJWTContext(r, jwtManager))
				return
			}
			// Check prefix matches
			for _, prefix := range skipPrefixes {
				if strings.HasPrefix(r.URL.Path, prefix) {
					next.ServeHTTP(w, withOptionalJWTContext(r, jwtManager))
					return
				}
			}
			// Check glob patterns (e.g. "/api/media/*/trickplay/*")
			for _, pattern := range skipPatterns {
				if matched, _ := path.Match(pattern, r.URL.Path); matched {
					next.ServeHTTP(w, withOptionalJWTContext(r, jwtManager))
					return
				}
			}

			// Try api_key query param first (short keys for external players)
			if apiKeyStore != nil {
				if apiKey := r.URL.Query().Get("api_key"); apiKey != "" {
					if entry := apiKeyStore.Validate(apiKey); entry != nil {
						ctx := auth.ContextWithUser(r.Context(), entry.UserID, entry.IsAdmin)
						next.ServeHTTP(w, r.WithContext(ctx))
						return
					}
				}
			}

			// Extract JWT from Authorization header or token query param
			token := extractToken(r)
			if token == "" {
				apperror.Write(w, r, autherr.Unauthorized())
				return
			}

			// Validate JWT
			claims, err := jwtManager.ValidateToken(token)
			if err != nil {
				apperror.Write(w, r, autherr.Unauthorized())
				return
			}

			// Add user + session info to context
			ctx := auth.ContextWithSession(r.Context(), claims.UserID, claims.IsAdmin, claims.SessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func withOptionalJWTContext(r *http.Request, jwtManager *auth.JWTManager) *http.Request {
	token := extractToken(r)
	if token == "" {
		return r
	}

	claims, err := jwtManager.ValidateToken(token)
	if err != nil {
		return r
	}

	ctx := auth.ContextWithSession(r.Context(), claims.UserID, claims.IsAdmin, claims.SessionID)
	return r.WithContext(ctx)
}

// RequireAdmin returns a middleware that requires admin access
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, isAdmin, ok := auth.UserFromContext(r.Context())
		if !ok || !isAdmin {
			apperror.Write(w, r, autherr.Forbidden())
			return
		}
		next.ServeHTTP(w, r)
	})
}

// OptionalAuth returns a middleware that extracts user info if available but doesn't require it
func OptionalAuth(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r)
			if token != "" {
				claims, err := jwtManager.ValidateToken(token)
				if err == nil {
					ctx := auth.ContextWithUser(r.Context(), claims.UserID, claims.IsAdmin)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SessionTracker tracks per-session activity (debounced to max 1 update/minute)
// Call this after RequireAuth to update last_active_at
func SessionTracker(sessionUpdateFunc func(sessionID int64)) func(http.Handler) http.Handler {
	var mu sync.Mutex
	lastUpdates := make(map[int64]time.Time)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionID := auth.SessionIDFromContext(r.Context())
			if sessionID > 0 {
				now := time.Now()
				mu.Lock()
				lastUpdate, exists := lastUpdates[sessionID]
				shouldUpdate := !exists || now.Sub(lastUpdate) > time.Minute
				if shouldUpdate {
					lastUpdates[sessionID] = now
				}
				mu.Unlock()

				if shouldUpdate && sessionUpdateFunc != nil {
					go sessionUpdateFunc(sessionID)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractToken(r *http.Request) string {
	// First try Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return parts[1]
		}
	}

	// Then try query param (for stream URLs where headers can't be set)
	return r.URL.Query().Get("token")
}
