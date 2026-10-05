package repository_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thawng/velox/internal/database"
	"github.com/thawng/velox/internal/model"
	"github.com/thawng/velox/internal/repository"
)

func openMusicTestDB(t *testing.T) (*sql.DB, int64) {
	t.Helper()

	db, err := database.Open(filepath.Join(t.TempDir(), "music-test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	res, err := db.Exec(`INSERT INTO libraries (name, path, type) VALUES ('Music', '/music', 'music')`)
	require.NoError(t, err)
	libID, err := res.LastInsertId()
	require.NoError(t, err)
	return db, libID
}

func addTrack(t *testing.T, repo *repository.MusicRepo, tr model.MusicTrack) int64 {
	t.Helper()
	id, err := repo.UpsertTrack(context.Background(), &tr)
	require.NoError(t, err)
	return id
}

func TestMusicRepo_UpsertsAndQueries(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)

	artistA, err := repo.UpsertArtist(ctx, libID, "Artist A", "artist a", "")
	require.NoError(t, err)
	again, err := repo.UpsertArtist(ctx, libID, "ARTIST A", "artist a", "mbid-a")
	require.NoError(t, err)
	assert.Equal(t, artistA, again, "same name key must reuse the row")

	artistB, err := repo.UpsertArtist(ctx, libID, "Artist B", "artist b", "")
	require.NoError(t, err)

	albumX, cover, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistA, Title: "Album X"}, "artist a|album x")
	require.NoError(t, err)
	assert.Empty(t, cover)
	againAlbum, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistA, Title: "Album X", Year: 2001, Genre: "Rock"}, "artist a|album x")
	require.NoError(t, err)
	assert.Equal(t, albumX, againAlbum)

	// A compilation owned by B, with one track by A.
	albumY, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistB, Title: "Comp Y", Year: 1999}, "artist b|comp y")
	require.NoError(t, err)

	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumX, ArtistID: &artistA, Title: "Second", TrackNumber: 2, DiscNumber: 1, Duration: 100, FilePath: "/music/x/2.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumX, ArtistID: &artistA, Title: "First", TrackNumber: 1, DiscNumber: 1, Duration: 50, FilePath: "/music/x/1.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumY, ArtistID: &artistA, Title: "Guest", TrackNumber: 1, DiscNumber: 1, Duration: 30, FilePath: "/music/y/1.mp3"})

	// Upserting the same path updates instead of duplicating.
	firstID := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumX, ArtistID: &artistA, Title: "First (remaster)", TrackNumber: 1, DiscNumber: 1, Duration: 50, FilePath: "/music/x/1.flac"})

	albums, err := repo.ListAlbums(ctx, repository.MusicAlbumFilter{LibraryID: libID, Limit: 50})
	require.NoError(t, err)
	require.Len(t, albums, 2)
	assert.Equal(t, "Album X", albums[0].Title)
	assert.Equal(t, 2, albums[0].TrackCount)
	assert.InDelta(t, 150, albums[0].Duration, 0.001)
	assert.Equal(t, 2001, albums[0].Year, "year is filled in while empty")
	assert.Equal(t, "Artist A", albums[0].ArtistName)

	tracks, err := repo.ListTracks(ctx, repository.MusicTrackFilter{AlbumID: albumX, Limit: 50})
	require.NoError(t, err)
	require.Len(t, tracks, 2)
	assert.Equal(t, []string{"First (remaster)", "Second"}, []string{tracks[0].Title, tracks[1].Title})
	assert.Equal(t, firstID, tracks[0].ID)

	// Artist filter matches album artist and track artist.
	byA, err := repo.ListTracks(ctx, repository.MusicTrackFilter{ArtistID: artistA, Limit: 50})
	require.NoError(t, err)
	assert.Len(t, byA, 3)

	artists, err := repo.ListArtists(ctx, repository.MusicArtistFilter{LibraryID: libID, Limit: 50})
	require.NoError(t, err)
	require.Len(t, artists, 2)
	assert.Equal(t, "Artist A", artists[0].Name, "existing artist keeps its first name")
	assert.Equal(t, "mbid-a", artists[0].MusicBrainzID)
	assert.Equal(t, 1, artists[0].AlbumCount)
	assert.Equal(t, 3, artists[0].TrackCount)

	appears, err := repo.ListAlbumsAppearsOn(ctx, artistA)
	require.NoError(t, err)
	require.Len(t, appears, 1)
	assert.Equal(t, albumY, appears[0].ID)

	search, err := repo.ListTracks(ctx, repository.MusicTrackFilter{Search: "guest", Limit: 50})
	require.NoError(t, err)
	assert.Len(t, search, 1)

	n, err := repo.CountTracks(ctx, 0, []int64{firstID, firstID, 9999})
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}

func TestMusicRepo_CompilationArtists(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)

	artist := func(name string) int64 {
		id, err := repo.UpsertArtist(ctx, libID, name, name, "")
		require.NoError(t, err)
		return id
	}
	album := func(artistID int64, title string) int64 {
		id, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistID, Title: title}, title)
		require.NoError(t, err)
		return id
	}
	solo, guest, various := artist("Solo"), artist("Solo feat. Guest"), artist(model.VariousArtists)
	singer1, singer2 := artist("Singer 1"), artist("Singer 2")
	own, hits := album(solo, "Own Album"), album(various, "Hits")
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: own, ArtistID: &solo, Title: "A", FilePath: "/music/own/1.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: own, ArtistID: &guest, Title: "B", FilePath: "/music/own/2.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: hits, ArtistID: &singer1, Title: "C", FilePath: "/music/hits/1.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: hits, ArtistID: &singer2, Title: "D", FilePath: "/music/hits/2.flac"})

	// The singers of a compilation are listed; a guest on an artist's own
	// album is reached from the album instead.
	artists, err := repo.ListArtists(ctx, repository.MusicArtistFilter{LibraryID: libID, Limit: 50})
	require.NoError(t, err)
	var names []string
	for _, a := range artists {
		names = append(names, a.Name)
	}
	assert.Equal(t, []string{"Singer 1", "Singer 2", "Solo", model.VariousArtists}, names)
	assert.Equal(t, 0, artists[0].AlbumCount)
	assert.Equal(t, 1, artists[0].TrackCount)

	lookups, err := repo.ArtistsToLookUp(ctx, libID, false)
	require.NoError(t, err)
	var ids []int64
	for _, a := range lookups {
		ids = append(ids, a.ID)
	}
	assert.Equal(t, []int64{solo, singer1, singer2}, ids, "Various Artists is not looked up")
}

func TestMusicRepo_DeleteOrphansAndMoveItems(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)
	playlists := repository.NewMusicPlaylistRepo(db)

	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'u', 'u', 'x')`)
	require.NoError(t, err)

	artist, err := repo.UpsertArtist(ctx, libID, "Solo", "solo", "")
	require.NoError(t, err)
	album, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artist, Title: "Only"}, "solo|only")
	require.NoError(t, err)
	oldID := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "Song", FilePath: "/music/old.flac"})
	newID := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "Song", FilePath: "/music/new.flac"})

	plID, err := playlists.Create(ctx, 1, "Mix")
	require.NoError(t, err)
	require.NoError(t, playlists.AppendTracks(ctx, plID, []int64{oldID}))

	require.NoError(t, repo.MovePlaylistItems(ctx, oldID, newID))
	require.NoError(t, repo.DeleteTracks(ctx, []int64{oldID}))

	items, err := playlists.ListItems(ctx, plID)
	require.NoError(t, err)
	require.Len(t, items, 1, "the renamed copy keeps the playlist entry")
	assert.Equal(t, newID, items[0].ID)

	// Nothing is orphaned while a track remains.
	albumIDs, artistIDs, err := repo.DeleteOrphans(ctx, libID)
	require.NoError(t, err)
	assert.Empty(t, albumIDs)
	assert.Empty(t, artistIDs)

	require.NoError(t, repo.DeleteTracks(ctx, []int64{newID}))
	albumIDs, artistIDs, err = repo.DeleteOrphans(ctx, libID)
	require.NoError(t, err)
	assert.Equal(t, []int64{album}, albumIDs)
	assert.Equal(t, []int64{artist}, artistIDs)
}

func TestMusicPlaylistRepo(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)
	playlists := repository.NewMusicPlaylistRepo(db)

	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'owner', 'owner', 'x'), (2, 'other', 'other', 'x')`)
	require.NoError(t, err)

	album, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, Title: "A"}, "|a")
	require.NoError(t, err)
	require.NoError(t, repo.SetAlbumCover(ctx, album, "local://album/1/cover.jpg"))
	t1 := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, Title: "One", Duration: 10, FilePath: "/m/1.flac"})
	t2 := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, Title: "Two", Duration: 20, FilePath: "/m/2.flac"})

	plID, err := playlists.Create(ctx, 1, "Mine")
	require.NoError(t, err)
	require.NoError(t, playlists.AppendTracks(ctx, plID, []int64{t1, t2}))
	require.NoError(t, playlists.AppendTracks(ctx, plID, []int64{t1}), "duplicates are allowed")

	pl, err := playlists.Get(ctx, plID, 1)
	require.NoError(t, err)
	assert.Equal(t, 3, pl.TrackCount)
	assert.InDelta(t, 40, pl.Duration, 0.001)

	_, err = playlists.Get(ctx, plID, 2)
	assert.ErrorIs(t, err, repository.ErrNotFound, "other users can't see the playlist")
	assert.ErrorIs(t, playlists.Rename(ctx, plID, 2, "hijack"), repository.ErrNotFound)
	assert.ErrorIs(t, playlists.Delete(ctx, plID, 2), repository.ErrNotFound)

	ids, err := playlists.ItemIDs(ctx, plID)
	require.NoError(t, err)
	require.Len(t, ids, 3)

	// Reverse the order.
	for pos, id := range []int64{ids[2], ids[1], ids[0]} {
		require.NoError(t, playlists.SetItemPosition(ctx, id, pos))
	}
	items, err := playlists.ListItems(ctx, plID)
	require.NoError(t, err)
	assert.Equal(t, []int64{ids[2], ids[1], ids[0]}, []int64{items[0].ItemID, items[1].ItemID, items[2].ItemID})
	assert.Equal(t, "Two", items[1].Title)

	require.NoError(t, playlists.RemoveItem(ctx, plID, ids[1]))
	assert.ErrorIs(t, playlists.RemoveItem(ctx, plID, ids[1]), repository.ErrNotFound)

	covers, err := playlists.CoverPaths(ctx, plID)
	require.NoError(t, err)
	assert.Equal(t, []string{"local://album/1/cover.jpg"}, covers)

	list, err := playlists.List(ctx, 1)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, 2, list[0].TrackCount)

	require.NoError(t, playlists.Delete(ctx, plID, 1))
	list, err = playlists.List(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, list)
}

// Each count matches what its list returns for the same filter, whatever the
// filter's limit and offset.
func TestMusicRepo_CountsMatchLists(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)

	// User 1 may see the library, user 2 may not.
	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x')`)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO user_library_access (user_id, library_id) VALUES (1, ?)`, libID)
	require.NoError(t, err)

	artistA, err := repo.UpsertArtist(ctx, libID, "Artist A", "artist a", "")
	require.NoError(t, err)
	artistB, err := repo.UpsertArtist(ctx, libID, "Artist B", "artist b", "")
	require.NoError(t, err)
	albumX, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistA, Title: "Album X"}, "artist a|album x")
	require.NoError(t, err)
	albumY, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artistB, Title: "Album Y"}, "artist b|album y")
	require.NoError(t, err)
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumX, ArtistID: &artistA, Title: "One", FilePath: "/music/x/1.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumX, ArtistID: &artistA, Title: "Two", FilePath: "/music/x/2.flac"})
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumY, ArtistID: &artistA, Title: "Guest", FilePath: "/music/y/1.flac"})

	t.Run("albums", func(t *testing.T) {
		tests := []struct {
			name string
			f    repository.MusicAlbumFilter
			want int
		}{
			{"all", repository.MusicAlbumFilter{}, 2},
			{"artist", repository.MusicAlbumFilter{ArtistID: artistB}, 1},
			{"search artist name", repository.MusicAlbumFilter{Search: "Artist B"}, 1},
			{"visible library", repository.MusicAlbumFilter{AccessUserID: 1}, 2},
			{"hidden library", repository.MusicAlbumFilter{AccessUserID: 2}, 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.f.Limit = 500
				albums, err := repo.ListAlbums(ctx, tt.f)
				require.NoError(t, err)
				tt.f.Limit, tt.f.Offset = 1, 1
				n, err := repo.CountAlbumsMatching(ctx, tt.f)
				require.NoError(t, err)
				assert.Len(t, albums, tt.want)
				assert.Equal(t, tt.want, n)
			})
		}
	})

	t.Run("artists", func(t *testing.T) {
		tests := []struct {
			name string
			f    repository.MusicArtistFilter
			want int
		}{
			{"all", repository.MusicArtistFilter{}, 2},
			{"library", repository.MusicArtistFilter{LibraryID: libID}, 2},
			{"search", repository.MusicArtistFilter{Search: "B"}, 1},
			{"hidden library", repository.MusicArtistFilter{AccessUserID: 2}, 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.f.Limit = 500
				artists, err := repo.ListArtists(ctx, tt.f)
				require.NoError(t, err)
				tt.f.Limit, tt.f.Offset = 1, 1
				n, err := repo.CountArtistsMatching(ctx, tt.f)
				require.NoError(t, err)
				assert.Len(t, artists, tt.want)
				assert.Equal(t, tt.want, n)
			})
		}
	})

	t.Run("tracks", func(t *testing.T) {
		tests := []struct {
			name string
			f    repository.MusicTrackFilter
			want int
		}{
			{"all", repository.MusicTrackFilter{}, 3},
			{"album", repository.MusicTrackFilter{AlbumID: albumX}, 2},
			{"album artist", repository.MusicTrackFilter{ArtistID: artistB}, 1},
			{"search album title", repository.MusicTrackFilter{Search: "Album Y"}, 1},
			{"hidden library", repository.MusicTrackFilter{AccessUserID: 2}, 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.f.Limit = 500
				tracks, err := repo.ListTracks(ctx, tt.f)
				require.NoError(t, err)
				tt.f.Limit, tt.f.Offset = 1, 1
				n, err := repo.CountTracksMatching(ctx, tt.f)
				require.NoError(t, err)
				assert.Len(t, tracks, tt.want)
				assert.Equal(t, tt.want, n)
			})
		}
	})
}
