package migrate

import "database/sql"

func up062(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.4.3', 403, 0, 'Sound for Dolby movies on devices without a Dolby decoder, the keyboard no longer covers the login fields, and a tidier number on the notification bell.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down062(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 403;
	`)
	return err
}
