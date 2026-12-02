package service

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type musicTestEnv struct {
	db        *sql.DB
	music     *repository.MusicRepo
	svc       *MusicService
	playlists *MusicPlaylistService
	libID     int64
	albumID   int64
}

func newMusicTestEnv(t *testing.T) *musicTestEnv {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "music.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	_, err = db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'a', 'a', 'x'), (2, 'b', 'b', 'x');
		INSERT INTO libraries (id, name, path, type) VALUES (1, 'Music', '/music', 'music');
		INSERT INTO user_library_access (user_id, library_id) VALUES (1, 1), (2, 1);`)
	require.NoError(t, err)

	music := repository.NewMusicRepo(db)
	imageMeta := repository.NewImageMetadataRepo(db)
	artist, err := music.UpsertArtist(context.Background(), 1, "Artist", "artist", "")
	require.NoError(t, err)
	albumID, _, err := music.UpsertAlbum(context.Background(), &model.MusicAlbum{LibraryID: 1, ArtistID: &artist, Title: "Album"}, "artist|album")
	require.NoError(t, err)

	return &musicTestEnv{
		db:        db,
		music:     music,
		svc:       NewMusicService(music, imageMeta, filepath.Join(t.TempDir(), "cache")),
		playlists: NewMusicPlaylistService(db, repository.NewMusicPlaylistRepo(db), music, imageMeta),
		libID:     1,
		albumID:   albumID,
	}
}

func (e *musicTestEnv) addTrack(t *testing.T, tr model.MusicTrack) int64 {
	t.Helper()
	tr.LibraryID = e.libID
	tr.AlbumID = e.albumID
	id, err := e.music.UpsertTrack(context.Background(), &tr)
	require.NoError(t, err)
	return id
}

type fakeLyrics struct {
	text  string
	err   error
	calls int
}

func (f *fakeLyrics) Get(context.Context, string, string, string, float64) (string, error) {
	f.calls++
	return f.text, f.err
}

func TestParseLyrics(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantNil   bool
		synced    bool
		wantLines []model.LyricsLine
	}{
		{name: "empty", text: "  \n", wantNil: true},
		{
			name:   "synced with tags and repeats",
			text:   "\ufeff[ar:Someone]\r\n[00:02.5]second\n[00:01.00][00:03.250]chorus\n[00:04]<00:04.10>word <00:04.50>timed",
			synced: true,
			wantLines: []model.LyricsLine{
				{Time: 1, Text: "chorus"},
				{Time: 2.5, Text: "second"},
				{Time: 3.25, Text: "chorus"},
				{Time: 4, Text: "word timed"},
			},
		},
		{
			name:      "plain keeps verse breaks, trims the edges",
			text:      "\n\nverse one\n\nverse two\n\n",
			wantLines: []model.LyricsLine{{Text: "verse one"}, {Text: ""}, {Text: "verse two"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLyrics(tt.text, "file")
			if tt.wantNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.synced, got.Synced)
			assert.Equal(t, tt.wantLines, got.Lines)
		})
	}
}

func TestMusicService_LyricsSources(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)
	dir := t.TempDir()

	// Sidecar .lrc wins over everything.
	withLRC := filepath.Join(dir, "a.flac")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.lrc"), []byte("[00:01.00]from file"), 0o644))
	idLRC := env.addTrack(t, model.MusicTrack{Title: "A", ArtistName: "Artist", FilePath: withLRC, EmbeddedLyrics: "[00:01.00]embedded"})

	// Plain embedded lyrics lose to synced online lyrics.
	idPlain := env.addTrack(t, model.MusicTrack{Title: "B", ArtistName: "Artist", FilePath: filepath.Join(dir, "b.flac"), EmbeddedLyrics: "plain words"})

	// Untagged tracks are never looked up online.
	idUnknown := env.addTrack(t, model.MusicTrack{Title: "C", ArtistName: model.UnknownArtist, FilePath: filepath.Join(dir, "c.flac")})

	fetcher := &fakeLyrics{text: "[00:02.00]from lrclib"}
	env.svc.SetLyricsFetcher(fetcher)

	l, err := env.svc.Lyrics(ctx, idLRC)
	require.NoError(t, err)
	assert.Equal(t, "file", l.Source)
	assert.Equal(t, 0, fetcher.calls)

	l, err = env.svc.Lyrics(ctx, idPlain)
	require.NoError(t, err)
	assert.Equal(t, "lrclib", l.Source)
	assert.True(t, l.Synced)

	// The lookup result is stored: no second call.
	_, err = env.svc.Lyrics(ctx, idPlain)
	require.NoError(t, err)
	assert.Equal(t, 1, fetcher.calls)

	l, err = env.svc.Lyrics(ctx, idUnknown)
	require.NoError(t, err)
	assert.Nil(t, l)
	assert.Equal(t, 1, fetcher.calls)

	_, err = env.svc.Lyrics(ctx, 9999)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestMusicService_LyricsLookupErrorIsRetried(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)
	id := env.addTrack(t, model.MusicTrack{Title: "B", ArtistName: "Artist", FilePath: "/nowhere/b.flac", EmbeddedLyrics: "plain words"})

	fetcher := &fakeLyrics{err: errors.New("offline")}
	env.svc.SetLyricsFetcher(fetcher)

	l, err := env.svc.Lyrics(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "embedded", l.Source, "falls back to plain embedded lyrics")

	fetcher.err = nil
	fetcher.text = ""
	_, err = env.svc.Lyrics(ctx, id)
	require.NoError(t, err)
	_, err = env.svc.Lyrics(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, 2, fetcher.calls, "a failed lookup is retried, an empty answer is remembered")
}

func TestMusicService_LyricsLookupErrorWithNothingElse(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)
	id := env.addTrack(t, model.MusicTrack{Title: "C", ArtistName: "Artist", FilePath: "/nowhere/c.flac"})

	fetcher := &fakeLyrics{err: errors.New("lrclib: unexpected status 503")}
	env.svc.SetLyricsFetcher(fetcher)

	_, err := env.svc.Lyrics(ctx, id)
	assert.ErrorIs(t, err, musicerr.LyricsUnavailable(), "a failed lookup is not reported as no lyrics")

	fetcher.err = nil
	fetcher.text = "[00:01.00]found"
	l, err := env.svc.Lyrics(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "lrclib", l.Source, "the next request looks up again")
}

func TestMusicService_StreamFile(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	env := newMusicTestEnv(t)

	src := filepath.Join(t.TempDir(), "song.m4a")
	out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=duration=1", "-c:a", "alac", src).CombinedOutput()
	require.NoError(t, err, string(out))
	id := env.addTrack(t, model.MusicTrack{Title: "Song", FilePath: src, Codec: "alac", SampleRate: 44100, BitDepth: 16})

	path, ct, err := env.svc.StreamFile(ctx, id, "")
	require.NoError(t, err)
	assert.Equal(t, src, path)
	assert.Equal(t, "audio/mp4", ct)

	flac, ct, err := env.svc.StreamFile(ctx, id, "flac")
	require.NoError(t, err)
	assert.Equal(t, "audio/flac", ct)
	probe, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name", "-of", "csv=p=0", flac).Output()
	require.NoError(t, err)
	assert.Equal(t, "flac", strings.TrimSpace(string(probe)))

	again, _, err := env.svc.StreamFile(ctx, id, "flac")
	require.NoError(t, err)
	assert.Equal(t, flac, again, "the copy is cached")

	_, _, err = env.svc.StreamFile(ctx, id, "mp3")
	assert.ErrorIs(t, err, musicerr.UnsupportedAudioFormat())
	_, _, err = env.svc.StreamFile(ctx, 9999, "")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestMusicService_PlayCounts(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)
	t1 := env.addTrack(t, model.MusicTrack{Title: "One", TrackNumber: 1, FilePath: "/m/1.flac"})
	t2 := env.addTrack(t, model.MusicTrack{Title: "Two", TrackNumber: 2, FilePath: "/m/2.flac"})
	_, err := env.db.Exec(`INSERT INTO music_plays (user_id, track_id, played_at) VALUES
		(1, ?, '2026-01-01 10:00:00'), (1, ?, '2026-01-02 10:00:00'), (1, ?, '2026-01-03 10:00:00'),
		(2, ?, '2026-01-04 10:00:00')`, t1, t1, t2, t1)
	require.NoError(t, err)

	plays := func(tracks []model.MusicTrack) []int {
		n := make([]int, len(tracks))
		for i, tr := range tracks {
			n[i] = tr.PlayCount
		}
		return n
	}
	album, err := env.svc.GetAlbum(ctx, env.albumID, 1)
	require.NoError(t, err)
	assert.Equal(t, []int{2, 1}, plays(album.Tracks))
	album, err = env.svc.GetAlbum(ctx, env.albumID, 2)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 0}, plays(album.Tracks), "each user sees their own plays")
	album, err = env.svc.GetAlbum(ctx, env.albumID, 0)
	require.NoError(t, err)
	assert.Equal(t, []int{0, 0}, plays(album.Tracks))

	pl, err := env.playlists.Create(ctx, 1, "Mix", []int64{t2, t1})
	require.NoError(t, err)
	pl, err = env.playlists.Get(ctx, pl.ID, 1)
	require.NoError(t, err)
	require.Len(t, pl.Tracks, 2)
	assert.Equal(t, []int{1, 2}, []int{pl.Tracks[0].PlayCount, pl.Tracks[1].PlayCount})
}

func TestMusicPlaylistService(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)
	t1 := env.addTrack(t, model.MusicTrack{Title: "One", FilePath: "/m/1.flac"})
	t2 := env.addTrack(t, model.MusicTrack{Title: "Two", FilePath: "/m/2.flac"})

	_, err := env.playlists.Create(ctx, 1, "   ", nil)
	assert.ErrorIs(t, err, musicerr.InvalidPlaylistName())
	_, err = env.playlists.Create(ctx, 1, "Mix", []int64{t1, 9999})
	assert.ErrorIs(t, err, musicerr.UnknownTrack())

	pl, err := env.playlists.Create(ctx, 1, "  Mix  ", []int64{t1, t2})
	require.NoError(t, err)
	assert.Equal(t, "Mix", pl.Name)
	require.Len(t, pl.Tracks, 2)

	_, err = env.playlists.Get(ctx, pl.ID, 2)
	assert.ErrorIs(t, err, ErrNotFound, "other users can't read it")
	assert.ErrorIs(t, env.playlists.AddTracks(ctx, pl.ID, 2, []int64{t1}), ErrNotFound)
	assert.ErrorIs(t, env.playlists.AddTracks(ctx, pl.ID, 1, nil), musicerr.NoTracks())

	require.NoError(t, env.playlists.AddTracks(ctx, pl.ID, 1, []int64{t1}))
	pl, err = env.playlists.Get(ctx, pl.ID, 1)
	require.NoError(t, err)
	require.Len(t, pl.Tracks, 3)
	ids := []int64{pl.Tracks[0].ItemID, pl.Tracks[1].ItemID, pl.Tracks[2].ItemID}

	assert.ErrorIs(t, env.playlists.Reorder(ctx, pl.ID, 1, ids[:2]), musicerr.InvalidPlaylistOrder(), "missing an item")
	assert.ErrorIs(t, env.playlists.Reorder(ctx, pl.ID, 1, []int64{ids[0], ids[0], ids[1]}), musicerr.InvalidPlaylistOrder(), "duplicate item")

	require.NoError(t, env.playlists.Reorder(ctx, pl.ID, 1, []int64{ids[2], ids[0], ids[1]}))
	pl, err = env.playlists.Get(ctx, pl.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"One", "One", "Two"}, []string{pl.Tracks[0].Title, pl.Tracks[1].Title, pl.Tracks[2].Title})
	assert.Equal(t, ids[2], pl.Tracks[0].ItemID)

	require.NoError(t, env.playlists.RemoveItem(ctx, pl.ID, 1, ids[2]))
	assert.ErrorIs(t, env.playlists.RemoveItem(ctx, pl.ID, 1, ids[2]), musicerr.PlaylistItemNotFound())

	require.NoError(t, env.playlists.Rename(ctx, pl.ID, 1, "Renamed"))
	assert.ErrorIs(t, env.playlists.Delete(ctx, pl.ID, 2), ErrNotFound)
	require.NoError(t, env.playlists.Delete(ctx, pl.ID, 1))

	list, err := env.playlists.List(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, list)
}
