package service

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeLibraryWatcher struct {
	added   map[int64][]string
	removed []int64
}

func (f *fakeLibraryWatcher) AddLibrary(libraryID int64, paths []string) error {
	f.added[libraryID] = paths
	return nil
}

func (f *fakeLibraryWatcher) RemoveLibrary(libraryID int64) {
	f.removed = append(f.removed, libraryID)
}

// Libraries added or deleted while the server runs must be (un)watched right
// away, not after the next restart.
func TestLibraryService_KeepsWatcherInSync(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "library.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	svc := NewLibraryService(repository.NewLibraryRepo(db), repository.NewUserRepo(db), repository.NewScanJobRepo(db), nil)
	watcher := &fakeLibraryWatcher{added: map[int64][]string{}}
	svc.SetWatcher(watcher)
	ctx := context.Background()

	dir := t.TempDir()
	lib, err := svc.Create(ctx, "Music", model.LibraryTypeMusic, []string{dir})
	require.NoError(t, err)
	assert.Equal(t, []string{dir}, watcher.added[lib.ID])

	require.NoError(t, svc.Delete(ctx, lib.ID))
	assert.Equal(t, []int64{lib.ID}, watcher.removed)
}
