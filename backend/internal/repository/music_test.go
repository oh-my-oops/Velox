package repository_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	// An admin sees every library, so the playlist shows all its tracks.
	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash, is_admin) VALUES (1, 'u', 'u', 'x', 1)`)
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

	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash, is_admin) VALUES (1, 'owner', 'owner', 'x', 1), (2, 'other', 'other', 'x', 1)`)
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
	addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumY, ArtistID: &artistA, ArtistName: "Artist A", Title: "Guest", FilePath: "/music/y/1.flac"})

	t.Run("albums", func(t *testing.T) {
		tests := []struct {
			name string
			f    repository.MusicAlbumFilter
			want int
		}{
			{"all", repository.MusicAlbumFilter{}, 2},
			{"artist", repository.MusicAlbumFilter{ArtistID: artistB}, 1},
			{"search artist name", repository.MusicAlbumFilter{Search: "Artist B"}, 1},
			{"search title and artist", repository.MusicAlbumFilter{Search: "Album Y Artist B"}, 1},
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
			{"search needs every word", repository.MusicArtistFilter{Search: "Guest Artist B"}, 0},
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
			{"search title and artist", repository.MusicTrackFilter{Search: "guest Artist A"}, 1},
			{"search with separators", repository.MusicTrackFilter{Search: "Guest - Artist A, Album Y"}, 1},
			{"search needs every word", repository.MusicTrackFilter{Search: "Guest Nobody"}, 0},
			{"search punctuation only", repository.MusicTrackFilter{Search: "!!!"}, 0},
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

func TestMusicRepo_QualityFilter(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)

	artist, err := repo.UpsertArtist(ctx, libID, "Artist", "artist", "")
	require.NoError(t, err)
	album := func(title string) int64 {
		id, _, upsertErr := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artist, Title: title}, title)
		require.NoError(t, upsertErr)
		return id
	}
	cd, hires, lossy := album("CD"), album("Hi-Res"), album("Lossy")
	track := func(albumID int64, path, codec string, bitDepth, sampleRate int) {
		addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: albumID, ArtistID: &artist, Title: path,
			FilePath: path, Codec: codec, BitDepth: bitDepth, SampleRate: sampleRate})
	}
	track(cd, "/m/cd.flac", "flac", 16, 44100)
	track(cd, "/m/cd.m4a", "alac", 16, 44100)
	track(cd, "/m/cd.wav", "pcm_s16le", 16, 44100)
	track(hires, "/m/hr.flac", "flac", 24, 96000)
	track(hires, "/m/hr.wav", "pcm_s24le", 24, 48000)
	track(hires, "/m/hr.dsf", "dsd_lsbf_planar", 0, 352800)
	track(hires, "/m/hr-lossy.opus", "opus", 0, 96000)
	track(lossy, "/m/lossy.mp3", "mp3", 0, 44100)

	tests := []struct {
		quality      string
		tracks       int
		albumsListed []string
	}{
		{"", 8, []string{"CD", "Hi-Res", "Lossy"}},
		{"lossless", 6, []string{"CD", "Hi-Res"}},
		{"hires", 3, []string{"Hi-Res"}},
	}
	// The filter picks albums; their cards still count every track.
	hiresAlbums, err := repo.ListAlbums(ctx, repository.MusicAlbumFilter{Quality: "hires", Limit: 50})
	require.NoError(t, err)
	require.Len(t, hiresAlbums, 1)
	assert.Equal(t, 4, hiresAlbums[0].TrackCount)

	// An album's quality is the best of its tracks'.
	all, err := repo.ListAlbums(ctx, repository.MusicAlbumFilter{Limit: 50})
	require.NoError(t, err)
	quality := map[string]string{}
	for _, a := range all {
		quality[a.Title] = a.Quality
	}
	assert.Equal(t, map[string]string{"CD": "lossless", "Hi-Res": "hires", "Lossy": ""}, quality)

	for _, tt := range tests {
		t.Run("quality="+tt.quality, func(t *testing.T) {
			tracks, err := repo.ListTracks(ctx, repository.MusicTrackFilter{Quality: tt.quality, Limit: 50})
			require.NoError(t, err)
			assert.Len(t, tracks, tt.tracks)
			n, err := repo.CountTracksMatching(ctx, repository.MusicTrackFilter{Quality: tt.quality})
			require.NoError(t, err)
			assert.Equal(t, tt.tracks, n)

			albums, err := repo.ListAlbums(ctx, repository.MusicAlbumFilter{Quality: tt.quality, Limit: 50})
			require.NoError(t, err)
			var titles []string
			for _, a := range albums {
				titles = append(titles, a.Title)
			}
			assert.Equal(t, tt.albumsListed, titles)
			n, err = repo.CountAlbumsMatching(ctx, repository.MusicAlbumFilter{Quality: tt.quality})
			require.NoError(t, err)
			assert.Equal(t, len(tt.albumsListed), n)
		})
	}
}

func TestMusicRepo_Plays(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)
	_, err := db.Exec(`INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x')`)
	require.NoError(t, err)

	artist, err := repo.UpsertArtist(ctx, libID, "Artist", "artist", "")
	require.NoError(t, err)
	album, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artist, Title: "Album"}, "artist|album")
	require.NoError(t, err)
	one := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "One", FilePath: "/m/1.flac"})
	two := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "Two", FilePath: "/m/2.flac"})
	never := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "Never", FilePath: "/m/3.flac"})

	added, err := repo.RecordPlay(ctx, 1, one)
	require.NoError(t, err)
	assert.True(t, added)
	added, err = repo.RecordPlay(ctx, 1, one)
	require.NoError(t, err)
	assert.False(t, added, "the same play reported again right away counts once")

	// Older plays: One three times in all, Two once but most recently.
	_, err = db.Exec(`INSERT INTO music_plays (user_id, track_id, played_at) VALUES
		(1, ?, '2026-01-01 10:00:00'), (1, ?, '2026-01-02 10:00:00'), (2, ?, '2026-01-03 10:00:00')`, one, one, two)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO music_plays (user_id, track_id, played_at) VALUES (1, ?, datetime('now', '+1 minute'))`, two)
	require.NoError(t, err)

	list := func(sort string) []model.MusicTrack {
		t.Helper()
		tracks, listErr := repo.ListTracks(ctx, repository.MusicTrackFilter{PlayedBy: 1, Sort: sort, Limit: 50})
		require.NoError(t, listErr)
		return tracks
	}
	recent := list("recent")
	require.Len(t, recent, 2, "only played tracks")
	assert.Equal(t, []string{"Two", "One"}, []string{recent[0].Title, recent[1].Title})
	require.NotNil(t, recent[1].LastPlayedAt)
	assert.WithinDuration(t, time.Now(), *recent[1].LastPlayedAt, time.Minute)

	most := list("most_played")
	assert.Equal(t, []string{"One", "Two"}, []string{most[0].Title, most[1].Title})
	assert.Equal(t, 3, most[0].PlayCount)
	assert.Equal(t, 1, most[1].PlayCount, "user 2's play is not counted")
	n, err := repo.CountTracksMatching(ctx, repository.MusicTrackFilter{PlayedBy: 1, Sort: "recent"})
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.WithinDuration(t, time.Now(), most[0].CreatedAt, time.Minute, "tracks tell when they were added")

	counts, err := repo.PlayCounts(ctx, 1, []int64{one, two, never})
	require.NoError(t, err)
	assert.Equal(t, map[int64]int{one: 3, two: 1}, counts, "never played: left out; user 2's play: not counted")
	counts, err = repo.PlayCounts(ctx, 1, nil)
	require.NoError(t, err)
	assert.Empty(t, counts)

	// A renamed file keeps its plays.
	three := addTrack(t, repo, model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: "One", FilePath: "/m/one.flac"})
	require.NoError(t, repo.MovePlays(ctx, one, three))
	require.NoError(t, repo.DeleteTracks(ctx, []int64{one}))
	most = list("most_played")
	assert.Equal(t, three, most[0].ID)
	assert.Equal(t, 3, most[0].PlayCount)

	require.NoError(t, repo.ClearPlays(ctx, 1))
	assert.Empty(t, list("recent"))
	n, err = repo.CountTracksMatching(ctx, repository.MusicTrackFilter{PlayedBy: 2, Sort: "recent"})
	require.NoError(t, err)
	assert.Equal(t, 1, n, "other users keep their history")
}

func TestMusicRepo_Loudness(t *testing.T) {
	ctx := context.Background()
	db, libID := openMusicTestDB(t)
	repo := repository.NewMusicRepo(db)
	f := func(v float64) *float64 { return &v }

	artist, err := repo.UpsertArtist(ctx, libID, "A", "a", "")
	require.NoError(t, err)
	albumX, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artist, Title: "X"}, "a|x")
	require.NoError(t, err)
	albumY, _, err := repo.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: libID, ArtistID: &artist, Title: "Y"}, "a|y")
	require.NoError(t, err)
	track := func(album int64, path string, tags model.ReplayGainTags) model.MusicTrack {
		return model.MusicTrack{LibraryID: libID, AlbumID: album, ArtistID: &artist, Title: path, DiscNumber: 1,
			Duration: 100, FilePath: path, FileSize: 10, FileMtime: 1, ReplayGainTags: tags}
	}
	addTrack(t, repo, track(albumX, "/x/1.flac", model.ReplayGainTags{TrackGain: f(-5), TrackPeak: f(0.9)}))
	addTrack(t, repo, track(albumX, "/x/2.flac", model.ReplayGainTags{}))
	addTrack(t, repo, track(albumY, "/y/1.flac", model.ReplayGainTags{AlbumGain: f(-4), AlbumPeak: f(1)}))
	addTrack(t, repo, track(albumY, "/y/2.flac", model.ReplayGainTags{}))

	// Tracks without a track gain tag are listed, album by album, and paged.
	todo, err := repo.ListTracksToAnalyze(ctx, repository.TrackToAnalyze{}, 2)
	require.NoError(t, err)
	require.Len(t, todo, 2)
	assert.Equal(t, []string{"/x/2.flac", "/y/1.flac"}, []string{todo[0].FilePath, todo[1].FilePath})
	rest, err := repo.ListTracksToAnalyze(ctx, todo[1], 2)
	require.NoError(t, err)
	require.Len(t, rest, 1)
	assert.Equal(t, "/y/2.flac", rest[0].FilePath)

	// A file the scanner saw change meanwhile keeps waiting.
	changed := todo[0]
	changed.Size = 11
	require.NoError(t, repo.SaveLoudness(ctx, changed, model.ReplayGainTags{}, f(-23), f(0.5)))
	again, err := repo.ListTracksToAnalyze(ctx, repository.TrackToAnalyze{}, 10)
	require.NoError(t, err)
	assert.Len(t, again, 3)

	// /x/2 measures -23 LUFS: +5 dB. Album X: -13 LUFS (what -5 dB implies)
	// and -23, averaged by energy: -15.6 LUFS, so -2.4 dB.
	require.NoError(t, repo.SaveLoudness(ctx, todo[0], model.ReplayGainTags{}, f(-23), f(0.5)))
	require.NoError(t, repo.SaveLoudness(ctx, rest[0], model.ReplayGainTags{}, nil, nil))
	require.NoError(t, repo.RefreshAlbumLoudness(ctx, 0))

	tracks, err := repo.ListTracks(ctx, repository.MusicTrackFilter{LibraryID: libID, Sort: "title", Limit: 10})
	require.NoError(t, err)
	rg := map[string]*model.ReplayGain{}
	for _, tr := range tracks {
		rg[tr.FilePath] = tr.ReplayGain
	}
	require.NotNil(t, rg["/x/2.flac"])
	assert.Equal(t, model.ReplayGain{TrackGain: 5, TrackPeak: 0.5, AlbumGain: -2.4, AlbumPeak: 0.9}, *rg["/x/2.flac"])
	assert.Equal(t, model.ReplayGain{TrackGain: -5, TrackPeak: 0.9, AlbumGain: -2.4, AlbumPeak: 0.9}, *rg["/x/1.flac"])
	// Only an album tag: the track plays at it.
	assert.Equal(t, model.ReplayGain{TrackGain: -4, TrackPeak: 1, AlbumGain: -4, AlbumPeak: 1}, *rg["/y/1.flac"])
	assert.Nil(t, rg["/y/2.flac"], "silent, in an album nothing was measured in")
}
