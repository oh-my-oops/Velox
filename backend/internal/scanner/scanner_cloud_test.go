package scanner

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/cloudstorage"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

// A cloud scan indexes files it hasn't seen and skips the ones it has.
func TestScanCloudLibrary_IndexesNewFiles(t *testing.T) {
	db := openPipelineTestDB(t)
	ctx := context.Background()
	libs := repository.NewLibraryRepo(db)
	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'u', 'u', 'x')`)
	require.NoError(t, err)
	res, err := db.Exec(`INSERT INTO storage_providers (user_id, provider_type, display_name, account_email, credentials_encrypted) VALUES (1, 'fshare', 'FShare', 'a@b.c', x'00')`)
	require.NoError(t, err)
	providerID, err := res.LastInsertId()
	require.NoError(t, err)
	lib, err := libs.CreateCloud(ctx, "Cloud", model.LibraryTypeMovies, providerID, "https://www.fshare.vn/folder/root")
	require.NoError(t, err)
	s := New(db, repository.NewMediaRepo(db), repository.NewMediaFileRepo(db), libs)
	provider := &fakeProvider{typeName: "fshare", folders: map[string][]cloudstorage.Item{
		"root": {{ID: "m1", Name: "Avatar.2009.mkv", Mimetype: "video/x-matroska", Size: 5_000_000_000}},
	}}

	total, added, errs, err := s.ScanCloudLibrary(ctx, lib.ID, provider, "root", false)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1, 0}, []int{total, added, errs}, "total, new, errors")

	total, added, errs, err = s.ScanCloudLibrary(ctx, lib.ID, provider, "root", false)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 0, 0}, []int{total, added, errs}, "a second scan finds nothing new")
}
