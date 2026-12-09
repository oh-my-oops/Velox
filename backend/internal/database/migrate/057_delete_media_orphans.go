package migrate

import "database/sql"

// 057: Delete rows left behind by media deleted with foreign keys off.
//
// The app always runs with foreign keys on, but a manual sqlite3 session leaves
// them off, so deleting a media row there skips the cascades. The NAS had one
// such user_data row (progress on a movie removed in April).
func up057(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM user_data WHERE media_id NOT IN (SELECT id FROM media);
		DELETE FROM media_files WHERE media_id NOT IN (SELECT id FROM media);
	`)
	return err
}

func down057(tx *sql.Tx) error {
	// No-op: the deleted rows pointed at nothing.
	return nil
}
