package service

import (
	"context"
	"errors"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

// Star adds items of one kind (repository.Favorite*) to a user's favorites.
func (s *MusicService) Star(ctx context.Context, userID int64, itemType string, ids []int64) error {
	return s.repo.Star(ctx, userID, itemType, ids)
}

// Unstar removes items of one kind from a user's favorites.
func (s *MusicService) Unstar(ctx context.Context, userID int64, itemType string, ids []int64) error {
	return s.repo.Unstar(ctx, userID, itemType, ids)
}

// StarredAt returns when the user starred each of ids that is a favorite.
func (s *MusicService) StarredAt(ctx context.Context, userID int64, itemType string, ids []int64) (map[int64]time.Time, error) {
	return s.repo.StarredAt(ctx, userID, itemType, ids)
}

// Genres lists the genres of the libraries a user may see.
func (s *MusicService) Genres(ctx context.Context, userID int64) ([]model.MusicGenre, error) {
	return s.repo.Genres(ctx, userID)
}

// CoverPath returns the raw image path (local://…) of an album, artist or
// track ("" when it has none), without loading anything else.
func (s *MusicService) CoverPath(ctx context.Context, itemType string, id int64) (string, error) {
	var path string
	var err error
	switch itemType {
	case repository.FavoriteAlbum:
		var a *model.MusicAlbum
		if a, err = s.repo.GetAlbum(ctx, id); err == nil {
			path = a.CoverPath
		}
	case repository.FavoriteArtist:
		var a *model.MusicArtist
		if a, err = s.repo.GetArtist(ctx, id); err == nil {
			path = a.ImagePath
		}
	default:
		var t *model.MusicTrack
		if t, err = s.repo.GetTrack(ctx, id); err == nil {
			path = t.CoverPath
		}
	}
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrNotFound
	}
	return path, err
}
