package migrate

import "database/sql"

// 051: Point user_preferences.last_live_channel_id at live_channels.
//
// 042 made it reference livetv_channels, a table that never existed, so with
// foreign keys on every write to user_preferences failed with "no such table".
// SQLite can't change a column's reference in place, so the column is dropped
// and added again. Nothing is lost: since no write could succeed, the column
// can only hold NULLs.
func up051(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE user_preferences DROP COLUMN last_live_channel_id;
		ALTER TABLE user_preferences ADD COLUMN last_live_channel_id INTEGER REFERENCES live_channels(id) ON DELETE SET NULL;
	`)
	return err
}

func down051(tx *sql.Tx) error {
	// No-op: going back would restore the broken reference; down042 drops the
	// column anyway.
	return nil
}
