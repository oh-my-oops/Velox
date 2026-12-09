package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/oh-my-oops/velox/internal/model"
)

// MusicPlaylistRepo owns music_playlists and music_playlist_tracks. Methods
// that take a userID only match playlists owned by that user, so another
// user's playlist looks exactly like a missing one (ErrNotFound).
type MusicPlaylistRepo struct {
	db DBTX
}

func NewMusicPlaylistRepo(db DBTX) *MusicPlaylistRepo {
	return &MusicPlaylistRepo{db: db}
}

func (r *MusicPlaylistRepo) WithTx(tx *sql.Tx) *MusicPlaylistRepo {
	return &MusicPlaylistRepo{db: tx}
}

// playlistTrackVisible keeps the playlist items (pt, joined to track t) that
// the playlist's owner may still see. Items from a library the owner lost stay
// in the playlist and come back if access is given back.
var playlistTrackVisible = `t.library_id IN ` +
	visibleLibraries(`(SELECT user_id FROM music_playlists WHERE id = pt.playlist_id)`)

var musicPlaylistSelect = `
	SELECT p.id, p.user_id, p.name, p.created_at, p.updated_at,
	       (SELECT COUNT(*) FROM music_playlist_tracks pt JOIN music_tracks t ON t.id = pt.track_id
	         WHERE pt.playlist_id = p.id AND ` + playlistTrackVisible + `),
	       (SELECT COALESCE(SUM(t.duration), 0)
	          FROM music_playlist_tracks pt JOIN music_tracks t ON t.id = pt.track_id
	         WHERE pt.playlist_id = p.id AND ` + playlistTrackVisible + `)
	FROM music_playlists p`

func scanMusicPlaylist(row rowScanner, p *model.MusicPlaylist) error {
	return row.Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt, &p.TrackCount, &p.Duration)
}

// List returns a user's playlists, most recently changed first.
func (r *MusicPlaylistRepo) List(ctx context.Context, userID int64) ([]model.MusicPlaylist, error) {
	rows, err := r.db.QueryContext(ctx,
		musicPlaylistSelect+" WHERE p.user_id = ? ORDER BY p.updated_at DESC, p.id DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("list music playlists: %w", err)
	}
	defer rows.Close()

	playlists := []model.MusicPlaylist{}
	for rows.Next() {
		var p model.MusicPlaylist
		if err := scanMusicPlaylist(rows, &p); err != nil {
			return nil, fmt.Errorf("scan music playlist: %w", err)
		}
		playlists = append(playlists, p)
	}
	return playlists, rows.Err()
}

func (r *MusicPlaylistRepo) Get(ctx context.Context, id, userID int64) (*model.MusicPlaylist, error) {
	p := &model.MusicPlaylist{}
	err := scanMusicPlaylist(r.db.QueryRowContext(ctx,
		musicPlaylistSelect+" WHERE p.id = ? AND p.user_id = ?", id, userID), p)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get music playlist %d: %w", id, err)
	}
	return p, nil
}

func (r *MusicPlaylistRepo) Create(ctx context.Context, userID int64, name string) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO music_playlists (user_id, name) VALUES (?, ?)`, userID, name)
	if err != nil {
		return 0, fmt.Errorf("create music playlist: %w", err)
	}
	return res.LastInsertId()
}

func (r *MusicPlaylistRepo) Rename(ctx context.Context, id, userID int64, name string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE music_playlists SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?`,
		name, id, userID)
	if err != nil {
		return fmt.Errorf("rename music playlist %d: %w", id, err)
	}
	return checkRowsAffected(res)
}

func (r *MusicPlaylistRepo) Delete(ctx context.Context, id, userID int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM music_playlists WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete music playlist %d: %w", id, err)
	}
	return checkRowsAffected(res)
}

// Touch bumps updated_at so the playlist moves to the top of the list.
func (r *MusicPlaylistRepo) Touch(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE music_playlists SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id); err != nil {
		return fmt.Errorf("touch music playlist %d: %w", id, err)
	}
	return nil
}

// CoverPaths returns up to four distinct album covers in playlist order.
func (r *MusicPlaylistRepo) CoverPaths(ctx context.Context, playlistID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT al.cover_path
		FROM music_playlist_tracks pt
		JOIN music_tracks t ON t.id = pt.track_id
		JOIN music_albums al ON al.id = t.album_id
		WHERE pt.playlist_id = ? AND al.cover_path != '' AND `+playlistTrackVisible+`
		GROUP BY al.id
		ORDER BY MIN(pt.position)
		LIMIT 4`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("list playlist %d covers: %w", playlistID, err)
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan playlist cover: %w", err)
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}

// ListItems returns the tracks of a playlist in order.
func (r *MusicPlaylistRepo) ListItems(ctx context.Context, playlistID int64) ([]model.MusicPlaylistItem, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT pt.id, "+musicTrackColumns+musicTrackFrom+`
		JOIN music_playlist_tracks pt ON pt.track_id = t.id
		WHERE pt.playlist_id = ? AND `+playlistTrackVisible+`
		ORDER BY pt.position, pt.id`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("list playlist %d items: %w", playlistID, err)
	}
	defer rows.Close()

	items := []model.MusicPlaylistItem{}
	for rows.Next() {
		var it model.MusicPlaylistItem
		if err := scanMusicTrack(rows, &it.MusicTrack, &it.ItemID); err != nil {
			return nil, fmt.Errorf("scan playlist item: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// AppendTracks adds tracks to the end of a playlist, in the given order.
func (r *MusicPlaylistRepo) AppendTracks(ctx context.Context, playlistID int64, trackIDs []int64) error {
	var next int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM music_playlist_tracks WHERE playlist_id = ?`,
		playlistID).Scan(&next); err != nil {
		return fmt.Errorf("next playlist position: %w", err)
	}
	for i, trackID := range trackIDs {
		if _, err := r.db.ExecContext(ctx,
			`INSERT INTO music_playlist_tracks (playlist_id, track_id, position) VALUES (?, ?, ?)`,
			playlistID, trackID, next+i); err != nil {
			return fmt.Errorf("append track %d to playlist %d: %w", trackID, playlistID, err)
		}
	}
	return nil
}

func (r *MusicPlaylistRepo) RemoveItem(ctx context.Context, playlistID, itemID int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM music_playlist_tracks WHERE id = ? AND playlist_id = ?`, itemID, playlistID)
	if err != nil {
		return fmt.Errorf("remove playlist item %d: %w", itemID, err)
	}
	return checkRowsAffected(res)
}

// ItemIDs returns the ids of the items the owner can see, in their current order.
func (r *MusicPlaylistRepo) ItemIDs(ctx context.Context, playlistID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pt.id FROM music_playlist_tracks pt JOIN music_tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ? AND `+playlistTrackVisible+`
		ORDER BY pt.position, pt.id`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("list playlist %d item ids: %w", playlistID, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan playlist item id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *MusicPlaylistRepo) SetItemPosition(ctx context.Context, itemID int64, position int) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE music_playlist_tracks SET position = ? WHERE id = ?`, position, itemID)
	if err != nil {
		return fmt.Errorf("set playlist item %d position: %w", itemID, err)
	}
	return checkRowsAffected(res)
}
