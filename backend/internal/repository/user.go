package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/oh-my-oops/velox/internal/model"
)

// UserRepo handles user database operations
type UserRepo struct {
	db DBTX
}

// NewUserRepo creates a new user repository
func NewUserRepo(db DBTX) *UserRepo {
	return &UserRepo{db: db}
}

// WithTx returns a copy of the repo that uses the given transaction
func (r *UserRepo) WithTx(tx *sql.Tx) *UserRepo {
	return &UserRepo{db: tx}
}

// Create inserts a new user
func (r *UserRepo) Create(ctx context.Context, u *model.User) error {
	query := `INSERT INTO users
		(username, display_name, password_hash, is_admin, avatar_path)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, created_at, updated_at`

	isAdmin := 0
	if u.IsAdmin {
		isAdmin = 1
	}

	row := r.db.QueryRowContext(ctx, query,
		u.Username, u.DisplayName, u.PasswordHash, isAdmin, u.AvatarPath)

	return row.Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

// GetByID retrieves a user by ID
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	var isAdmin int
	err := r.db.QueryRowContext(ctx, `SELECT id, username, display_name, password_hash,
		is_admin, avatar_path, created_at, updated_at
		FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash,
			&isAdmin, &u.AvatarPath, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id %d: %w", id, err)
	}
	u.IsAdmin = isAdmin == 1
	return &u, nil
}

// GetByUsername retrieves a user by username
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	var isAdmin int
	err := r.db.QueryRowContext(ctx, `SELECT id, username, display_name, password_hash,
		is_admin, avatar_path, created_at, updated_at
		FROM users WHERE username = ?`, username).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash,
			&isAdmin, &u.AvatarPath, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username %q: %w", username, err)
	}
	u.IsAdmin = isAdmin == 1
	return &u, nil
}

// List retrieves all users
func (r *UserRepo) List(ctx context.Context) ([]*model.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, username, display_name, password_hash,
		is_admin, avatar_path, created_at, updated_at
		FROM users ORDER BY username`)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var u model.User
		var isAdmin int
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash,
			&isAdmin, &u.AvatarPath, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning user: %w", err)
		}
		u.IsAdmin = isAdmin == 1
		users = append(users, &u)
	}
	return users, rows.Err()
}

// Update updates a user (excluding password - use UpdatePassword for that)
func (r *UserRepo) Update(ctx context.Context, u *model.User) error {
	isAdmin := 0
	if u.IsAdmin {
		isAdmin = 1
	}

	res, err := r.db.ExecContext(ctx, `UPDATE users SET
		username = ?, display_name = ?, is_admin = ?, avatar_path = ?,
		updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		u.Username, u.DisplayName, isAdmin, u.AvatarPath, u.ID)
	if err != nil {
		return fmt.Errorf("update user %d: %w", u.ID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdatePassword updates only the password hash
func (r *UserRepo) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	res, err := r.db.ExecContext(ctx,
		"UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		hash, userID)
	if err != nil {
		return fmt.Errorf("update password for user %d: %w", userID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetSubsonicPassword returns the user's password sealed for Subsonic
// clients, "" when none is stored yet.
func (r *UserRepo) GetSubsonicPassword(ctx context.Context, userID int64) (string, error) {
	var sealed string
	err := r.db.QueryRowContext(ctx, "SELECT subsonic_password FROM users WHERE id = ?", userID).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get subsonic password for user %d: %w", userID, err)
	}
	return sealed, nil
}

// SetSubsonicPassword stores the user's password sealed for Subsonic clients
// ("" forgets it).
func (r *UserRepo) SetSubsonicPassword(ctx context.Context, userID int64, sealed string) error {
	res, err := r.db.ExecContext(ctx, "UPDATE users SET subsonic_password = ? WHERE id = ?", sealed, userID)
	if err != nil {
		return fmt.Errorf("set subsonic password for user %d: %w", userID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a user
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete user %d: %w", id, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Count returns the total number of users
func (r *UserRepo) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count)
	return count, err
}

// CountAdmins returns the number of admin users
func (r *UserRepo) CountAdmins(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE is_admin = 1").Scan(&count)
	return count, err
}

// GetLibraryIDs returns the library IDs a user has access to
func (r *UserRepo) GetLibraryIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT library_id FROM user_library_access WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("listing library access: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning library id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SetLibraryAccess sets which libraries a user has access to (replaces all
// existing). ErrNotFound means one of the libraries doesn't exist.
func (r *UserRepo) SetLibraryAccess(ctx context.Context, userID int64, libraryIDs []int64) error {
	// Use transaction if we're not already in one
	tx, ok := r.db.(*sql.Tx)
	if !ok {
		// Need to get the underlying *sql.DB to start a transaction
		// This is a bit awkward - in practice, caller should use WithTx
		return fmt.Errorf("SetLibraryAccess requires a transaction - use WithTx")
	}

	// Delete existing access
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM user_library_access WHERE user_id = ?", userID); err != nil {
		return fmt.Errorf("deleting existing access: %w", err)
	}

	// Insert new access. A library that doesn't exist inserts nothing.
	seen := make(map[int64]bool, len(libraryIDs))
	for _, libID := range libraryIDs {
		if seen[libID] {
			continue
		}
		seen[libID] = true
		res, err := tx.ExecContext(ctx,
			"INSERT INTO user_library_access (user_id, library_id) SELECT ?, id FROM libraries WHERE id = ?",
			userID, libID)
		if err != nil {
			return fmt.Errorf("inserting library access: %w", err)
		}
		if err := checkRowsAffected(res); err != nil {
			return fmt.Errorf("library %d: %w", libID, err)
		}
	}
	return nil
}

// GrantAllLibraries gives a user access to all existing libraries
func (r *UserRepo) GrantAllLibraries(ctx context.Context, userID int64) error {
	// "WHERE true" is required: without it SQLite parses ON CONFLICT as the
	// start of a join constraint (see "Parsing Ambiguity" in its UPSERT docs).
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_library_access (user_id, library_id)
		SELECT ?, id FROM libraries WHERE true
		ON CONFLICT (user_id, library_id) DO NOTHING`,
		userID)
	if err != nil {
		return fmt.Errorf("granting all libraries to user %d: %w", userID, err)
	}
	return nil
}

// GrantToUnrestricted shares a new library with the users who can see every
// other library. Users an admin limited to some libraries don't get it.
func (r *UserRepo) GrantToUnrestricted(ctx context.Context, libraryID int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_library_access (user_id, library_id)
		SELECT u.id, ? FROM users u
		WHERE NOT EXISTS (
			SELECT 1 FROM libraries l
			WHERE l.id != ? AND NOT EXISTS (
				SELECT 1 FROM user_library_access a WHERE a.user_id = u.id AND a.library_id = l.id))
		ON CONFLICT (user_id, library_id) DO NOTHING`,
		libraryID, libraryID)
	if err != nil {
		return fmt.Errorf("sharing library %d: %w", libraryID, err)
	}
	return nil
}

// ListIDsSeeingLibrary returns the IDs of the users who may see a library.
func (r *UserRepo) ListIDsSeeingLibrary(ctx context.Context, libraryID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT usr.id FROM users usr WHERE ? IN `+visibleLibraries("usr.id")+` ORDER BY usr.id`, libraryID)
	if err != nil {
		return nil, fmt.Errorf("listing users of library %d: %w", libraryID, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning user id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// visibleLibraries is a subquery for the IDs of the libraries a user may see:
// all of them for an admin, otherwise the ones in user_library_access. user is
// the SQL for the user's ID, a placeholder or a column.
func visibleLibraries(user string) string {
	return `(SELECT l.id FROM libraries l JOIN users u ON u.id = ` + user + `
		WHERE u.is_admin = 1 OR EXISTS (
			SELECT 1 FROM user_library_access a WHERE a.user_id = u.id AND a.library_id = l.id))`
}

// AccessItem is a kind of item a request names by ID.
type AccessItem int

const (
	AccessMedia AccessItem = iota
	AccessSeries
	AccessSeason
	AccessMediaFile
	AccessSubtitle
	AccessMusicAlbum
	AccessMusicArtist
	AccessMusicTrack
)

// itemLibrary selects the library of an item, given its ID.
var itemLibrary = map[AccessItem]string{
	AccessMedia:       `SELECT library_id FROM media WHERE id = ?`,
	AccessSeries:      `SELECT library_id FROM series WHERE id = ?`,
	AccessSeason:      `SELECT s.library_id FROM seasons se JOIN series s ON s.id = se.series_id WHERE se.id = ?`,
	AccessMediaFile:   `SELECT m.library_id FROM media_files f JOIN media m ON m.id = f.media_id WHERE f.id = ?`,
	AccessSubtitle:    `SELECT m.library_id FROM subtitles st JOIN media_files f ON f.id = st.media_file_id JOIN media m ON m.id = f.media_id WHERE st.id = ?`,
	AccessMusicAlbum:  `SELECT library_id FROM music_albums WHERE id = ?`,
	AccessMusicArtist: `SELECT library_id FROM music_artists WHERE id = ?`,
	AccessMusicTrack:  `SELECT library_id FROM music_tracks WHERE id = ?`,
}

// CanSee reports whether a user may see an item: it exists, in a library
// visible to them.
func (r *UserRepo) CanSee(ctx context.Context, userID int64, item AccessItem, id int64) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM (`+itemLibrary[item]+`) i WHERE i.library_id IN `+visibleLibraries("?")+`)`,
		id, userID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("checking access of user %d to item %d: %w", userID, id, err)
	}
	return ok, nil
}

// UserPreferencesRepo handles user preferences
type UserPreferencesRepo struct {
	db DBTX
}

// NewUserPreferencesRepo creates a new preferences repository
func NewUserPreferencesRepo(db DBTX) *UserPreferencesRepo {
	return &UserPreferencesRepo{db: db}
}

// Get retrieves user preferences
func (r *UserPreferencesRepo) Get(ctx context.Context, userID int64) (*model.UserPreferences, error) {
	var p model.UserPreferences
	err := r.db.QueryRowContext(ctx, `SELECT user_id, subtitle_language, audio_language,
		max_streaming_quality, theme, language, last_live_channel_id
		FROM user_preferences WHERE user_id = ?`, userID).
		Scan(&p.UserID, &p.SubtitleLanguage, &p.AudioLanguage,
			&p.MaxStreamingQuality, &p.Theme, &p.Language, &p.LastLiveChannelID)
	if err == sql.ErrNoRows {
		// Return defaults
		return &model.UserPreferences{
			UserID:              userID,
			SubtitleLanguage:    "",
			AudioLanguage:       "",
			MaxStreamingQuality: "auto",
			Theme:               "dark",
			Language:            "en",
			LastLiveChannelID:   nil,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Update updates user preferences (upsert)
func (r *UserPreferencesRepo) Update(ctx context.Context, p *model.UserPreferences) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_preferences (user_id, subtitle_language, audio_language, max_streaming_quality, theme, language, last_live_channel_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET
			subtitle_language = excluded.subtitle_language,
			audio_language = excluded.audio_language,
			max_streaming_quality = excluded.max_streaming_quality,
			theme = excluded.theme,
			language = excluded.language,
			last_live_channel_id = excluded.last_live_channel_id`,
		p.UserID, p.SubtitleLanguage, p.AudioLanguage, p.MaxStreamingQuality, p.Theme, p.Language, p.LastLiveChannelID)
	if err != nil {
		return fmt.Errorf("upserting preferences for user %d: %w", p.UserID, err)
	}
	return nil
}
