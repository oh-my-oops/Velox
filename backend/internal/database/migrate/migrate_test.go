package migrate

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func testMigrations() []Migration {
	return []Migration{
		{
			Version: 1,
			Name:    "create_users",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`)
				return err
			},
			Down: func(tx *sql.Tx) error {
				_, err := tx.Exec(`DROP TABLE users`)
				return err
			},
		},
		{
			Version: 2,
			Name:    "add_email",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`ALTER TABLE users ADD COLUMN email TEXT DEFAULT ''`)
				return err
			},
			Down: func(tx *sql.Tx) error {
				// SQLite doesn't support DROP COLUMN before 3.35.0, recreate table
				_, err := tx.Exec(`
					CREATE TABLE users_new (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
					INSERT INTO users_new SELECT id, name FROM users;
					DROP TABLE users;
					ALTER TABLE users_new RENAME TO users;
				`)
				return err
			},
		},
		{
			Version: 3,
			Name:    "create_posts",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER, title TEXT)`)
				return err
			},
			Down: func(tx *sql.Tx) error {
				_, err := tx.Exec(`DROP TABLE posts`)
				return err
			},
		},
	}
}

func TestUp_FreshDB(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, testMigrations())

	if err := runner.Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	// Verify all 3 migrations applied
	applied, err := runner.Applied()
	if err != nil {
		t.Fatalf("Applied() error: %v", err)
	}
	if len(applied) != 3 {
		t.Errorf("expected 3 applied, got %d", len(applied))
	}

	// Verify tables exist
	for _, table := range []string{"users", "posts"} {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %s not found: %v", table, err)
		}
	}

	// Verify email column exists on users
	_, err = db.Exec("INSERT INTO users (name, email) VALUES ('test', 'test@test.com')")
	if err != nil {
		t.Errorf("email column missing: %v", err)
	}
}

func TestUp_Idempotent(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, testMigrations())

	if err := runner.Up(); err != nil {
		t.Fatalf("first Up() error: %v", err)
	}

	// Running Up() again should be a no-op
	if err := runner.Up(); err != nil {
		t.Fatalf("second Up() error: %v", err)
	}

	applied, _ := runner.Applied()
	if len(applied) != 3 {
		t.Errorf("expected 3 applied after double-up, got %d", len(applied))
	}
}

func TestUp_Incremental(t *testing.T) {
	db := openTestDB(t)

	// Apply only first 2 migrations
	runner := New(db, testMigrations()[:2])
	if err := runner.Up(); err != nil {
		t.Fatalf("Up(2) error: %v", err)
	}

	applied, _ := runner.Applied()
	if len(applied) != 2 {
		t.Errorf("expected 2 applied, got %d", len(applied))
	}

	// Now apply all 3
	runner = New(db, testMigrations())
	if err := runner.Up(); err != nil {
		t.Fatalf("Up(3) error: %v", err)
	}

	applied, _ = runner.Applied()
	if len(applied) != 3 {
		t.Errorf("expected 3 applied, got %d", len(applied))
	}
}

func TestRollback(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, testMigrations())

	if err := runner.Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	// Rollback last migration (posts table)
	if err := runner.Rollback(); err != nil {
		t.Fatalf("Rollback() error: %v", err)
	}

	applied, _ := runner.Applied()
	if len(applied) != 2 {
		t.Errorf("expected 2 applied after rollback, got %d", len(applied))
	}

	// posts table should be gone
	var name string
	err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='posts'").Scan(&name)
	if err == nil {
		t.Error("posts table still exists after rollback")
	}

	// users table should still exist
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='users'").Scan(&name)
	if err != nil {
		t.Error("users table was dropped by rollback")
	}
}

func TestRollback_Empty(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, testMigrations())

	// Rollback on empty DB should not error
	if err := runner.Rollback(); err != nil {
		t.Fatalf("Rollback() on empty: %v", err)
	}
}

func TestStatus(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, testMigrations())

	// Apply first 2
	partial := New(db, testMigrations()[:2])
	if err := partial.Up(); err != nil {
		t.Fatalf("Up(2) error: %v", err)
	}

	statuses, err := runner.Status()
	if err != nil {
		t.Fatalf("Status() error: %v", err)
	}

	if len(statuses) != 3 {
		t.Fatalf("expected 3 statuses, got %d", len(statuses))
	}

	if !statuses[0].Applied || !statuses[1].Applied {
		t.Error("first 2 migrations should be applied")
	}
	if statuses[2].Applied {
		t.Error("third migration should be pending")
	}
}

func TestUp_TransactionRollbackOnError(t *testing.T) {
	db := openTestDB(t)

	badMigrations := []Migration{
		testMigrations()[0], // good
		{
			Version: 2,
			Name:    "bad_migration",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec("THIS IS NOT VALID SQL")
				return err
			},
			Down: func(tx *sql.Tx) error { return nil },
		},
	}

	runner := New(db, badMigrations)
	err := runner.Up()
	if err == nil {
		t.Fatal("expected error from bad migration")
	}

	// First migration should be applied, second should not
	applied, _ := runner.Applied()
	if !applied[1] {
		t.Error("migration 1 should be applied")
	}
	if applied[2] {
		t.Error("migration 2 should NOT be applied (it failed)")
	}
}

func TestMigrationOrder(t *testing.T) {
	db := openTestDB(t)

	// Provide migrations out of order
	unordered := []Migration{
		testMigrations()[2], // version 3
		testMigrations()[0], // version 1
		testMigrations()[1], // version 2
	}

	runner := New(db, unordered)
	if err := runner.Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	// Should still apply in order 1, 2, 3
	statuses, _ := runner.Status()
	for i, s := range statuses {
		if s.Version != i+1 {
			t.Errorf("status[%d] version = %d, want %d", i, s.Version, i+1)
		}
	}
}

// ── Migration 021 idempotency ──────────────────────────────────────────────────
// These three tests lock in the three DB states that up021 must handle without
// error: fresh tables (columns missing), fully-patched tables (columns already
// present), and partially-patched tables (some columns present, some missing).

// minimalMediaSchema is the DDL for the media/series tables as they exist after
// migration 020, i.e. without the columns that 021 adds.
func setupMediaSeriesTables(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS media (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL DEFAULT ''
		);
		CREATE TABLE IF NOT EXISTS series (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL DEFAULT ''
		);
	`)
	if err != nil {
		t.Fatalf("setup tables: %v", err)
	}
}

func hasColumn(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("PRAGMA table_info(%s): %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info: %v", err)
		}
		if name == column {
			return true
		}
	}
	return false
}

// TestUp021_ColumnsAbsent: fresh tables with none of the 021 columns.
// up021 must add all three columns without error.
func TestUp021_ColumnsAbsent(t *testing.T) {
	db := openTestDB(t)
	setupMediaSeriesTables(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := up021(tx); err != nil {
		tx.Rollback()
		t.Fatalf("up021 with no existing columns: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "tagline"},
		{"media", "metadata_locked"},
		{"series", "metadata_locked"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s missing after up021", tc.table, tc.col)
		}
	}
}

// TestUp021_ColumnsPresent: tables already have all three columns (manually patched).
// up021 must be a no-op — no error, columns still present.
func TestUp021_ColumnsPresent(t *testing.T) {
	db := openTestDB(t)
	setupMediaSeriesTables(t, db)

	// Simulate manual patch
	_, err := db.Exec(`
		ALTER TABLE media ADD COLUMN tagline TEXT NOT NULL DEFAULT '';
		ALTER TABLE media ADD COLUMN metadata_locked INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE series ADD COLUMN metadata_locked INTEGER NOT NULL DEFAULT 0;
	`)
	if err != nil {
		t.Fatalf("manual column add: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := up021(tx); err != nil {
		tx.Rollback()
		t.Fatalf("up021 with all columns already present: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "tagline"},
		{"media", "metadata_locked"},
		{"series", "metadata_locked"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s unexpectedly dropped", tc.table, tc.col)
		}
	}
}

// TestUp021_ColumnsPartial: only some columns present (partial manual patch).
// up021 must add only the missing ones without error.
func TestUp021_ColumnsPartial(t *testing.T) {
	db := openTestDB(t)
	setupMediaSeriesTables(t, db)

	// Add tagline manually but leave the two metadata_locked columns absent.
	if _, err := db.Exec(`ALTER TABLE media ADD COLUMN tagline TEXT NOT NULL DEFAULT ''`); err != nil {
		t.Fatalf("partial manual patch: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := up021(tx); err != nil {
		tx.Rollback()
		t.Fatalf("up021 with partial columns: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "tagline"},
		{"media", "metadata_locked"},
		{"series", "metadata_locked"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s missing after up021 (partial start)", tc.table, tc.col)
		}
	}
}

// TestUp_Skipped021WithManualColumns: integration test for the exact production
// edge case — a DB has schema_migrations recording versions 22/23/24 but NOT 21,
// and the 021 columns were added manually. Runner.Up() must succeed end-to-end.
func TestUp_Skipped021WithManualColumns(t *testing.T) {
	db := openTestDB(t)

	// Build the migrations list that reflects the broken window: 1-20 and 22-25
	// present in All(), 21 now restored. We simulate with a minimal set.
	base := []Migration{
		{
			Version: 20,
			Name:    "base",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`
					CREATE TABLE media  (id INTEGER PRIMARY KEY, title TEXT NOT NULL DEFAULT '');
					CREATE TABLE series (id INTEGER PRIMARY KEY, title TEXT NOT NULL DEFAULT '');
				`)
				return err
			},
			Down: func(tx *sql.Tx) error { return nil },
		},
		{
			Version: 21,
			Name:    "metadata_lock",
			Up:      up021,
			Down:    down021,
		},
		{
			Version: 22,
			Name:    "after_gap",
			Up:      func(tx *sql.Tx) error { return nil },
			Down:    func(tx *sql.Tx) error { return nil },
		},
	}

	// Apply version 20 only via the runner so schema_migrations is created.
	runner := New(db, base[:1])
	if err := runner.Up(); err != nil {
		t.Fatalf("apply v20: %v", err)
	}

	// Simulate the "broken window": manually record 22 as applied (not 21).
	if _, err := db.Exec(
		`INSERT INTO schema_migrations (version, name, applied_at) VALUES (22, 'after_gap', ?)`,
		time.Now(),
	); err != nil {
		t.Fatalf("fake schema_migrations entry: %v", err)
	}

	// Manually add the columns (as a user would to silence SQL errors).
	if _, err := db.Exec(`
		ALTER TABLE media ADD COLUMN tagline TEXT NOT NULL DEFAULT '';
		ALTER TABLE media ADD COLUMN metadata_locked INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE series ADD COLUMN metadata_locked INTEGER NOT NULL DEFAULT 0;
	`); err != nil {
		t.Fatalf("manual column patch: %v", err)
	}

	// Now run All() equivalent (full base set). Runner must apply 21 and skip 22.
	runner = New(db, base)
	if err := runner.Up(); err != nil {
		t.Fatalf("Up() with skipped-021 + manual columns: %v", err)
	}

	applied, _ := runner.Applied()
	for _, v := range []int{20, 21, 22} {
		if !applied[v] {
			t.Errorf("version %d not recorded in schema_migrations", v)
		}
	}

	// Columns must still be present.
	for _, tc := range []struct{ table, col string }{
		{"media", "tagline"},
		{"media", "metadata_locked"},
		{"series", "metadata_locked"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s missing after integration run", tc.table, tc.col)
		}
	}
}

func TestUp038_ColumnsAbsent(t *testing.T) {
	db := openTestDB(t)
	setupMediaSeriesTables(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := up038(tx); err != nil {
		tx.Rollback()
		t.Fatalf("up038 with no existing columns: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "anilist_id"},
		{"media", "romaji_title"},
		{"media", "studio"},
		{"series", "anilist_id"},
		{"series", "romaji_title"},
		{"series", "studio"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s missing after up038", tc.table, tc.col)
		}
	}
}

func TestUp038_ColumnsPresent(t *testing.T) {
	db := openTestDB(t)
	setupMediaSeriesTables(t, db)

	_, err := db.Exec(`
		ALTER TABLE media ADD COLUMN anilist_id INTEGER DEFAULT NULL;
		ALTER TABLE media ADD COLUMN romaji_title TEXT NOT NULL DEFAULT '';
		ALTER TABLE media ADD COLUMN studio TEXT NOT NULL DEFAULT '';
		ALTER TABLE series ADD COLUMN anilist_id INTEGER DEFAULT NULL;
		ALTER TABLE series ADD COLUMN romaji_title TEXT NOT NULL DEFAULT '';
		ALTER TABLE series ADD COLUMN studio TEXT NOT NULL DEFAULT '';
	`)
	if err != nil {
		t.Fatalf("manual column add: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := up038(tx); err != nil {
		tx.Rollback()
		t.Fatalf("up038 with all columns already present: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "anilist_id"},
		{"media", "romaji_title"},
		{"media", "studio"},
		{"series", "anilist_id"},
		{"series", "romaji_title"},
		{"series", "studio"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s unexpectedly missing after idempotent up038", tc.table, tc.col)
		}
	}
}

func TestRealMigrations_FreshDB(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, All())

	if err := runner.Up(); err != nil {
		t.Fatalf("real migrations Up() error: %v", err)
	}

	// Verify core tables exist after all migrations
	coreTables := []string{
		"libraries", "media", "media_files",
		"series", "seasons", "episodes",
		"genres", "media_genres", "people", "credits",
		"scan_jobs", "subtitles", "audio_tracks",
	}
	for _, table := range coreTables {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %s not found after real migration: %v", table, err)
		}
	}

	for _, tc := range []struct{ table, col string }{
		{"media", "anilist_id"},
		{"media", "romaji_title"},
		{"media", "studio"},
		{"series", "anilist_id"},
		{"series", "romaji_title"},
		{"series", "studio"},
	} {
		if !hasColumn(t, db, tc.table, tc.col) {
			t.Errorf("column %s.%s not found after real migration", tc.table, tc.col)
		}
	}

	// Verify we can insert and query
	_, err := db.Exec("INSERT INTO libraries (name, path) VALUES ('Movies', '/movies')")
	if err != nil {
		t.Fatalf("insert library: %v", err)
	}

	_, err = db.Exec("INSERT INTO libraries (name, path, type) VALUES ('Anime', '/anime', 'anime')")
	if err != nil {
		t.Fatalf("insert anime library: %v", err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM libraries").Scan(&count)
	if count != 2 {
		t.Errorf("expected 2 libraries, got %d", count)
	}
}

func TestRealMigrations_Rollback(t *testing.T) {
	db := openTestDB(t)
	runner := New(db, All())

	if err := runner.Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	// Roll back through version 004 so only migrations 001-003 remain applied.
	rollbacksToVersion004 := len(All()) - 3
	for i := 0; i < rollbacksToVersion004; i++ {
		if err := runner.Rollback(); err != nil {
			t.Fatalf("Rollback() error at iteration %d: %v", i, err)
		}
	}

	// After rollback of 004 (genres_people), genres/people tables should be gone
	// but libraries/media should still exist
	var name string
	err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='credits'").Scan(&name)
	if err == nil {
		t.Error("credits table still exists after rollback of 004")
	}

	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='genres'").Scan(&name)
	if err == nil {
		t.Error("genres table still exists after rollback of 004")
	}

	// Core tables from earlier migrations should still exist
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='libraries'").Scan(&name)
	if err != nil {
		t.Error("libraries table was dropped by rollback of 004 (should only drop 004 tables)")
	}

	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='media'").Scan(&name)
	if err != nil {
		t.Error("media table was dropped by rollback of 004")
	}
}

// Migration 042 pointed user_preferences.last_live_channel_id at a table that
// never existed, so with foreign keys on every preferences write failed.
func TestRealMigrations_PreferencesLastLiveChannel(t *testing.T) {
	db := openTestDB(t)
	if err := New(db, All()).Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	if _, err := db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'alice', 'Alice', 'x');
		INSERT INTO live_playlists (id, name, url) VALUES (1, 'IPTV', 'http://example.com/list.m3u');
		INSERT INTO live_channels (id, playlist_id, name, stream_url) VALUES (7, 1, 'News', 'http://example.com/news');
	`); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	if _, err := db.Exec(`
		INSERT INTO user_preferences (user_id, last_live_channel_id) VALUES (1, 7)
		ON CONFLICT (user_id) DO UPDATE SET last_live_channel_id = excluded.last_live_channel_id`); err != nil {
		t.Fatalf("upserting preferences: %v", err)
	}

	// Deleting the channel clears it from the preferences.
	if _, err := db.Exec("DELETE FROM live_channels WHERE id = 7"); err != nil {
		t.Fatalf("deleting channel: %v", err)
	}
	var last sql.NullInt64
	if err := db.QueryRow("SELECT last_live_channel_id FROM user_preferences WHERE user_id = 1").Scan(&last); err != nil {
		t.Fatalf("reading preferences: %v", err)
	}
	if last.Valid {
		t.Errorf("last_live_channel_id = %d after the channel was deleted, want NULL", last.Int64)
	}
}

// Migration 052 gives every user every library: before it, users only had the
// libraries that existed when they were created.
func TestRealMigrations_GrantExistingLibraryAccess(t *testing.T) {
	db := openTestDB(t)
	var before []Migration
	for _, m := range All() {
		if m.Version < 52 {
			before = append(before, m)
		}
	}
	if err := New(db, before).Up(); err != nil {
		t.Fatalf("Up() to 051 error: %v", err)
	}

	if _, err := db.Exec(`
		INSERT INTO users (id, username, display_name, password_hash) VALUES (1, 'old', 'Old', 'x'), (2, 'new', 'New', 'x');
		INSERT INTO libraries (id, name, path) VALUES (1, 'Movies', '/movies'), (2, 'Music', '/music');
		INSERT INTO user_library_access (user_id, library_id) VALUES (1, 1);
	`); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	if err := New(db, All()).Up(); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM user_library_access").Scan(&n); err != nil {
		t.Fatalf("counting access: %v", err)
	}
	if n != 4 {
		t.Errorf("user_library_access has %d rows, want 4 (2 users x 2 libraries)", n)
	}
}

// Migration 047 is the only one that drops an indexed column on the way down,
// which SQLite refuses unless the index goes first. Exercise the round trip.
func TestUp047_AddsAndRemovesUploadColumns(t *testing.T) {
	db := openTestDB(t)

	if _, err := db.Exec(`
		CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT NOT NULL);
		CREATE TABLE media_files (id INTEGER PRIMARY KEY AUTOINCREMENT);
		CREATE TABLE subtitles (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			media_file_id INTEGER NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
			language      TEXT DEFAULT '',
			is_embedded   INTEGER DEFAULT 1,
			file_path     TEXT DEFAULT ''
		);
		INSERT INTO media_files (id) VALUES (1);
		INSERT INTO subtitles (media_file_id, language) VALUES (1, 'en');
	`); err != nil {
		t.Fatalf("seeding schema: %v", err)
	}

	runMigration(t, db, up047, "up047")

	for _, col := range []string{"uploaded_by", "created_at"} {
		if !hasColumn(t, db, "subtitles", col) {
			t.Errorf("column subtitles.%s missing after up047", col)
		}
	}

	// Pre-existing rows must come out public, otherwise the migration would
	// hide subtitles that everyone could see before.
	var uploadedBy sql.NullInt64
	if err := db.QueryRow("SELECT uploaded_by FROM subtitles WHERE media_file_id = 1").Scan(&uploadedBy); err != nil {
		t.Fatalf("reading migrated row: %v", err)
	}
	if uploadedBy.Valid {
		t.Errorf("uploaded_by = %d for a pre-existing row, want NULL (public)", uploadedBy.Int64)
	}

	runMigration(t, db, down047, "down047")

	for _, col := range []string{"uploaded_by", "created_at"} {
		if hasColumn(t, db, "subtitles", col) {
			t.Errorf("column subtitles.%s still present after down047", col)
		}
	}
}

func runMigration(t *testing.T, db *sql.DB, fn func(*sql.Tx) error, name string) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx for %s: %v", name, err)
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		t.Fatalf("%s: %v", name, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit %s: %v", name, err)
	}
}
