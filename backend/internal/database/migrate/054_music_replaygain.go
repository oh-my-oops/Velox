package migrate

import "database/sql"

// 054: ReplayGain. The gain tags of each file, and the loudness the server
// measured for files without them (ffmpeg ebur128). measured_at marks a file
// as analyzed, also when that failed, so it isn't tried again until it
// changes. The gain of an album, from its tracks' loudness, lives on the
// album: SQLite here has no LOG10 to compute it in a query.
func up054(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE music_tracks ADD COLUMN rg_track_gain REAL;
		ALTER TABLE music_tracks ADD COLUMN rg_track_peak REAL;
		ALTER TABLE music_tracks ADD COLUMN rg_album_gain REAL;
		ALTER TABLE music_tracks ADD COLUMN rg_album_peak REAL;
		ALTER TABLE music_tracks ADD COLUMN measured_lufs REAL;
		ALTER TABLE music_tracks ADD COLUMN measured_peak REAL;
		ALTER TABLE music_tracks ADD COLUMN measured_at DATETIME;
		ALTER TABLE music_albums ADD COLUMN measured_gain REAL;
		ALTER TABLE music_albums ADD COLUMN measured_peak REAL;
		CREATE INDEX idx_music_tracks_unanalyzed ON music_tracks(album_id, id)
			WHERE measured_at IS NULL AND rg_track_gain IS NULL;
	`)
	return err
}

func down054(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DROP INDEX IF EXISTS idx_music_tracks_unanalyzed;
		ALTER TABLE music_tracks DROP COLUMN rg_track_gain;
		ALTER TABLE music_tracks DROP COLUMN rg_track_peak;
		ALTER TABLE music_tracks DROP COLUMN rg_album_gain;
		ALTER TABLE music_tracks DROP COLUMN rg_album_peak;
		ALTER TABLE music_tracks DROP COLUMN measured_lufs;
		ALTER TABLE music_tracks DROP COLUMN measured_peak;
		ALTER TABLE music_tracks DROP COLUMN measured_at;
		ALTER TABLE music_albums DROP COLUMN measured_gain;
		ALTER TABLE music_albums DROP COLUMN measured_peak;
	`)
	return err
}
