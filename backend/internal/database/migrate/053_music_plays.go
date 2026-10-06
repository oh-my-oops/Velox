package migrate

import "database/sql"

// 053: Listening history. One row per play a client reports (a track heard
// for half its length or four minutes); "recently played" and "most played"
// are read from it.
func up053(tx *sql.Tx) error {
	_, err := tx.Exec(`
		CREATE TABLE music_plays (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			track_id  INTEGER NOT NULL REFERENCES music_tracks(id) ON DELETE CASCADE,
			played_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_music_plays_user_time ON music_plays(user_id, played_at);
		CREATE INDEX idx_music_plays_user_track ON music_plays(user_id, track_id);
		CREATE INDEX idx_music_plays_track ON music_plays(track_id);
	`)
	return err
}

func down053(tx *sql.Tx) error {
	_, err := tx.Exec(`DROP TABLE IF EXISTS music_plays`)
	return err
}
