package migrate

import "database/sql"

func up049(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO app_versions (platform, version_name, version_code, is_mandatory, release_notes)
		VALUES ('android', '0.1.9', 109, 0, 'Upload your own subtitles (.srt/.vtt) on web + Android, private or shared with everyone. Search subtitles by title. Android Sign Out button now works. New desktop apps for macOS, Linux and Windows.')
		ON CONFLICT DO NOTHING;
	`)
	return err
}

func down049(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DELETE FROM app_versions WHERE platform = 'android' AND version_code = 109;
	`)
	return err
}
