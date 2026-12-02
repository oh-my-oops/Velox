package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/oh-my-oops/velox/internal/model"
)

// subtitleColumns is the canonical column order shared by every SELECT in this
// file and by scanSubtitle. Keep the two in sync.
const subtitleColumns = `id, media_file_id, language, codec, title,
	is_embedded, stream_index, file_path, is_forced, is_default, is_sdh,
	uploaded_by, is_shared, created_at`

// SubtitleRepo handles subtitles database operations
type SubtitleRepo struct {
	db DBTX
}

func NewSubtitleRepo(db DBTX) *SubtitleRepo {
	return &SubtitleRepo{db: db}
}

// WithTx returns a copy of the repo that uses the given transaction.
func (r *SubtitleRepo) WithTx(tx *sql.Tx) *SubtitleRepo {
	return &SubtitleRepo{db: tx}
}

// scanSubtitle scans a single subtitle row in subtitleColumns order.
func scanSubtitle(scanner interface{ Scan(...any) error }) (*model.Subtitle, error) {
	var s model.Subtitle
	var isEmbedded, isForced, isDefault, isSDH, isShared int
	var uploadedBy sql.NullInt64

	err := scanner.Scan(&s.ID, &s.MediaFileID, &s.Language, &s.Codec, &s.Title,
		&isEmbedded, &s.StreamIndex, &s.FilePath, &isForced, &isDefault, &isSDH,
		&uploadedBy, &isShared, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scanning subtitle: %w", err)
	}

	s.IsEmbedded = isEmbedded == 1
	s.IsForced = isForced == 1
	s.IsDefault = isDefault == 1
	s.IsSDH = isSDH == 1
	s.IsShared = isShared == 1
	if uploadedBy.Valid {
		s.UploadedBy = &uploadedBy.Int64
	}
	return &s, nil
}

// Create inserts a new subtitle
func (r *SubtitleRepo) Create(ctx context.Context, s *model.Subtitle) error {
	query := `INSERT INTO subtitles
		(media_file_id, language, codec, title, is_embedded, stream_index,
		 file_path, is_forced, is_default, is_sdh, uploaded_by, is_shared, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id`

	isEmbedded := 0
	if s.IsEmbedded {
		isEmbedded = 1
	}
	isForced := 0
	if s.IsForced {
		isForced = 1
	}
	isDefault := 0
	if s.IsDefault {
		isDefault = 1
	}
	isSDH := 0
	if s.IsSDH {
		isSDH = 1
	}
	isShared := 0
	if s.IsShared {
		isShared = 1
	}
	var uploadedBy any
	if s.UploadedBy != nil {
		uploadedBy = *s.UploadedBy
	}

	row := r.db.QueryRowContext(ctx, query,
		s.MediaFileID, s.Language, s.Codec, s.Title, isEmbedded, s.StreamIndex,
		s.FilePath, isForced, isDefault, isSDH, uploadedBy, isShared, s.CreatedAt)
	return row.Scan(&s.ID)
}

// GetByID retrieves a subtitle by ID
func (r *SubtitleRepo) GetByID(ctx context.Context, id int64) (*model.Subtitle, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+subtitleColumns+` FROM subtitles WHERE id = ?`, id)
	s, err := scanSubtitle(row)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get subtitle by id %d: %w", id, err)
	}
	return s, nil
}

// ListByMediaFileID retrieves the subtitles for a media file that userID is
// allowed to see: every system subtitle (uploaded_by IS NULL), every upload its
// owner chose to share, and their own uploads.
//
// There is no admin branch on purpose. This query is the one place that decides
// who reads whose uploads, so a private subtitle staying private cannot depend
// on any caller remembering to check — including an administrator's.
func (r *SubtitleRepo) ListByMediaFileID(ctx context.Context, mediaFileID, userID int64) ([]model.Subtitle, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+subtitleColumns+` FROM subtitles
		WHERE media_file_id = ?
		  AND (uploaded_by IS NULL OR is_shared = 1 OR uploaded_by = ?)
		ORDER BY is_default DESC, language`, mediaFileID, userID)
	if err != nil {
		return nil, fmt.Errorf("listing subtitles: %w", err)
	}
	defer rows.Close()

	var items []model.Subtitle
	for rows.Next() {
		s, err := scanSubtitle(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *s)
	}
	return items, rows.Err()
}

// ListSystemByMediaFileID retrieves only the server's own subtitles for a media
// file — embedded, scanner-discovered, or provider-downloaded.
//
// Background jobs must use this rather than the user-scoped list. Shared uploads
// are deliberately excluded even though everyone can see them: letting one stand
// in as "this language already exists" would let any user suppress the server's
// own subtitle downloads, and seeding an auto-translation from one would spread
// a file nobody vetted to every user.
func (r *SubtitleRepo) ListSystemByMediaFileID(ctx context.Context, mediaFileID int64) ([]model.Subtitle, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+subtitleColumns+` FROM subtitles
		WHERE media_file_id = ? AND uploaded_by IS NULL
		ORDER BY is_default DESC, language`, mediaFileID)
	if err != nil {
		return nil, fmt.Errorf("listing public subtitles: %w", err)
	}
	defer rows.Close()

	var items []model.Subtitle
	for rows.Next() {
		s, err := scanSubtitle(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *s)
	}
	return items, rows.Err()
}

// CountUploadsByUser returns how many subtitles userID has uploaded for a media
// file. Used to enforce the per-user upload quota.
func (r *SubtitleRepo) CountUploadsByUser(ctx context.Context, mediaFileID, userID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM subtitles WHERE media_file_id = ? AND uploaded_by = ?`,
		mediaFileID, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting uploads for user %d on media file %d: %w", userID, mediaFileID, err)
	}
	return n, nil
}

// ListUploadPathsByUser returns the on-disk paths of every subtitle uploaded by
// userID, so the files can be removed before the rows cascade away.
func (r *SubtitleRepo) ListUploadPathsByUser(ctx context.Context, userID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT file_path FROM subtitles WHERE uploaded_by = ? AND file_path != ''`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing upload paths for user %d: %w", userID, err)
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scanning upload path: %w", err)
		}
		paths = append(paths, p)
	}
	return paths, rows.Err()
}

// DeleteByMediaFileID removes all subtitles for a media file (for rescan)
func (r *SubtitleRepo) DeleteByMediaFileID(ctx context.Context, mediaFileID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subtitles WHERE media_file_id = ?", mediaFileID)
	if err != nil {
		return fmt.Errorf("deleting subtitles for media file %d: %w", mediaFileID, err)
	}
	return nil
}

// Delete removes a subtitle
func (r *SubtitleRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM subtitles WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete subtitle %d: %w", id, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// FindByMediaFileIDAndFilePath finds a subtitle by media file and file path.
func (r *SubtitleRepo) FindByMediaFileIDAndFilePath(ctx context.Context, mediaFileID int64, filePath string) (*model.Subtitle, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+subtitleColumns+` FROM subtitles WHERE media_file_id = ? AND file_path = ?`,
		mediaFileID, filePath)
	s, err := scanSubtitle(row)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find subtitle by media_file_id %d and path %s: %w", mediaFileID, filePath, err)
	}
	return s, nil
}

// Update updates a subtitle
func (r *SubtitleRepo) Update(ctx context.Context, s *model.Subtitle) error {
	isEmbedded := 0
	if s.IsEmbedded {
		isEmbedded = 1
	}
	isForced := 0
	if s.IsForced {
		isForced = 1
	}
	isDefault := 0
	if s.IsDefault {
		isDefault = 1
	}
	isSDH := 0
	if s.IsSDH {
		isSDH = 1
	}

	// uploaded_by and created_at are set once at insert time and never updated:
	// ownership must not be transferable through the generic update path.
	res, err := r.db.ExecContext(ctx, `UPDATE subtitles SET
		language = ?, codec = ?, title = ?, is_embedded = ?, stream_index = ?,
		file_path = ?, is_forced = ?, is_default = ?, is_sdh = ?
		WHERE id = ?`,
		s.Language, s.Codec, s.Title, isEmbedded, s.StreamIndex,
		s.FilePath, isForced, isDefault, isSDH, s.ID)
	if err != nil {
		return fmt.Errorf("update subtitle %d: %w", s.ID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetDefault sets a subtitle as the default for its media file.
// Returns ErrNotFound if the subtitle does not exist or does not belong to the media file.
func (r *SubtitleRepo) SetDefault(ctx context.Context, mediaFileID, subtitleID int64) error {
	// First validate the subtitle exists and belongs to this media file
	// This prevents partial state if the subtitle is stale
	var exists int
	err := r.db.QueryRowContext(ctx,
		"SELECT 1 FROM subtitles WHERE id = ? AND media_file_id = ?",
		subtitleID, mediaFileID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("checking subtitle existence: %w", err)
	}

	// Subtitle validated, now clear default for all subtitles of this media file
	_, err = r.db.ExecContext(ctx, "UPDATE subtitles SET is_default = 0 WHERE media_file_id = ?", mediaFileID)
	if err != nil {
		return fmt.Errorf("clearing default subtitle for media file %d: %w", mediaFileID, err)
	}

	// Set the new default
	_, err = r.db.ExecContext(ctx, "UPDATE subtitles SET is_default = 1 WHERE id = ? AND media_file_id = ?", subtitleID, mediaFileID)
	if err != nil {
		return fmt.Errorf("setting default subtitle %d for media file %d: %w", subtitleID, mediaFileID, err)
	}
	return nil
}
