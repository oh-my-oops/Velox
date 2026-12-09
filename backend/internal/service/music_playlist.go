package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

// MusicPlaylistService manages user playlists. Every method takes the caller's
// user id: another user's playlist behaves as if it didn't exist.
type MusicPlaylistService struct {
	db        *sql.DB
	repo      *repository.MusicPlaylistRepo
	music     *repository.MusicRepo
	imageMeta *repository.ImageMetadataRepo
}

func NewMusicPlaylistService(db *sql.DB, repo *repository.MusicPlaylistRepo, music *repository.MusicRepo, imageMeta *repository.ImageMetadataRepo) *MusicPlaylistService {
	return &MusicPlaylistService{db: db, repo: repo, music: music, imageMeta: imageMeta}
}

func (s *MusicPlaylistService) List(ctx context.Context, userID int64) ([]model.MusicPlaylist, error) {
	playlists, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range playlists {
		if err := s.attachCovers(ctx, &playlists[i]); err != nil {
			return nil, err
		}
	}
	return playlists, nil
}

func (s *MusicPlaylistService) Get(ctx context.Context, id, userID int64) (*model.MusicPlaylistDetail, error) {
	p, err := s.owned(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if err = s.attachCovers(ctx, p); err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(ctx, id)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	plays, err := s.music.PlayCounts(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].PlayCount = plays[items[i].ID]
	}
	if err := attachMusicImages(ctx, s.imageMeta, len(items),
		func(i int) string { return items[i].CoverPath },
		func(i int, img *model.ImageResource) { items[i].Cover = img }); err != nil {
		return nil, err
	}
	return &model.MusicPlaylistDetail{MusicPlaylist: *p, Tracks: items}, nil
}

// Create makes a playlist, optionally filled with tracks.
func (s *MusicPlaylistService) Create(ctx context.Context, userID int64, name string, trackIDs []int64) (*model.MusicPlaylistDetail, error) {
	name, err := cleanPlaylistName(name)
	if err != nil {
		return nil, err
	}
	if len(trackIDs) > 0 {
		if err = s.checkTracks(ctx, userID, trackIDs); err != nil {
			return nil, err
		}
	}

	var id int64
	err = s.inTx(ctx, func(repo *repository.MusicPlaylistRepo) error {
		var createErr error
		if id, createErr = repo.Create(ctx, userID, name); createErr != nil {
			return createErr
		}
		return repo.AppendTracks(ctx, id, trackIDs)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id, userID)
}

func (s *MusicPlaylistService) Rename(ctx context.Context, id, userID int64, name string) error {
	name, err := cleanPlaylistName(name)
	if err != nil {
		return err
	}
	return mapNotFound(s.repo.Rename(ctx, id, userID, name))
}

func (s *MusicPlaylistService) Delete(ctx context.Context, id, userID int64) error {
	return mapNotFound(s.repo.Delete(ctx, id, userID))
}

// AddTracks appends tracks to the end of a playlist.
func (s *MusicPlaylistService) AddTracks(ctx context.Context, id, userID int64, trackIDs []int64) error {
	if _, err := s.owned(ctx, id, userID); err != nil {
		return err
	}
	if err := s.checkTracks(ctx, userID, trackIDs); err != nil {
		return err
	}
	return s.inTx(ctx, func(repo *repository.MusicPlaylistRepo) error {
		if err := repo.AppendTracks(ctx, id, trackIDs); err != nil {
			return err
		}
		return repo.Touch(ctx, id)
	})
}

func (s *MusicPlaylistService) RemoveItem(ctx context.Context, id, userID, itemID int64) error {
	if _, err := s.owned(ctx, id, userID); err != nil {
		return err
	}
	err := s.repo.RemoveItem(ctx, id, itemID)
	if errors.Is(err, repository.ErrNotFound) {
		return musicerr.PlaylistItemNotFound()
	}
	if err != nil {
		return err
	}
	return s.repo.Touch(ctx, id)
}

// Reorder sets the order of a playlist. itemIDs must hold every item of the
// playlist exactly once, so a client with a stale copy can't drop items.
func (s *MusicPlaylistService) Reorder(ctx context.Context, id, userID int64, itemIDs []int64) error {
	if _, err := s.owned(ctx, id, userID); err != nil {
		return err
	}
	current, err := s.repo.ItemIDs(ctx, id)
	if err != nil {
		return err
	}
	if !samePlaylistItems(current, itemIDs) {
		return musicerr.InvalidPlaylistOrder()
	}
	return s.inTx(ctx, func(repo *repository.MusicPlaylistRepo) error {
		for pos, itemID := range itemIDs {
			if err := repo.SetItemPosition(ctx, itemID, pos); err != nil {
				return err
			}
		}
		return repo.Touch(ctx, id)
	})
}

func (s *MusicPlaylistService) owned(ctx context.Context, id, userID int64) (*model.MusicPlaylist, error) {
	p, err := s.repo.Get(ctx, id, userID)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return p, nil
}

func (s *MusicPlaylistService) attachCovers(ctx context.Context, p *model.MusicPlaylist) error {
	paths, err := s.repo.CoverPaths(ctx, p.ID)
	if err != nil {
		return err
	}
	p.Covers = make([]*model.ImageResource, len(paths))
	return attachMusicImages(ctx, s.imageMeta, len(paths),
		func(i int) string { return paths[i] },
		func(i int, img *model.ImageResource) { p.Covers[i] = img })
}

// checkTracks rejects an empty list, or ids that don't exist or that userID
// may not see.
func (s *MusicPlaylistService) checkTracks(ctx context.Context, userID int64, trackIDs []int64) error {
	if len(trackIDs) == 0 {
		return musicerr.NoTracks()
	}
	unique := make(map[int64]bool, len(trackIDs))
	for _, id := range trackIDs {
		unique[id] = true
	}
	n, err := s.music.CountTracks(ctx, userID, trackIDs)
	if err != nil {
		return err
	}
	if n != len(unique) {
		return musicerr.UnknownTrack()
	}
	return nil
}

func (s *MusicPlaylistService) inTx(ctx context.Context, fn func(repo *repository.MusicPlaylistRepo) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(s.repo.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func cleanPlaylistName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n == 0 || n > 200 {
		return "", musicerr.InvalidPlaylistName()
	}
	return name, nil
}

func samePlaylistItems(current, proposed []int64) bool {
	if len(current) != len(proposed) {
		return false
	}
	want := make(map[int64]bool, len(current))
	for _, id := range current {
		want[id] = true
	}
	for _, id := range proposed {
		if !want[id] {
			return false
		}
		delete(want, id)
	}
	return true
}

func mapNotFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
