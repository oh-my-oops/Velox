package apperror_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/mediaerr"
)

func TestAppErrorIs(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("get media 7: %w", mediaerr.NotFound())

	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{"same code", mediaerr.NotFound(), mediaerr.NotFound(), true},
		{"wrapped", wrapped, mediaerr.NotFound(), true},
		{"other code", mediaerr.NotFound(), mediaerr.FileNotFound(), false},
		{"plain error", errors.New("not found"), mediaerr.NotFound(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, errors.Is(tt.err, tt.target))
		})
	}
}

func TestMap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want apperror.Response
	}{
		{
			name: "app error",
			err:  autherr.InvalidCredentials(),
			want: apperror.Response{Message: "Invalid username or password", ErrorCode: "AUTH:10001", Status: http.StatusUnauthorized},
		},
		{
			name: "wrapped app error",
			err:  fmt.Errorf("login: %w", autherr.InvalidCredentials()),
			want: apperror.Response{Message: "Invalid username or password", ErrorCode: "AUTH:10001", Status: http.StatusUnauthorized},
		},
		{
			name: "validation names the field",
			err:  apperror.Validation("id", "invalid id"),
			want: apperror.Response{
				Message: "invalid id", ErrorCode: apperror.CodeValidation, Status: http.StatusBadRequest,
				ErrorTrace: []apperror.FieldError{{Field: "id", Message: "invalid id"}},
			},
		},
		{
			name: "other error never leaks",
			err:  errors.New("consume refresh token: sql: no rows in result set"),
			want: apperror.Response{Message: "Internal Server Error", ErrorCode: apperror.CodeInternal, Status: http.StatusInternalServerError},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, apperror.Map(tt.err))
		})
	}
}

func TestWrite(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	apperror.Write(w, httptest.NewRequest(http.MethodGet, "/api/media/7", nil), mediaerr.NotFound())

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, map[string]any{
		"error": "Media not found", "errorCode": "MEDIA:10001", "statusCode": float64(404),
	}, body)
}
