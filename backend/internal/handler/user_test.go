package handler

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
)

func TestUserHandlerErrors(t *testing.T) {
	env := newAccountsEnv(t)
	adminID := env.createUser(t, "admin", true)
	aliceID := env.createUser(t, "alice", false)
	admin := strconv.FormatInt(adminID, 10)
	alice := strconv.FormatInt(aliceID, 10)

	const validation = apperror.CodeValidation
	tests := []struct {
		name    string
		handler http.HandlerFunc
		req     *http.Request
		status  int
		code    string
		field   string
	}{
		{"create: body not JSON", env.users.Create, accountsRequest("/", "{", adminID), 400, validation, "body"},
		{"create: display name missing", env.users.Create, accountsRequest("/", `{"username":"bob","password":"password123"}`, adminID), 400, validation, "display_name"},
		{"create: invalid username", env.users.Create, accountsRequest("/", `{"username":"b@b","password":"password123","display_name":"Bob"}`, adminID), 400, "USER:10003", ""},
		{"create: password too short", env.users.Create, accountsRequest("/", `{"username":"bob","password":"short","display_name":"Bob"}`, adminID), 400, "USER:10004", ""},
		{"create: username taken", env.users.Create, accountsRequest("/", `{"username":"alice","password":"password123","display_name":"Alice"}`, adminID), 409, "USER:10002", ""},
		{"update: id not a number", env.users.Update, accountsRequest("/", `{}`, adminID, "id", "abc"), 400, validation, "id"},
		{"update: unknown user", env.users.Update, accountsRequest("/", `{}`, adminID, "id", "999"), 404, "USER:10001", ""},
		{"update: body not JSON", env.users.Update, accountsRequest("/", "{", adminID, "id", admin), 400, validation, "body"},
		{"update: demote the last admin", env.users.Update, accountsRequest("/", `{"is_admin":false}`, adminID, "id", admin), 400, "USER:10005", ""},
		{"reset password: id not a number", env.users.ResetPassword, accountsRequest("/", `{"password":"password456"}`, adminID, "id", "abc"), 400, validation, "id"},
		{"reset password: body not JSON", env.users.ResetPassword, accountsRequest("/", "{", adminID, "id", alice), 400, validation, "body"},
		{"reset password: password missing", env.users.ResetPassword, accountsRequest("/", `{}`, adminID, "id", alice), 400, validation, "password"},
		{"reset password: password too short", env.users.ResetPassword, accountsRequest("/", `{"password":"short"}`, adminID, "id", alice), 400, "USER:10004", ""},
		{"reset password: unknown user", env.users.ResetPassword, accountsRequest("/", `{"password":"password456"}`, adminID, "id", "999"), 404, "USER:10001", ""},
		{"delete: id not a number", env.users.Delete, accountsRequest("/", "", adminID, "id", "abc"), 400, validation, "id"},
		{"delete: own account", env.users.Delete, accountsRequest("/", "", adminID, "id", admin), 400, "USER:10006", ""},
		{"delete: unknown user", env.users.Delete, accountsRequest("/", "", adminID, "id", "999"), 404, "USER:10001", ""},
		{"delete: the last admin", env.users.Delete, accountsRequest("/", "", aliceID, "id", admin), 400, "USER:10005", ""},
		{"get library access: id not a number", env.users.GetLibraryAccess, accountsRequest("/", "", adminID, "id", "abc"), 400, validation, "id"},
		{"get library access: unknown user", env.users.GetLibraryAccess, accountsRequest("/", "", adminID, "id", "999"), 404, "USER:10001", ""},
		{"set library access: id not a number", env.users.SetLibraryAccess, accountsRequest("/", `{}`, adminID, "id", "abc"), 400, validation, "id"},
		{"set library access: body not JSON", env.users.SetLibraryAccess, accountsRequest("/", "{", adminID, "id", admin), 400, validation, "body"},
		{"set library access: unknown user", env.users.SetLibraryAccess, accountsRequest("/", `{"library_ids":[]}`, adminID, "id", "999"), 404, "USER:10001", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, tt.req)
			assertAccountError(t, w, tt.status, tt.code, tt.field)
		})
	}
}
