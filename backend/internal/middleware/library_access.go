package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/auth"
)

// CanSee reports whether a user may see the item with the given ID.
type CanSee func(ctx context.Context, userID, id int64) (bool, error)

// RequireVisible serves a request only when the signed-in user may see the
// item that the path value param names. Otherwise it answers notFound, the
// handler's answer for a missing item, so IDs from other libraries can't be
// probed. An ID that isn't a number is left to the handler to reject.
func RequireVisible(param string, canSee CanSee, notFound apperror.AppError) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, _, ok := auth.UserFromContext(r.Context())
			if !ok {
				apperror.Write(w, r, autherr.Unauthorized())
				return
			}
			id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			visible, err := canSee(r.Context(), userID, id)
			if err != nil {
				apperror.Write(w, r, fmt.Errorf("library access check: %w", err))
				return
			}
			if !visible {
				apperror.Write(w, r, notFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
