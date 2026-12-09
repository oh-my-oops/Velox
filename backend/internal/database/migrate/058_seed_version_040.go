package migrate

import "database/sql"

func up058(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.4.0', 400, 0, 'Google TV: Movies and Series pages, Settings with sign out (to switch server), language and update check, and the whole app in Vietnamese. Phone: the Movies & TV tab remembers your choice, and videos copied from the middle of a movie show the right time. Portrait tablets get lyrics, up next and sound on the Now Playing screen.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down058(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 400;
	`)
	return err
}
