package migrate

import "database/sql"

func up059(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.4.1', 401, 0, 'Server fix: automatic subtitle translation works again for movies with Blu-ray picture subtitles or .ass subtitle files. The app only gets a clearer message when a picture subtitle is picked for translation.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down059(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 401;
	`)
	return err
}
