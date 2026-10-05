package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/thawng/velox/internal/auth"
)

// CanSee reports whether a user may see the item with the given ID.
type CanSee func(ctx context.Context, userID, id int64) (bool, error)

// RequireVisible serves a request only when the signed-in user may see the
// item that the path value param names. Otherwise it answers 404, like for a
// missing item, so IDs from other libraries can't be probed. An ID that isn't
// a number is left to the handler to reject.
func RequireVisible(param string, canSee CanSee) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, _, ok := auth.UserFromContext(r.Context())
			if !ok {
				respondUnauthorized(w)
				return
			}
			id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			visible, err := canSee(r.Context(), userID, id)
			if err != nil {
				slog.Error("library access check failed", "path", r.URL.Path, "error", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error":"internal error"}`))
				return
			}
			if !visible {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error":"not found"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
