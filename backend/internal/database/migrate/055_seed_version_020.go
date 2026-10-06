package migrate

import "database/sql"

func up055(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.2.0', 200, 1, 'New Music section: your music library with synced lyrics, lossless playback, Audio Lab (EQ, headphone profiles, crossfade) and offline downloads. Movies and Series now share one Movies & TV tab. Forgotten passwords can be reset, and server errors show in your language.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down055(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 200;
	`)
	return err
}
