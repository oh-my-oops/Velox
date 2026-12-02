package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/oh-my-oops/velox/pkg/theaudiodb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeMusicBrainz struct {
	coverBase  string
	artistErr  error
	artistHits []string
	albumHits  []string
}

func (f *fakeMusicBrainz) FindArtist(_ context.Context, name string) (string, error) {
	f.artistHits = append(f.artistHits, name)
	if f.artistErr != nil {
		return "", f.artistErr
	}
	return "mb-" + name, nil
}

func (f *fakeMusicBrainz) FindReleaseGroup(_ context.Context, title, artist string) (string, error) {
	f.albumHits = append(f.albumHits, artist+"/"+title)
	return "rg-" + title, nil
}

func (f *fakeMusicBrainz) CoverURL(kind, mbid string) string {
	return f.coverBase + "/" + kind + "/" + mbid
}

type fakeArtistInfo struct {
	thumbURL string
	calls    int
}

func (f *fakeArtistInfo) ArtistByMBID(context.Context, string) (*theaudiodb.Artist, error) {
	f.calls++
	return &theaudiodb.Artist{ThumbURL: f.thumbURL, Biography: "Bio"}, nil
}

func TestMusicMetadataService_LookUpLibrary(t *testing.T) {
	ctx := context.Background()
	env := newMusicTestEnv(t)

	var jpg bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/thumb.jpg", "/release-group/rg-Album":
			_, _ = w.Write(jpg.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// An album by Unknown Artist is never searched for.
	unknown, err := env.music.UpsertArtist(ctx, env.libID, model.UnknownArtist, "unknown artist", "")
	require.NoError(t, err)
	_, _, err = env.music.UpsertAlbum(ctx, &model.MusicAlbum{LibraryID: env.libID, ArtistID: &unknown, Title: "Loose"}, "dir:/m/loose|loose")
	require.NoError(t, err)

	mb := &fakeMusicBrainz{coverBase: srv.URL, artistErr: errors.New("offline")}
	info := &fakeArtistInfo{thumbURL: srv.URL + "/thumb.jpg"}
	svc := NewMusicMetadataService(env.music, repository.NewImageMetadataRepo(env.db), storage.NewImageStorage(t.TempDir()), mb, info)

	// A failed lookup isn't recorded: the next pass tries again.
	svc.LookUpLibrary(ctx, env.libID, false)
	mb.artistErr = nil
	svc.LookUpLibrary(ctx, env.libID, false)
	assert.Equal(t, []string{"Artist", "Artist"}, mb.artistHits)
	assert.Equal(t, []string{"Artist/Album"}, mb.albumHits)

	var artistMBID, artistImage, overview string
	require.NoError(t, env.db.QueryRow(
		`SELECT musicbrainz_id, image_path, overview FROM music_artists WHERE name = 'Artist'`,
	).Scan(&artistMBID, &artistImage, &overview))
	assert.Equal(t, "mb-Artist", artistMBID)
	assert.NotEmpty(t, artistImage)
	assert.Equal(t, "Bio", overview)

	album, err := env.svc.GetAlbum(ctx, env.albumID, 0)
	require.NoError(t, err)
	require.NotNil(t, album.Cover, "the cover was downloaded")

	// Everything is recorded: nothing is looked up twice.
	svc.LookUpLibrary(ctx, env.libID, false)
	assert.Len(t, mb.artistHits, 2)
	assert.Len(t, mb.albumHits, 1)
	assert.Equal(t, 1, info.calls)

	// A forced pass skips what is already filled in: the artist has its MBID,
	// photo and biography, and the album its cover.
	svc.LookUpLibrary(ctx, env.libID, true)
	assert.Len(t, mb.artistHits, 2)
	assert.Len(t, mb.albumHits, 1)
	assert.Equal(t, 1, info.calls)
}
