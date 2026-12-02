package migrate

import "database/sql"

func up056(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.3.0', 300, 0, 'Find your server with "Scan local network" and sign in in two steps. Changing quality or audio track keeps your place, and videos no longer freeze near the end. Big Google TV update: posters, a subtitles/audio/quality menu and a new series page. This version installs as a new app: uninstall the old Velox and sign in again.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down056(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 300;
	`)
	return err
}
