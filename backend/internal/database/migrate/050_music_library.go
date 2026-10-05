package migrate

import "database/sql"

// 050: Music libraries.
//
// Music gets its own tables instead of new media_type values in media: the
// media CHECK constraint only allows 'movie'/'episode' (changing it means
// rebuilding a table half the schema points at), and the media list, continue
// watching and favorites queries don't filter by type, so tracks would leak
// into every movie view.
//
// Artists and albums belong to one library so deleting a library cascades
// cleanly. album_key / name_key are the normalized grouping keys the scanner
// upserts on.
func up050(tx *sql.Tx) error {
	_, err := tx.Exec(`
		CREATE TABLE music_artists (
			id                  INTEGER PRIMARY KEY AUTOINCREMENT,
			library_id          INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
			name                TEXT NOT NULL,
			name_key            TEXT NOT NULL,
			musicbrainz_id      TEXT NOT NULL DEFAULT '',
			image_path          TEXT NOT NULL DEFAULT '',
			overview            TEXT NOT NULL DEFAULT '',
			metadata_checked_at DATETIME,
			created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE (library_id, name_key)
		);

		CREATE TABLE music_albums (
			id                  INTEGER PRIMARY KEY AUTOINCREMENT,
			library_id          INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
			artist_id           INTEGER REFERENCES music_artists(id) ON DELETE SET NULL,
			title               TEXT NOT NULL,
			album_key           TEXT NOT NULL,
			year                INTEGER NOT NULL DEFAULT 0,
			genre               TEXT NOT NULL DEFAULT '',
			musicbrainz_id      TEXT NOT NULL DEFAULT '',
			cover_path          TEXT NOT NULL DEFAULT '',
			metadata_checked_at DATETIME,
			created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE (library_id, album_key)
		);
		CREATE INDEX idx_music_albums_artist ON music_albums(artist_id);

		CREATE TABLE music_tracks (
			id                INTEGER PRIMARY KEY AUTOINCREMENT,
			library_id        INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
			album_id          INTEGER NOT NULL REFERENCES music_albums(id) ON DELETE CASCADE,
			artist_id         INTEGER REFERENCES music_artists(id) ON DELETE SET NULL,
			title             TEXT NOT NULL,
			artist_name       TEXT NOT NULL DEFAULT '',
			track_number      INTEGER NOT NULL DEFAULT 0,
			disc_number       INTEGER NOT NULL DEFAULT 1,
			duration          REAL NOT NULL DEFAULT 0,
			year              INTEGER NOT NULL DEFAULT 0,
			genre             TEXT NOT NULL DEFAULT '',
			file_path         TEXT NOT NULL UNIQUE,
			file_size         INTEGER NOT NULL DEFAULT 0,
			file_mtime        INTEGER NOT NULL DEFAULT 0,
			container         TEXT NOT NULL DEFAULT '',
			codec             TEXT NOT NULL DEFAULT '',
			bitrate           INTEGER NOT NULL DEFAULT 0,
			sample_rate       INTEGER NOT NULL DEFAULT 0,
			bit_depth         INTEGER NOT NULL DEFAULT 0,
			channels          INTEGER NOT NULL DEFAULT 0,
			embedded_lyrics   TEXT NOT NULL DEFAULT '',
			fetched_lyrics    TEXT NOT NULL DEFAULT '',
			lyrics_fetched_at DATETIME,
			created_at        DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at        DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_music_tracks_album ON music_tracks(album_id, disc_number, track_number);
		CREATE INDEX idx_music_tracks_artist ON music_tracks(artist_id);
		CREATE INDEX idx_music_tracks_library ON music_tracks(library_id);

		CREATE TABLE music_playlists (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name       TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_music_playlists_user ON music_playlists(user_id);

		CREATE TABLE music_playlist_tracks (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			playlist_id INTEGER NOT NULL REFERENCES music_playlists(id) ON DELETE CASCADE,
			track_id    INTEGER NOT NULL REFERENCES music_tracks(id) ON DELETE CASCADE,
			position    INTEGER NOT NULL,
			added_at    DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX idx_music_playlist_tracks_playlist ON music_playlist_tracks(playlist_id, position);
		CREATE INDEX idx_music_playlist_tracks_track ON music_playlist_tracks(track_id);
	`)
	return err
}

func down050(tx *sql.Tx) error {
	_, err := tx.Exec(`
		DROP TABLE IF EXISTS music_playlist_tracks;
		DROP TABLE IF EXISTS music_playlists;
		DROP TABLE IF EXISTS music_tracks;
		DROP TABLE IF EXISTS music_albums;
		DROP TABLE IF EXISTS music_artists;
	`)
	return err
}
