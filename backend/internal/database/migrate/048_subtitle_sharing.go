package migrate

import "database/sql"

// 048: Let an uploader publish their subtitle to everyone.
//
// Migration 047 encoded visibility entirely in uploaded_by, where non-NULL
// meant "private to that user". Sharing needs a third state, because setting
// uploaded_by back to NULL to publish would throw away who owns the row — and
// ownership is what lets that user delete it again.
//
//	uploaded_by IS NULL              → system subtitle: embedded, scanned, downloaded
//	uploaded_by = N, is_shared = 0   → private to user N
//	uploaded_by = N, is_shared = 1   → uploaded by N, visible to everyone
//
// Existing uploads default to 0, so nothing that is private today becomes
// visible because of this migration.
func up048(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE subtitles ADD COLUMN is_shared INTEGER NOT NULL DEFAULT 0;
	`)
	return err
}

func down048(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE subtitles DROP COLUMN is_shared;
	`)
	return err
}
