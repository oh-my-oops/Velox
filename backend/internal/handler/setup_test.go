package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
)

func TestSetupHandlerErrors(t *testing.T) {
	env := newAccountsEnv(t)

	tests := []struct {
		name   string
		body   string
		status int
		code   string
		field  string
	}{
		{"body not JSON", "{", 400, apperror.CodeValidation, "body"},
		{"display name missing", `{"username":"admin","password":"password123"}`, 400, apperror.CodeValidation, "display_name"},
		{"invalid username", `{"username":"a","password":"password123","display_name":"Admin"}`, 400, "USER:10003", ""},
		{"password too short", `{"username":"admin","password":"short","display_name":"Admin"}`, 400, "USER:10004", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			env.setup.Setup(w, accountsRequest("/", tt.body, 0))
			assertAccountError(t, w, tt.status, tt.code, tt.field)
		})
	}

	t.Run("runs once", func(t *testing.T) {
		w := httptest.NewRecorder()
		env.setup.Setup(w, accountsRequest("/", `{"username":"admin","password":"password123","display_name":"Admin"}`, 0))
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		w = httptest.NewRecorder()
		env.setup.Setup(w, accountsRequest("/", `{"username":"admin2","password":"password123","display_name":"Admin 2"}`, 0))
		assertAccountError(t, w, http.StatusForbidden, "SETUP:10001", "")
	})
}
