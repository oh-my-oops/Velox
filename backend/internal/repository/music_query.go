package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/thawng/velox/internal/model"
)

type MusicAlbumFilter struct {
	LibraryID    int64
	AccessUserID int64 // non-zero: only the libraries this user may see
	ArtistID     int64
	Search       string
	Sort         string // title | artist | year | added
	Limit        int
	Offset       int
}

type MusicArtistFilter struct {
	LibraryID    int64
	AccessUserID int64 // non-zero: only the libraries this user may see
	Search       string
	Sort         string // name | added
	Limit        int
	Offset       int
}

type MusicTrackFilter struct {
	LibraryID    int64
	AccessUserID int64 // non-zero: only the libraries this user may see
	AlbumID      int64
	ArtistID     int64 // matches the track artist or the album artist
	Search       string
	Sort         string // title | artist | album | added | random
	Limit        int
	Offset       int
}

const musicAlbumFrom = `
	FROM music_albums al
	LEFT JOIN music_artists ar ON ar.id = al.artist_id`

const musicAlbumSelect = `
	SELECT al.id, al.library_id, al.title, al.artist_id, COALESCE(ar.name, ''), al.year, al.genre,
	       al.musicbrainz_id, al.cover_path, al.created_at,
	       (SELECT COUNT(*) FROM music_tracks t WHERE t.album_id = al.id),
	       (SELECT COALESCE(SUM(t.duration), 0) FROM music_tracks t WHERE t.album_id = al.id)` + musicAlbumFrom

const musicArtistSelect = `
	SELECT ar.id, ar.library_id, ar.name, ar.overview, ar.musicbrainz_id, ar.image_path,
	       (SELECT COUNT(*) FROM music_albums al WHERE al.artist_id = ar.id),
	       (SELECT COUNT(*) FROM music_tracks t WHERE t.artist_id = ar.id)
	FROM music_artists ar`

// musicTrackColumns must stay in sync with scanMusicTrack. Callers join
// music_tracks t, music_albums al and music_artists aa (the album artist).
const musicTrackColumns = `
	t.id, t.library_id, t.title, t.artist_id, t.artist_name, t.album_id, al.title, COALESCE(aa.name, ''),
	t.track_number, t.disc_number, t.duration, t.year, t.genre, t.container, t.codec, t.bitrate,
	t.sample_rate, t.bit_depth, t.channels, t.file_size, t.file_path, al.cover_path`

const musicTrackFrom = `
	FROM music_tracks t
	JOIN music_albums al ON al.id = t.album_id
	LEFT JOIN music_artists aa ON aa.id = al.artist_id`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMusicAlbum(row rowScanner, a *model.MusicAlbum) error {
	return row.Scan(&a.ID, &a.LibraryID, &a.Title, &a.ArtistID, &a.ArtistName, &a.Year, &a.Genre,
		&a.MusicBrainzID, &a.CoverPath, &a.CreatedAt, &a.TrackCount, &a.Duration)
}

func scanMusicArtist(row rowScanner, a *model.MusicArtist) error {
	return row.Scan(&a.ID, &a.LibraryID, &a.Name, &a.Overview, &a.MusicBrainzID, &a.ImagePath,
		&a.AlbumCount, &a.TrackCount)
}

// scanMusicTrack scans musicTrackColumns; extra destinations come first, in
// the order the caller selected them before the track columns.
func scanMusicTrack(row rowScanner, t *model.MusicTrack, extra ...any) error {
	dest := append(extra,
		&t.ID, &t.LibraryID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle, &t.AlbumArtistName,
		&t.TrackNumber, &t.DiscNumber, &t.Duration, &t.Year, &t.Genre, &t.Container, &t.Codec, &t.Bitrate,
		&t.SampleRate, &t.BitDepth, &t.Channels, &t.FileSize, &t.FilePath, &t.CoverPath)
	return row.Scan(dest...)
}

// where returns the WHERE clause, and its arguments, of the albums of f.
func (f MusicAlbumFilter) where() (string, []any) {
	var where []string
	var args []any
	if f.LibraryID > 0 {
		where = append(where, "al.library_id = ?")
		args = append(args, f.LibraryID)
	}
	if f.AccessUserID > 0 {
		where = append(where, "al.library_id IN "+visibleLibraries("?"))
		args = append(args, f.AccessUserID)
	}
	if f.ArtistID > 0 {
		where = append(where, "al.artist_id = ?")
		args = append(args, f.ArtistID)
	}
	if f.Search != "" {
		where = append(where, "(al.title LIKE '%' || ? || '%' OR ar.name LIKE '%' || ? || '%')")
		args = append(args, f.Search, f.Search)
	}
	return whereClause(where), args
}

func (r *MusicRepo) ListAlbums(ctx context.Context, f MusicAlbumFilter) ([]model.MusicAlbum, error) {
	where, args := f.where()

	var order string
	switch f.Sort {
	case "artist":
		order = "ar.name COLLATE NOCASE, al.year, al.title COLLATE NOCASE"
	case "year":
		order = "al.year DESC, al.title COLLATE NOCASE"
	case "added":
		order = "al.created_at DESC, al.id DESC"
	default:
		order = "al.title COLLATE NOCASE"
	}

	query := musicAlbumSelect + where + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	args = append(args, f.Limit, f.Offset)
	return r.queryAlbums(ctx, query, args...)
}

// CountAlbumsMatching counts the albums ListAlbums lists for f, all pages.
func (r *MusicRepo) CountAlbumsMatching(ctx context.Context, f MusicAlbumFilter) (int, error) {
	where, args := f.where()
	var n int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+musicAlbumFrom+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count music albums: %w", err)
	}
	return n, nil
}

func (r *MusicRepo) GetAlbum(ctx context.Context, id int64) (*model.MusicAlbum, error) {
	a := &model.MusicAlbum{}
	err := scanMusicAlbum(r.db.QueryRowContext(ctx, musicAlbumSelect+" WHERE al.id = ?", id), a)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get music album %d: %w", id, err)
	}
	return a, nil
}

// ListAlbumsAppearsOn returns albums owned by another artist that contain at
// least one track by this artist (compilations, features).
func (r *MusicRepo) ListAlbumsAppearsOn(ctx context.Context, artistID int64) ([]model.MusicAlbum, error) {
	query := musicAlbumSelect + `
		WHERE al.artist_id IS NOT ?
		  AND EXISTS (SELECT 1 FROM music_tracks t WHERE t.album_id = al.id AND t.artist_id = ?)
		ORDER BY al.year DESC, al.title COLLATE NOCASE`
	return r.queryAlbums(ctx, query, artistID, artistID)
}

func (r *MusicRepo) queryAlbums(ctx context.Context, query string, args ...any) ([]model.MusicAlbum, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list music albums: %w", err)
	}
	defer rows.Close()

	albums := []model.MusicAlbum{}
	for rows.Next() {
		var a model.MusicAlbum
		if err := scanMusicAlbum(rows, &a); err != nil {
			return nil, fmt.Errorf("scan music album: %w", err)
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

// listedArtist matches the artists that get their own entry: album artists,
// and the singers of compilations (albums credited to Various Artists). A
// guest on another artist's album is reached from that album instead. It
// takes model.VariousArtists as its argument and the artist as ar.
const listedArtist = `(EXISTS (SELECT 1 FROM music_albums al WHERE al.artist_id = ar.id)
	OR EXISTS (SELECT 1 FROM music_tracks t
		JOIN music_albums al ON al.id = t.album_id
		JOIN music_artists aa ON aa.id = al.artist_id
		WHERE t.artist_id = ar.id AND LOWER(aa.name) = LOWER(?)))`

// where returns the WHERE clause, and its arguments, of the artists of f.
func (f MusicArtistFilter) where() (string, []any) {
	where := []string{listedArtist}
	args := []any{model.VariousArtists}
	if f.LibraryID > 0 {
		where = append(where, "ar.library_id = ?")
		args = append(args, f.LibraryID)
	}
	if f.AccessUserID > 0 {
		where = append(where, "ar.library_id IN "+visibleLibraries("?"))
		args = append(args, f.AccessUserID)
	}
	if f.Search != "" {
		where = append(where, "ar.name LIKE '%' || ? || '%'")
		args = append(args, f.Search)
	}
	return whereClause(where), args
}

// ListArtists returns the artists that get their own entry, see listedArtist.
func (r *MusicRepo) ListArtists(ctx context.Context, f MusicArtistFilter) ([]model.MusicArtist, error) {
	where, args := f.where()

	order := "ar.name COLLATE NOCASE"
	if f.Sort == "added" {
		order = "ar.created_at DESC, ar.id DESC"
	}

	query := musicArtistSelect + where + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list music artists: %w", err)
	}
	defer rows.Close()

	artists := []model.MusicArtist{}
	for rows.Next() {
		var a model.MusicArtist
		if err := scanMusicArtist(rows, &a); err != nil {
			return nil, fmt.Errorf("scan music artist: %w", err)
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

// CountArtistsMatching counts the artists ListArtists lists for f, all pages.
func (r *MusicRepo) CountArtistsMatching(ctx context.Context, f MusicArtistFilter) (int, error) {
	where, args := f.where()
	var n int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM music_artists ar"+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count music artists: %w", err)
	}
	return n, nil
}

func (r *MusicRepo) GetArtist(ctx context.Context, id int64) (*model.MusicArtist, error) {
	a := &model.MusicArtist{}
	err := scanMusicArtist(r.db.QueryRowContext(ctx, musicArtistSelect+" WHERE ar.id = ?", id), a)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get music artist %d: %w", id, err)
	}
	return a, nil
}

// where returns the WHERE clause, and its arguments, of the tracks of f.
func (f MusicTrackFilter) where() (string, []any) {
	var where []string
	var args []any
	if f.LibraryID > 0 {
		where = append(where, "t.library_id = ?")
		args = append(args, f.LibraryID)
	}
	if f.AccessUserID > 0 {
		where = append(where, "t.library_id IN "+visibleLibraries("?"))
		args = append(args, f.AccessUserID)
	}
	if f.AlbumID > 0 {
		where = append(where, "t.album_id = ?")
		args = append(args, f.AlbumID)
	}
	if f.ArtistID > 0 {
		where = append(where, "(t.artist_id = ? OR al.artist_id = ?)")
		args = append(args, f.ArtistID, f.ArtistID)
	}
	if f.Search != "" {
		where = append(where, "(t.title LIKE '%' || ? || '%' OR t.artist_name LIKE '%' || ? || '%' OR al.title LIKE '%' || ? || '%')")
		args = append(args, f.Search, f.Search, f.Search)
	}
	return whereClause(where), args
}

func (r *MusicRepo) ListTracks(ctx context.Context, f MusicTrackFilter) ([]model.MusicTrack, error) {
	where, args := f.where()

	var order string
	switch f.Sort {
	case "title":
		order = "t.title COLLATE NOCASE"
	case "artist":
		order = "t.artist_name COLLATE NOCASE, al.title COLLATE NOCASE, t.disc_number, t.track_number"
	case "album":
		order = "al.title COLLATE NOCASE, t.disc_number, t.track_number"
	case "added":
		order = "t.created_at DESC, t.id DESC"
	case "random":
		order = "RANDOM()"
	default:
		if f.AlbumID > 0 {
			order = "t.disc_number, t.track_number, t.title COLLATE NOCASE"
		} else {
			order = "t.title COLLATE NOCASE"
		}
	}

	query := "SELECT " + musicTrackColumns + musicTrackFrom + where +
		" ORDER BY " + order + " LIMIT ? OFFSET ?"
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list music tracks: %w", err)
	}
	defer rows.Close()

	tracks := []model.MusicTrack{}
	for rows.Next() {
		var t model.MusicTrack
		if err := scanMusicTrack(rows, &t); err != nil {
			return nil, fmt.Errorf("scan music track: %w", err)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// CountTracksMatching counts the tracks ListTracks lists for f, all pages.
func (r *MusicRepo) CountTracksMatching(ctx context.Context, f MusicTrackFilter) (int, error) {
	where, args := f.where()
	var n int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+musicTrackFrom+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count music tracks: %w", err)
	}
	return n, nil
}

func (r *MusicRepo) GetTrack(ctx context.Context, id int64) (*model.MusicTrack, error) {
	t := &model.MusicTrack{}
	row := r.db.QueryRowContext(ctx, "SELECT "+musicTrackColumns+musicTrackFrom+" WHERE t.id = ?", id)
	err := scanMusicTrack(row, t)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get music track %d: %w", id, err)
	}
	return t, nil
}

// CountTracks returns how many of the given ids exist. A non-zero
// accessUserID only counts the tracks that user may see.
func (r *MusicRepo) CountTracks(ctx context.Context, accessUserID int64, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	var n int
	query := `SELECT COUNT(DISTINCT id) FROM music_tracks WHERE id IN (?` + strings.Repeat(",?", len(ids)-1) + `)`
	if accessUserID > 0 {
		query += " AND library_id IN " + visibleLibraries("?")
		args = append(args, accessUserID)
	}
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count music tracks: %w", err)
	}
	return n, nil
}

func whereClause(conds []string) string {
	if len(conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(conds, " AND ")
}
