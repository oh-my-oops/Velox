package scanner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeAudio writes a one-second test tone with the given tags.
func makeAudio(t *testing.T, path string, codec []string, tags map[string]string, coverPNG string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))

	args := []string{"-v", "error", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=1:sample_rate=48000"}
	if coverPNG != "" {
		args = append(args, "-i", coverPNG, "-map", "0:a", "-map", "1:v", "-c:v", "copy", "-disposition:v", "attached_pic")
	}
	args = append(args, codec...)
	for k, v := range tags {
		args = append(args, "-metadata", k+"="+v)
	}
	args = append(args, path)
	out, err := exec.Command("ffmpeg", args...).CombinedOutput()
	require.NoError(t, err, string(out))
}

func makeImage(t *testing.T, path, color string) {
	t.Helper()
	out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "color=c="+color+":s=64x64",
		"-frames:v", "1", path).CombinedOutput()
	require.NoError(t, err, string(out))
}

type musicScanFixture struct {
	pipeline  *Pipeline
	music     *repository.MusicRepo
	playlists *repository.MusicPlaylistRepo
	scanJobs  *repository.ScanJobRepo
	libID     int64
}

func (f *musicScanFixture) scan(t *testing.T) *model.ScanJob {
	t.Helper()
	ctx := context.Background()
	job, err := f.pipeline.CreateJob(ctx, f.libID)
	require.NoError(t, err)
	require.NoError(t, f.pipeline.RunJob(ctx, job, false))
	stored, err := f.scanJobs.GetByID(ctx, job.ID)
	require.NoError(t, err)
	require.Equal(t, "completed", stored.Status, stored.ErrorLog)
	return job
}

func TestMusicScanner(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	root := t.TempDir()
	extraRoot := t.TempDir()
	cover := filepath.Join(t.TempDir(), "embedded.png")
	makeImage(t, cover, "red")

	flac := []string{"-c:a", "flac", "-sample_fmt", "s32", "-bits_per_raw_sample", "24"}
	makeAudio(t, filepath.Join(root, "Artist A", "Album X", "01.flac"), flac, map[string]string{
		"title": "Song One", "artist": "Artist A", "album_artist": "Artist A", "album": "Album X",
		"track": "1/2", "date": "2001-05-02", "LYRICS": "[00:00.50]Hello",
	}, cover)
	makeAudio(t, filepath.Join(root, "Artist A", "Album X", "02.mp3"), []string{"-c:a", "libmp3lame"}, map[string]string{
		"title": "Song Two", "artist": "artist  a", "album_artist": "ARTIST A", "album": "album x", "track": "2/2",
	}, "")
	// A compilation without album artist tags, grouped by its folder.
	makeAudio(t, filepath.Join(root, "Comp", "01.m4a"), []string{"-c:a", "aac"}, map[string]string{
		"title": "Hit P", "artist": "P", "album": "Hits", "track": "1",
	}, "")
	makeAudio(t, filepath.Join(root, "Comp", "02.m4a"), []string{"-c:a", "aac"}, map[string]string{
		"title": "Hit Q", "artist": "Q", "album": "Hits", "track": "2",
	}, "")
	makeImage(t, filepath.Join(root, "Comp", "Cover.JPG"), "blue")
	// No tags at all.
	makeAudio(t, filepath.Join(root, "Loose", "song.opus"), []string{"-c:a", "libopus"}, nil, "")
	// macOS metadata file on a share: must be ignored, not reported as an error.
	require.NoError(t, os.WriteFile(filepath.Join(root, "Loose", "._song.opus"), []byte("junk"), 0o644))
	// A second library root that will look unmounted later.
	makeAudio(t, filepath.Join(extraRoot, "Other", "x.mp3"), []string{"-c:a", "libmp3lame"}, map[string]string{
		"title": "Elsewhere", "artist": "Z", "album": "Far",
	}, "")

	db := openPipelineTestDB(t)
	libraryRepo := repository.NewLibraryRepo(db)
	scanJobs := repository.NewScanJobRepo(db)
	music := repository.NewMusicRepo(db)
	lib, err := libraryRepo.Create(ctx, "Music", model.LibraryTypeMusic, []string{root, extraRoot})
	require.NoError(t, err)

	pipeline := NewPipeline(db, libraryRepo, nil, nil, nil, nil, nil, scanJobs, nil, nil, nil, nil)
	pipeline.SetMusicScanner(NewMusicScanner(music, scanJobs, repository.NewImageMetadataRepo(db), storage.NewImageStorage(t.TempDir())))
	f := &musicScanFixture{pipeline: pipeline, music: music, playlists: repository.NewMusicPlaylistRepo(db), scanJobs: scanJobs, libID: lib.ID}

	job := f.scan(t)
	assert.Equal(t, 6, job.NewFiles)
	assert.Equal(t, 0, job.Errors)

	albums, err := music.ListAlbums(ctx, repository.MusicAlbumFilter{LibraryID: lib.ID, Limit: 50})
	require.NoError(t, err)
	// Names come from whichever track a worker indexed first, so compare
	// case-insensitively.
	byTitle := map[string]model.MusicAlbum{}
	for _, a := range albums {
		byTitle[strings.ToLower(a.Title)] = a
	}
	require.Len(t, byTitle, 4, "Album X, Hits, Loose, Far")

	albumX := byTitle["album x"]
	assert.Equal(t, 2, albumX.TrackCount, "case and spacing differences still group")
	assert.True(t, strings.EqualFold("Artist A", albumX.ArtistName), albumX.ArtistName)
	assert.Equal(t, 2001, albumX.Year)
	assert.NotEmpty(t, albumX.CoverPath, "embedded picture becomes the cover")

	hits := byTitle["hits"]
	assert.Equal(t, 2, hits.TrackCount)
	assert.Equal(t, model.VariousArtists, hits.ArtistName, "folder compilation goes to Various Artists")
	assert.NotEmpty(t, hits.CoverPath, "folder image becomes the cover")

	loose := byTitle["loose"]
	assert.Equal(t, model.UnknownArtist, loose.ArtistName)

	tracks, err := music.ListTracks(ctx, repository.MusicTrackFilter{AlbumID: albumX.ID, Limit: 50})
	require.NoError(t, err)
	require.Len(t, tracks, 2)
	assert.Equal(t, "Song One", tracks[0].Title)
	assert.Equal(t, "flac", tracks[0].Codec)
	assert.Equal(t, 24, tracks[0].BitDepth)
	assert.Equal(t, 48000, tracks[0].SampleRate)
	lyrics, err := music.GetTrackLyrics(ctx, tracks[0].ID)
	require.NoError(t, err)
	assert.Equal(t, "[00:00.50]Hello", lyrics.Embedded)

	// Unchanged files are skipped.
	job = f.scan(t)
	assert.Equal(t, 0, job.NewFiles)

	// A renamed file keeps its playlist entries.
	looseTracks, err := music.ListTracks(ctx, repository.MusicTrackFilter{AlbumID: loose.ID, Limit: 50})
	require.NoError(t, err)
	require.Len(t, looseTracks, 1)
	_, err = db.Exec(`INSERT INTO users (id, username, display_name, password_hash, is_admin) VALUES (1, 'u', 'u', 'x', 1)`)
	require.NoError(t, err)
	plID, err := f.playlists.Create(ctx, 1, "Mix")
	require.NoError(t, err)
	require.NoError(t, f.playlists.AppendTracks(ctx, plID, []int64{looseTracks[0].ID}))

	require.NoError(t, os.Rename(filepath.Join(root, "Loose", "song.opus"), filepath.Join(root, "Loose", "renamed.opus")))
	job = f.scan(t)
	assert.Equal(t, 1, job.NewFiles)
	items, err := f.playlists.ListItems(ctx, plID)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "renamed", items[0].Title, "untagged title follows the new file name")
	assert.NotEqual(t, looseTracks[0].ID, items[0].ID)

	// An emptied root (unmounted share) keeps its tracks.
	require.NoError(t, os.RemoveAll(filepath.Join(extraRoot, "Other")))
	f.scan(t)
	far, err := music.ListTracks(ctx, repository.MusicTrackFilter{Search: "Elsewhere", Limit: 50})
	require.NoError(t, err)
	assert.Len(t, far, 1)

	// A file deleted from a readable root goes away with its empty album.
	require.NoError(t, os.Remove(filepath.Join(root, "Artist A", "Album X", "02.mp3")))
	require.NoError(t, os.Remove(filepath.Join(root, "Artist A", "Album X", "01.flac")))
	f.scan(t)
	_, err = music.GetAlbum(ctx, albumX.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestResolveTrackNames(t *testing.T) {
	tests := []struct {
		name     string
		tags     audioTags
		path     string
		wantKey  string
		wantArt  string
		wantAlbm string
	}{
		{"album artist tag", audioTags{Artist: "A feat. B", AlbumArtist: "A", Album: "X"}, "/m/A/X/1.flac", "a|x", "A", "X"},
		{"compilation flag", audioTags{Artist: "A", Album: "Hits", Compilation: true}, "/m/Hits/1.mp3", "various artists|hits", model.VariousArtists, "Hits"},
		{"musicbrainz id wins", audioTags{Artist: "A", AlbumArtist: "A", Album: "X", AlbumMBID: "abc"}, "/m/1.flac", "mb:abc", "A", "X"},
		{"no album artist: folder", audioTags{Artist: "A", Album: "X"}, "/m/X/CD2/1.flac", "dir:/m/X|x", "A", "X"},
		{"no tags", audioTags{}, "/m/Some Album/Disc 1/track.mp3", "dir:/m/Some Album|some album", model.UnknownArtist, "Some Album"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := resolveTrackNames(tt.tags, tt.path)
			assert.Equal(t, tt.wantKey, n.AlbumKey)
			assert.Equal(t, tt.wantArt, n.AlbumArtist)
			assert.Equal(t, tt.wantAlbm, n.Album)
		})
	}
}

func TestParseAudioTags(t *testing.T) {
	tags := parseAudioTags(map[string]string{
		"track":                     "03/12",
		"disc":                      "2/2",
		"date":                      "05/02/1999",
		"musicbrainz album id":      "11111111-2222-3333-4444-555555555555/66666666-2222-3333-4444-555555555555",
		"lyrics-eng":                "plain words",
		"musicbrainz_albumartistid": "not-an-id",
		"compilation":               "1",
	})
	assert.Equal(t, 3, tags.Track)
	assert.Equal(t, 2, tags.Disc)
	assert.Equal(t, 1999, tags.Year)
	assert.Equal(t, "11111111-2222-3333-4444-555555555555", tags.AlbumMBID)
	assert.Empty(t, tags.AlbumArtistMBID)
	assert.Equal(t, "plain words", tags.Lyrics)
	assert.True(t, tags.Compilation)
}
