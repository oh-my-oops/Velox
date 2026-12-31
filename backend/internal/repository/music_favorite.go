package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
)

// Kinds of music_favorites rows.
const (
	FavoriteArtist = "artist"
	FavoriteAlbum  = "album"
	FavoriteTrack  = "track"
)

// Star adds items of one kind to a user's favorites; ones already there keep
// their date.
func (r *MusicRepo) Star(ctx context.Context, userID int64, itemType string, ids []int64) error {
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx,
			`INSERT OR IGNORE INTO music_favorites (user_id, item_type, item_id) VALUES (?, ?, ?)`,
			userID, itemType, id); err != nil {
			return fmt.Errorf("star %s %d: %w", itemType, id, err)
		}
	}
	return nil
}

// Unstar removes items of one kind from a user's favorites.
func (r *MusicRepo) Unstar(ctx context.Context, userID int64, itemType string, ids []int64) error {
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx,
			`DELETE FROM music_favorites WHERE user_id = ? AND item_type = ? AND item_id = ?`,
			userID, itemType, id); err != nil {
			return fmt.Errorf("unstar %s %d: %w", itemType, id, err)
		}
	}
	return nil
}

// StarredAt returns when the user starred each of ids that is a favorite.
func (r *MusicRepo) StarredAt(ctx context.Context, userID int64, itemType string, ids []int64) (map[int64]time.Time, error) {
	starred := make(map[int64]time.Time)
	if len(ids) == 0 {
		return starred, nil
	}
	args := []any{userID, itemType}
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT item_id, created_at FROM music_favorites
		WHERE user_id = ? AND item_type = ? AND item_id IN (?`+strings.Repeat(",?", len(ids)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("list starred %ss: %w", itemType, err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, fmt.Errorf("scan starred %s: %w", itemType, err)
		}
		starred[id] = at
	}
	return starred, rows.Err()
}

// Genres lists the track genres of the libraries a user may see, with how
// many tracks and albums each has.
func (r *MusicRepo) Genres(ctx context.Context, accessUserID int64) ([]model.MusicGenre, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT t.genre, COUNT(*), COUNT(DISTINCT t.album_id)
		FROM music_tracks t
		WHERE t.genre != '' AND t.library_id IN `+visibleLibraries("?")+`
		GROUP BY t.genre COLLATE NOCASE ORDER BY t.genre COLLATE NOCASE`, accessUserID)
	if err != nil {
		return nil, fmt.Errorf("list music genres: %w", err)
	}
	defer rows.Close()
	genres := []model.MusicGenre{}
	for rows.Next() {
		var g model.MusicGenre
		if err := rows.Scan(&g.Name, &g.TrackCount, &g.AlbumCount); err != nil {
			return nil, fmt.Errorf("scan music genre: %w", err)
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}
