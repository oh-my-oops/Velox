package handler

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/trickplay"
)

func TestTrickplayHandler_Errors(t *testing.T) {
	db := openLibTestDB(t)
	ctx := context.Background()
	lib, err := repository.NewLibraryRepo(db).Create(ctx, "Movies", model.LibraryTypeMovies, []string{t.TempDir()})
	require.NoError(t, err)
	mediaRepo := repository.NewMediaRepo(db)
	noFile := &model.Media{LibraryID: lib.ID, MediaType: "movie", Title: "No file", SortTitle: "No file"}
	require.NoError(t, mediaRepo.Create(ctx, noFile))
	cloud := &model.Media{LibraryID: lib.ID, MediaType: "movie", Title: "Cloud", SortTitle: "Cloud"}
	require.NoError(t, mediaRepo.Create(ctx, cloud))
	files := repository.NewMediaFileRepo(db)
	require.NoError(t, files.Create(ctx, &model.MediaFile{MediaID: cloud.ID, FilePath: "gdrive://abc123", IsPrimary: true}))

	stream := service.NewStreamService(files, nil, nil)
	h := NewTrickplayHandler(trickplay.New(t.TempDir(), 10, ""), stream, auth.NewAPIKeyStore())
	off := NewTrickplayHandler(nil, stream, nil)

	plain, inCloud := strconv.FormatInt(noFile.ID, 10), strconv.FormatInt(cloud.ID, 10)
	vtt := func(id string) *http.Request {
		return libReq("GET", "/api/media/"+id+"/trickplay/manifest.vtt", "", "id", id)
	}
	sprite := func(id, name string) *http.Request {
		return libReq("GET", "/api/media/"+id+"/trickplay/sprite", "", "id", id, "sprite", name)
	}
	runLibErrCases(t, []libErrCase{
		{"vtt: disabled", off.ServeVTT, vtt(plain), 404, "TRICKPLAY:10001"},
		{"sprite: disabled", off.ServeSprite, sprite(plain, "sprite_1.jpg"), 404, "TRICKPLAY:10001"},
		{"vtt: bad id", h.ServeVTT, vtt("x"), 400, apperror.CodeValidation},
		{"vtt: media without a file", h.ServeVTT, vtt(plain), 404, "MEDIA:10001"},
		{"vtt: cloud media", h.ServeVTT, vtt(inCloud), 404, "TRICKPLAY:10002"},
		{"sprite: bad id", h.ServeSprite, sprite("x", "sprite_1.jpg"), 400, apperror.CodeValidation},
		{"sprite: bad name", h.ServeSprite, sprite(plain, "../1.jpg"), 400, apperror.CodeValidation},
		{"sprite: not made yet", h.ServeSprite, sprite(plain, "sprite_1.jpg"), 404, "TRICKPLAY:10003"},
	})
}
