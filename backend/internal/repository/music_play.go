package repository

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// playRepeatWindow drops a play of the same track reported again this soon
// (a retried request, or two clients of one user).
const playRepeatWindow = "-30 seconds"

// RecordPlay adds a play of a track to a user's listening history. It returns
// false when the same play was already recorded.
func (r *MusicRepo) RecordPlay(ctx context.Context, userID, trackID int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO music_plays (user_id, track_id)
		SELECT ?, ?
		WHERE NOT EXISTS (
			SELECT 1 FROM music_plays
			WHERE user_id = ? AND track_id = ? AND played_at > datetime('now', ?))`,
		userID, trackID, userID, trackID, playRepeatWindow)
	if err != nil {
		return false, fmt.Errorf("record play of track %d: %w", trackID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("record play of track %d: %w", trackID, err)
	}
	return n > 0, nil
}

// PlayCounts returns how many times a user played each of some tracks.
// Tracks they never played are left out.
func (r *MusicRepo) PlayCounts(ctx context.Context, userID int64, trackIDs []int64) (map[int64]int, error) {
	counts := map[int64]int{}
	if len(trackIDs) == 0 {
		return counts, nil
	}
	args := make([]any, 0, len(trackIDs)+1)
	args = append(args, userID)
	for _, id := range trackIDs {
		args = append(args, id)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT track_id, COUNT(*) FROM music_plays
		WHERE user_id = ? AND track_id IN (`+strings.Repeat("?,", len(trackIDs)-1)+`?)
		GROUP BY track_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("count plays of user %d: %w", userID, err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("scan play count: %w", err)
		}
		counts[id] = n
	}
	return counts, rows.Err()
}

// ClearPlays deletes a user's listening history.
func (r *MusicRepo) ClearPlays(ctx context.Context, userID int64) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM music_plays WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("clear plays of user %d: %w", userID, err)
	}
	return nil
}

// MovePlays points the plays of one track at another, so a renamed file
// keeps its listening history before the old row is deleted.
func (r *MusicRepo) MovePlays(ctx context.Context, fromTrackID, toTrackID int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE music_plays SET track_id = ? WHERE track_id = ?`, toTrackID, fromTrackID); err != nil {
		return fmt.Errorf("move plays %d -> %d: %w", fromTrackID, toTrackID, err)
	}
	return nil
}

// parsePlayedAt reads a played_at that came through an aggregate, which the
// driver hands over as text in SQLite's CURRENT_TIMESTAMP format (UTC).
func parsePlayedAt(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse played_at %q: %w", s, err)
	}
	return t, nil
}
