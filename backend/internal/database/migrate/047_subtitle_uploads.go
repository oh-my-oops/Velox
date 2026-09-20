package migrate

import "database/sql"

// 047: User-uploaded subtitles.
//
// uploaded_by encodes visibility without a separate is_private column:
//   - NULL  → public subtitle (embedded, scanner-discovered, provider-downloaded).
//     Every user can see it. All pre-existing rows land here, so this
//     migration does not change any current behaviour.
//   - non-NULL → private to that user; only the owner and admins can see it.
//
// ON DELETE CASCADE drops a user's private subtitle rows with the user.
// The files on disk are removed by SubtitleService.Delete / the user-delete flow.
//
// created_at uses a constant ” default because SQLite forbids non-constant
// defaults (CURRENT_TIMESTAMP) in ALTER TABLE ADD COLUMN. New rows get an
// RFC3339 timestamp written by the application.
func up047(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE subtitles ADD COLUMN uploaded_by INTEGER REFERENCES users(id) ON DELETE CASCADE;
		ALTER TABLE subtitles ADD COLUMN created_at TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_sub_uploaded_by ON subtitles(uploaded_by);
	`)
	return err
}

func down047(tx *sql.Tx) error {
	// The index must go first: SQLite refuses to DROP COLUMN while an index
	// still references it.
	_, err := tx.Exec(`
		DROP INDEX IF EXISTS idx_sub_uploaded_by;
		ALTER TABLE subtitles DROP COLUMN uploaded_by;
		ALTER TABLE subtitles DROP COLUMN created_at;
	`)
	return err
}
