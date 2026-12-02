package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestSchedulerHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	sched := service.NewScheduler(repository.NewScheduledTaskRepository(db))
	started, release := make(chan struct{}), make(chan struct{})
	sched.Register("slow", time.Hour, func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	h := NewSchedulerHandler(sched)

	// Keep "slow" running while the cases run.
	w := httptest.NewRecorder()
	h.RunTask(w, libReq("POST", "/api/admin/tasks/slow/run", "", "name", "slow"))
	require.Equal(t, http.StatusAccepted, w.Code, w.Body.String())
	<-started
	t.Cleanup(func() { close(release) })

	run := func(name string) *http.Request {
		return libReq("POST", "/api/admin/tasks/"+name+"/run", "", "name", name)
	}
	update := func(body string) *http.Request {
		return libReq("PATCH", "/api/admin/tasks/slow", body, "name", "slow")
	}
	runLibErrCases(t, []libErrCase{
		{"run: no name", h.RunTask, libReq("POST", "/api/admin/tasks/run", ""), 400, apperror.CodeValidation},
		{"run: unknown task", h.RunTask, run("nope"), 404, "ADMIN:10002"},
		{"run: already running", h.RunTask, run("slow"), 404, "ADMIN:10003"},
		{"update: no name", h.UpdateTask, libReq("PATCH", "/api/admin/tasks", `{"interval":"1h"}`), 400, apperror.CodeValidation},
		{"update: body not JSON", h.UpdateTask, update("{"), 400, apperror.CodeValidation},
		{"update: no interval", h.UpdateTask, update(`{}`), 400, apperror.CodeValidation},
		{"update: bad interval", h.UpdateTask, update(`{"interval":"soon"}`), 400, apperror.CodeValidation},
	})
}
