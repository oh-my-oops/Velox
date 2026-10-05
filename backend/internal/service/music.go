package service

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/thawng/velox/internal/model"
	"github.com/thawng/velox/internal/repository"
)

const (
	defaultMusicPageSize = 50
	maxMusicPageSize     = 500
	// maxAlbumTracks bounds detail pages; real albums are far smaller.
	maxAlbumTracks = 5000
)

// lyricsFetcher looks up lyrics online (LRCLIB). It returns "" when the
// service has no lyrics for the track.
type lyricsFetcher interface {
	Get(ctx context.Context, artist, title, album string, duration float64) (string, error)
}

// MusicService serves music libraries: browsing, streaming and lyrics.
type MusicService struct {
	repo      *repository.MusicRepo
	imageMeta *repository.ImageMetadataRepo
	cacheDir  string        // FLAC copies of tracks clients can't decode
	lyrics    lyricsFetcher // nil = no online lyrics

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

func clampMusicLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultMusicPageSize
	case limit > maxMusicPageSize:
		return maxMusicPageSize
	}
	return limit
}

func (s *MusicService) ListAlbums(ctx context.Context, f repository.MusicAlbumFilter) ([]model.MusicAlbum, error) {
	f.Limit = clampMusicLimit(f.Limit)
	albums, err := s.repo.ListAlbums(ctx, f)
	if err != nil {
		return nil, err
	}
	return albums, s.attachAlbumCovers(ctx, albums)
}

func (s *MusicService) GetAlbum(ctx context.Context, id int64) (*model.MusicAlbumDetail, error) {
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

func (s *MusicService) ListArtists(ctx context.Context, f repository.MusicArtistFilter) ([]model.MusicArtist, error) {
	f.Limit = clampMusicLimit(f.Limit)
	artists, err := s.repo.ListArtists(ctx, f)
	if err != nil {
		return nil, err
	}
	return artists, s.attachArtistImages(ctx, artists)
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

func (s *MusicService) ListTracks(ctx context.Context, f repository.MusicTrackFilter) ([]model.MusicTrack, error) {
	f.Limit = clampMusicLimit(f.Limit)
	tracks, err := s.repo.ListTracks(ctx, f)
	if err != nil {
		return nil, err
	}
	return tracks, s.attachTrackCovers(ctx, tracks)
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
