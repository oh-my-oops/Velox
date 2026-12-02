package service

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

const (
	// DefaultMusicPageSize is the page size of music lists when the client
	// asks for none.
	DefaultMusicPageSize = 50
	MaxMusicPageSize     = 500
	// maxAlbumTracks bounds detail pages; real albums are far smaller.
	maxAlbumTracks = 5000
)

// lyricsFetcher looks up lyrics online (LRCLIB). It returns "" when the
// service has no lyrics for the track.
type lyricsFetcher interface {
	Get(ctx context.Context, artist, title, album string, duration float64) (string, error)
}

// MusicService serves music libraries: browsing, streaming, lyrics and
// headphone EQ profiles.
type MusicService struct {
	repo        *repository.MusicRepo
	imageMeta   *repository.ImageMetadataRepo
	cacheDir    string            // FLAC copies of tracks clients can't decode
	lyrics      lyricsFetcher     // nil = no online lyrics
	headphoneEQ headphoneEQSource // nil = no headphone EQ profiles
	headphones  headphoneIndex

	transcodeLocks [32]sync.Mutex // striped by cache file name
}

func NewMusicService(repo *repository.MusicRepo, imageMeta *repository.ImageMetadataRepo, cacheDir string) *MusicService {
	return &MusicService{repo: repo, imageMeta: imageMeta, cacheDir: cacheDir}
}

// SetLyricsFetcher enables online lyrics lookups.
func (s *MusicService) SetLyricsFetcher(f lyricsFetcher) {
	if isNilInterface(f) {
		s.lyrics = nil
		return
	}
	s.lyrics = f
}

// ClampMusicLimit is the page size music lists use when the client asks for
// limit: DefaultMusicPageSize for none, at most 500.
func ClampMusicLimit(limit int) int {
	switch {
	case limit <= 0:
		return DefaultMusicPageSize
	case limit > MaxMusicPageSize:
		return MaxMusicPageSize
	}
	return limit
}

// ListAlbums returns one page of the albums of f, and how many there are.
func (s *MusicService) ListAlbums(ctx context.Context, f repository.MusicAlbumFilter) ([]model.MusicAlbum, int, error) {
	f.Limit = ClampMusicLimit(f.Limit)
	albums, err := s.repo.ListAlbums(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.CountAlbumsMatching(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	return albums, total, s.attachAlbumCovers(ctx, albums)
}

// GetAlbum returns an album with its tracks, and how many times userID played
// each of them (none when userID is 0).
func (s *MusicService) GetAlbum(ctx context.Context, id, userID int64) (*model.MusicAlbumDetail, error) {
	album, err := s.repo.GetAlbum(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	tracks, err := s.repo.ListTracks(ctx, repository.MusicTrackFilter{AlbumID: id, Limit: maxAlbumTracks})
	if err != nil {
		return nil, err
	}
	if userID > 0 {
		ids := make([]int64, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		var plays map[int64]int
		plays, err = s.repo.PlayCounts(ctx, userID, ids)
		if err != nil {
			return nil, err
		}
		for i := range tracks {
			tracks[i].PlayCount = plays[tracks[i].ID]
		}
	}

	// The album and all of its tracks share one cover.
	meta, err := s.imageMeta.GetBatch(ctx, []string{album.CoverPath})
	if err != nil {
		return nil, fmt.Errorf("load image metadata: %w", err)
	}
	cover := model.BuildImageResource(album.CoverPath, "cover", meta[album.CoverPath])

	detail := &model.MusicAlbumDetail{MusicAlbum: *album, Tracks: tracks}
	detail.Cover = cover
	for i := range detail.Tracks {
		detail.Tracks[i].Cover = cover
	}
	return detail, nil
}

// ListArtists returns one page of the artists of f, and how many there are.
func (s *MusicService) ListArtists(ctx context.Context, f repository.MusicArtistFilter) ([]model.MusicArtist, int, error) {
	f.Limit = ClampMusicLimit(f.Limit)
	artists, err := s.repo.ListArtists(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.CountArtistsMatching(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	return artists, total, s.attachArtistImages(ctx, artists)
}

func (s *MusicService) GetArtist(ctx context.Context, id int64) (*model.MusicArtistDetail, error) {
	artist, err := s.repo.GetArtist(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	albums, err := s.repo.ListAlbums(ctx, repository.MusicAlbumFilter{ArtistID: id, Sort: "year", Limit: maxAlbumTracks})
	if err != nil {
		return nil, err
	}
	appearsOn, err := s.repo.ListAlbumsAppearsOn(ctx, id)
	if err != nil {
		return nil, err
	}

	detail := &model.MusicArtistDetail{MusicArtist: *artist, Albums: albums, AppearsOn: appearsOn}
	artists := []model.MusicArtist{detail.MusicArtist}
	if err := s.attachArtistImages(ctx, artists); err != nil {
		return nil, err
	}
	detail.Image = artists[0].Image
	if err := s.attachAlbumCovers(ctx, detail.Albums); err != nil {
		return nil, err
	}
	if err := s.attachAlbumCovers(ctx, detail.AppearsOn); err != nil {
		return nil, err
	}
	return detail, nil
}

// ListTracks returns one page of the tracks of f, and how many there are.
func (s *MusicService) ListTracks(ctx context.Context, f repository.MusicTrackFilter) ([]model.MusicTrack, int, error) {
	f.Limit = ClampMusicLimit(f.Limit)
	tracks, err := s.repo.ListTracks(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.CountTracksMatching(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	return tracks, total, s.attachTrackCovers(ctx, tracks)
}

func (s *MusicService) GetTrack(ctx context.Context, id int64) (*model.MusicTrack, error) {
	t, err := s.repo.GetTrack(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	tracks := []model.MusicTrack{*t}
	if err := s.attachTrackCovers(ctx, tracks); err != nil {
		return nil, err
	}
	return &tracks[0], nil
}

// RecordPlay adds a play of a track to a user's listening history.
func (s *MusicService) RecordPlay(ctx context.Context, userID, trackID int64) error {
	if _, err := s.repo.GetTrack(ctx, trackID); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	_, err := s.repo.RecordPlay(ctx, userID, trackID)
	return err
}

// ClearPlays deletes a user's listening history.
func (s *MusicService) ClearPlays(ctx context.Context, userID int64) error {
	return s.repo.ClearPlays(ctx, userID)
}

func (s *MusicService) attachAlbumCovers(ctx context.Context, albums []model.MusicAlbum) error {
	return attachMusicImages(ctx, s.imageMeta, len(albums),
		func(i int) string { return albums[i].CoverPath },
		func(i int, img *model.ImageResource) { albums[i].Cover = img })
}

func (s *MusicService) attachArtistImages(ctx context.Context, artists []model.MusicArtist) error {
	return attachMusicImages(ctx, s.imageMeta, len(artists),
		func(i int) string { return artists[i].ImagePath },
		func(i int, img *model.ImageResource) { artists[i].Image = img })
}

func (s *MusicService) attachTrackCovers(ctx context.Context, tracks []model.MusicTrack) error {
	return attachMusicImages(ctx, s.imageMeta, len(tracks),
		func(i int) string { return tracks[i].CoverPath },
		func(i int, img *model.ImageResource) { tracks[i].Cover = img })
}

// attachMusicImages builds square image resources for n items with one
// metadata query. pathOf returns an item's raw image path; set receives nil
// for items without an image.
func attachMusicImages(ctx context.Context, imageMeta *repository.ImageMetadataRepo, n int, pathOf func(int) string, set func(int, *model.ImageResource)) error {
	if n == 0 {
		return nil
	}
	paths := make([]string, n)
	for i := range n {
		paths[i] = pathOf(i)
	}
	meta, err := imageMeta.GetBatch(ctx, paths)
	if err != nil {
		return fmt.Errorf("load image metadata: %w", err)
	}
	for i, p := range paths {
		set(i, model.BuildImageResource(p, "cover", meta[p]))
	}
	return nil
}
