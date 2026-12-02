package handler

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestWebhookHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	svc := service.NewWebhookService(repository.NewWebhookRepo(db))
	hook := &model.Webhook{URL: "http://hooks.example/velox", Events: "[]", Active: true}
	require.NoError(t, svc.Create(context.Background(), hook))
	h := NewWebhookHandler(svc)

	create := func(body string) *http.Request { return libReq("POST", "/api/admin/webhooks", body) }
	update := func(id, body string) *http.Request {
		return libReq("PUT", "/api/admin/webhooks/"+id, body, "id", id)
	}
	id := strconv.FormatInt(hook.ID, 10)
	runLibErrCases(t, []libErrCase{
		{"create: body not JSON", h.Create, create("{"), 400, apperror.CodeValidation},
		{"create: no url", h.Create, create(`{"events":"[]"}`), 400, apperror.CodeValidation},
		{"create: events not a list", h.Create, create(`{"url":"http://hooks.example/x","events":"scan.complete"}`), 400, apperror.CodeValidation},
		{"update: bad id", h.Update, update("x", `{}`), 400, apperror.CodeValidation},
		{"update: missing", h.Update, update("99", `{}`), 404, "WEBHOOK:10001"},
		{"update: body not JSON", h.Update, update(id, "{"), 400, apperror.CodeValidation},
		{"update: events not a list", h.Update, update(id, `{"events":"scan.complete"}`), 400, apperror.CodeValidation},
		{"delete: bad id", h.Delete, libReq("DELETE", "/api/admin/webhooks/x", "", "id", "x"), 400, apperror.CodeValidation},
	})
}
