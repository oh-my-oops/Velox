package migrate

import "database/sql"

func up060(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.4.2', 402, 0, 'Server fix: automatic subtitle translation no longer gets stuck on a slow cloud video, and skips broken subtitle downloads. Nothing changed in the app.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down060(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 402;
	`)
	return err
}
