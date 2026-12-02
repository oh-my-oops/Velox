package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/oh-my-oops/velox/internal/model"
)

// unchangedFile is true, in the upsert of a track, when the file is the one
// already stored.
const unchangedFile = `file_size = excluded.file_size AND file_mtime = excluded.file_mtime`

// referenceLUFS is the loudness ReplayGain 2.0 brings every track to.
const referenceLUFS = -18

// TrackToAnalyze is a track LoudnessAnalyzer has yet to look at: one without
// ReplayGain tags that hasn't been measured.
type TrackToAnalyze struct {
	ID       int64
	AlbumID  int64
	FilePath string
	Size     int64
	Mtime    int64
}

// ListTracksToAnalyze returns up to limit tracks to analyze, album by album,
// starting after the given track.
func (r *MusicRepo) ListTracksToAnalyze(ctx context.Context, after TrackToAnalyze, limit int) ([]TrackToAnalyze, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, album_id, file_path, file_size, file_mtime FROM music_tracks
		WHERE measured_at IS NULL AND rg_track_gain IS NULL AND (album_id, id) > (?, ?)
		ORDER BY album_id, id LIMIT ?`, after.AlbumID, after.ID, limit)
	if err != nil {
		return nil, fmt.Errorf("list music tracks to analyze: %w", err)
	}
	defer rows.Close()

	var tracks []TrackToAnalyze
	for rows.Next() {
		var t TrackToAnalyze
		if err := rows.Scan(&t.ID, &t.AlbumID, &t.FilePath, &t.Size, &t.Mtime); err != nil {
			return nil, fmt.Errorf("scan music track to analyze: %w", err)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// SaveLoudness stores what analyzing a track found: its ReplayGain tags (read
// late, for tracks scanned before Velox read them) and the loudness measured
// for files without them (nil: silent, or the measurement failed). It marks the
// track as analyzed, unless the scanner saw its file change meanwhile.
func (r *MusicRepo) SaveLoudness(ctx context.Context, t TrackToAnalyze, tags model.ReplayGainTags, lufs, peak *float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE music_tracks SET
			rg_track_gain = ?, rg_track_peak = ?, rg_album_gain = ?, rg_album_peak = ?,
			measured_lufs = ?, measured_peak = ?, measured_at = CURRENT_TIMESTAMP
		WHERE id = ? AND file_size = ? AND file_mtime = ?`,
		tags.TrackGain, tags.TrackPeak, tags.AlbumGain, tags.AlbumPeak, lufs, peak,
		t.ID, t.Size, t.Mtime)
	if err != nil {
		return fmt.Errorf("save loudness of music track %d: %w", t.ID, err)
	}
	return nil
}

// RefreshAlbumLoudness recomputes the gain of one album (0: every album) from
// the loudness of its tracks, measured or implied by their gain tags.
func (r *MusicRepo) RefreshAlbumLoudness(ctx context.Context, albumID int64) error {
	// Read in full first: with one connection, an update can't run while
	// the rows are open.
	albums, err := r.albumLoudness(ctx, albumID)
	if err != nil {
		return err
	}
	for id, a := range albums {
		gain, peak := a.loudness.result()
		if sameFloat(a.gain, gain) && sameFloat(a.peak, peak) {
			continue
		}
		if _, err := r.db.ExecContext(ctx,
			`UPDATE music_albums SET measured_gain = ?, measured_peak = ? WHERE id = ?`, gain, peak, id); err != nil {
			return fmt.Errorf("update loudness of music album %d: %w", id, err)
		}
	}
	return nil
}

// storedAlbumLoudness is an album's stored gain, and the loudness of its
// tracks to compare it with.
type storedAlbumLoudness struct {
	gain, peak sql.NullFloat64
	loudness   albumLoudness
}

func (r *MusicRepo) albumLoudness(ctx context.Context, albumID int64) (map[int64]*storedAlbumLoudness, error) {
	query := `
		SELECT al.id, al.measured_gain, al.measured_peak,
		       t.duration, t.rg_track_gain, t.rg_track_peak, t.measured_lufs, t.measured_peak
		FROM music_albums al LEFT JOIN music_tracks t ON t.album_id = al.id`
	var args []any
	if albumID > 0 {
		query += " WHERE al.id = ?"
		args = append(args, albumID)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list music album loudness: %w", err)
	}
	defer rows.Close()
	albums := make(map[int64]*storedAlbumLoudness)
	for rows.Next() {
		var id int64
		var gain, peak, duration, tagGain, tagPeak, trackLUFS, trackPeak sql.NullFloat64
		if err := rows.Scan(&id, &gain, &peak, &duration, &tagGain, &tagPeak, &trackLUFS, &trackPeak); err != nil {
			return nil, fmt.Errorf("scan music album loudness: %w", err)
		}
		a := albums[id]
		if a == nil {
			a = &storedAlbumLoudness{gain: gain, peak: peak}
			albums[id] = a
		}
		a.loudness.add(duration, tagGain, tagPeak, trackLUFS, trackPeak)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list music album loudness: %w", err)
	}
	return albums, nil
}

func sameFloat(stored sql.NullFloat64, v *float64) bool {
	if v == nil {
		return !stored.Valid
	}
	return stored.Valid && stored.Float64 == *v
}

// albumLoudness adds up the loudness of an album's tracks: the mean of their
// energy, weighted by duration, so a short quiet interlude barely counts.
type albumLoudness struct {
	energy, weight float64
	peak           float64 // 0: unknown
}

func (a *albumLoudness) add(duration, tagGain, tagPeak, lufs, peak sql.NullFloat64) {
	var loudness float64
	switch {
	case tagGain.Valid:
		loudness = referenceLUFS - tagGain.Float64
	case lufs.Valid:
		loudness = lufs.Float64
	default:
		return
	}
	w := math.Max(duration.Float64, 1)
	a.energy += w * math.Pow(10, loudness/10)
	a.weight += w
	switch {
	case tagPeak.Valid:
		a.peak = math.Max(a.peak, tagPeak.Float64)
	case peak.Valid:
		a.peak = math.Max(a.peak, peak.Float64)
	}
}

// result is the album's gain in dB and peak, nil when no track is known.
func (a *albumLoudness) result() (gain, peak *float64) {
	if a.weight > 0 {
		g := round(referenceLUFS-10*math.Log10(a.energy/a.weight), 100)
		gain = &g
	}
	if a.peak > 0 {
		p := round(a.peak, 1e6)
		peak = &p
	}
	return gain, peak
}

func round(v, scale float64) float64 {
	return math.Round(v*scale) / scale
}

// replayGainColumns are the loudness columns of a track row, the last of
// musicTrackColumns.
type replayGainColumns struct {
	tagTrackGain, tagTrackPeak, tagAlbumGain, tagAlbumPeak sql.NullFloat64
	lufs, peak                                             sql.NullFloat64
	albumGain, albumPeak                                   sql.NullFloat64
}

func (c *replayGainColumns) dest() []any {
	return []any{&c.tagTrackGain, &c.tagTrackPeak, &c.tagAlbumGain, &c.tagAlbumPeak,
		&c.lufs, &c.peak, &c.albumGain, &c.albumPeak}
}

// replayGain is what a client applies: tags win over what the server
// measured, and a track missing either the track or the album values uses
// the other ones, as players do.
func (c *replayGainColumns) replayGain() *model.ReplayGain {
	trackGain, trackPeak := c.tagTrackGain, c.tagTrackPeak
	if !trackGain.Valid && c.lufs.Valid {
		trackGain = sql.NullFloat64{Float64: round(referenceLUFS-c.lufs.Float64, 100), Valid: true}
	}
	if !trackPeak.Valid {
		trackPeak = c.peak
	}
	albumGain, albumPeak := c.tagAlbumGain, c.tagAlbumPeak
	if !albumGain.Valid {
		albumGain, albumPeak = c.albumGain, c.albumPeak
	}
	switch {
	case !trackGain.Valid && !albumGain.Valid:
		return nil
	case !trackGain.Valid:
		trackGain, trackPeak = albumGain, albumPeak
	case !albumGain.Valid:
		albumGain, albumPeak = trackGain, trackPeak
	}
	return &model.ReplayGain{
		TrackGain: trackGain.Float64,
		TrackPeak: trackPeak.Float64,
		AlbumGain: albumGain.Float64,
		AlbumPeak: albumPeak.Float64,
	}
}
