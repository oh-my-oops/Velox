package handler

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

func TestBrowseHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	_, err := db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash, is_admin) VALUES (2, 'kid', 'Kid', 'x', 0);
		INSERT INTO libraries (id, name, path, type) VALUES (1, 'Two roots', '/a', 'movies'), (2, 'No roots', '/b', 'movies');
		INSERT INTO library_paths (library_id, path) VALUES (1, '/a'), (1, '/b');`)
	require.NoError(t, err)

	h := NewBrowseHandler(service.NewBrowseService(repository.NewLibraryRepo(db), repository.NewMediaRepo(db),
		repository.NewMediaFileRepo(db), repository.NewUserRepo(db)))

	asKid := libReq("GET", "/api/browse?library_id=1", "")
	asKid = asKid.WithContext(auth.ContextWithUser(context.Background(), 2, false))

	runLibErrCases(t, []libErrCase{
		{"path climbs out", h.Browse, libReq("GET", "/api/browse?library_id=1&path=a/../..", ""), 400, apperror.CodeValidation},
		{"bad library_id", h.Browse, libReq("GET", "/api/browse?library_id=x", ""), 400, apperror.CodeValidation},
		{"missing library", h.Browse, libReq("GET", "/api/browse?library_id=99", ""), 404, "LIBRARY:10001"},
		{"no access", h.Browse, asKid, 403, "LIBRARY:10002"},
		{"root the library lacks", h.Browse, libReq("GET", "/api/browse?library_id=1&path=root:5", ""), 400, "LIBRARY:10003"},
		{"library without folders", h.Browse, libReq("GET", "/api/browse?library_id=2", ""), 400, "LIBRARY:10004"},
	})
}
