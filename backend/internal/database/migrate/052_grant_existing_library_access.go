package migrate

import "database/sql"

// 052: Give every user every library before library access is enforced.
//
// Until now only the folder browser checked user_library_access, and no client
// could edit it. Users only got the libraries that existed when they were
// created, yet saw all of them everywhere else. Granting everything keeps what
// each user sees today; admins can restrict users from here on.
func up052(tx *sql.Tx) error {
	_, err := tx.Exec(`
		INSERT INTO user_library_access (user_id, library_id)
		SELECT u.id, l.id FROM users u CROSS JOIN libraries l WHERE true
		ON CONFLICT (user_id, library_id) DO NOTHING
	`)
	return err
}

func down052(tx *sql.Tx) error {
	// No-op: the grants can't be told apart from the ones made before.
	return nil
}
