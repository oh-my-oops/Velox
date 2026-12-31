package migrate

import "database/sql"

// 061: Subsonic API. Subsonic clients sign in with md5(password + salt), so
// the server keeps the password itself, encrypted with a key outside the
// database (see auth.SecretBox). Favorites are per user and per item kind.
func up061(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE users ADD COLUMN subsonic_password TEXT NOT NULL DEFAULT '';
		CREATE TABLE music_favorites (
			user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			item_type  TEXT NOT NULL CHECK (item_type IN ('artist', 'album', 'track')),
			item_id    INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, item_type, item_id)
		);
	`)
	return err
}

func down061(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DROP TABLE IF EXISTS music_favorites;
		ALTER TABLE users DROP COLUMN subsonic_password;
	`)
	return err
}
