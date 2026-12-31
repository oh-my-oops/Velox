package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/oh-my-oops/velox/internal/model"
)

type MusicAlbumFilter struct {
	LibraryID    int64
	AccessUserID int64 // non-zero: only the libraries this user may see
	ArtistID     int64
	Search       string
	Quality      string // "" | lossless | hires: albums with at least one such track
	Genre        string
	FromYear     int // with ToYear: albums of these years (either order)
	ToYear       int
	StarredBy    int64  // non-zero: only this user's favorites
	PlayedBy     int64  // non-zero: only albums this user played, for sort recent / most_played
	Sort         string // title | artist | year | year_asc | added | random | recent | most_played (need PlayedBy)
	Limit        int
	Offset       int
}

type MusicArtistFilter struct {
	LibraryID    int64
	AccessUserID int64 // non-zero: only the libraries this user may see
	Search       string
	StarredBy    int64  // non-zero: only this user's favorites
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
	Quality      string // "" | lossless | hires
	Genre        string
	FromYear     int // with ToYear: tracks of these years (either order)
	ToYear       int
	StarredBy    int64  // non-zero: only this user's favorites
	PlayedBy     int64  // non-zero: only tracks this user played, with PlayCount and LastPlayedAt
	Sort         string // title | artist | album | added | random | recent | most_played (need PlayedBy)
	Limit        int
	Offset       int
}

const musicAlbumFrom = `
	FROM music_albums al
	LEFT JOIN music_artists ar ON ar.id = al.artist_id`

// musicAlbumSelect's quality is the best of its tracks', as the quality
// filter matches an album with one matching track.
var musicAlbumSelect = `
	SELECT al.id, al.library_id, al.title, al.artist_id, COALESCE(ar.name, ''), al.year, al.genre,
	       al.musicbrainz_id, al.cover_path, al.created_at,
	       (SELECT COUNT(*) FROM music_tracks t WHERE t.album_id = al.id),
	       (SELECT COALESCE(SUM(t.duration), 0) FROM music_tracks t WHERE t.album_id = al.id),
	       CASE WHEN EXISTS (SELECT 1 FROM music_tracks q WHERE q.album_id = al.id AND ` + qualityCond("q", "hires") + `) THEN 'hires'
	            WHEN EXISTS (SELECT 1 FROM music_tracks q WHERE q.album_id = al.id AND ` + qualityCond("q", "lossless") + `) THEN 'lossless'
	            ELSE '' END` + musicAlbumFrom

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
	t.sample_rate, t.bit_depth, t.channels, t.file_size, t.file_path, al.cover_path, t.created_at,
	t.rg_track_gain, t.rg_track_peak, t.rg_album_gain, t.rg_album_peak, t.measured_lufs, t.measured_peak,
	al.measured_gain, al.measured_peak`

const musicTrackFrom = `
	FROM music_tracks t
	JOIN music_albums al ON al.id = t.album_id
	LEFT JOIN music_artists aa ON aa.id = al.artist_id`

// musicPlaysJoin keeps the tracks one user played, adding p.plays and
// p.last_played_at. It takes the user ID as its argument.
const musicPlaysJoin = `
	JOIN (SELECT track_id, COUNT(*) AS plays, MAX(played_at) AS last_played_at
	        FROM music_plays WHERE user_id = ? GROUP BY track_id) p ON p.track_id = t.id`

// from returns the FROM clause of the tracks of f, and the arguments it takes
// before those of the WHERE clause.
func (f MusicTrackFilter) from() (string, []any) {
	if f.PlayedBy > 0 {
		return musicTrackFrom + musicPlaysJoin, []any{f.PlayedBy}
	}
	return musicTrackFrom, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMusicAlbum(row rowScanner, a *model.MusicAlbum) error {
	return row.Scan(&a.ID, &a.LibraryID, &a.Title, &a.ArtistID, &a.ArtistName, &a.Year, &a.Genre,
		&a.MusicBrainzID, &a.CoverPath, &a.CreatedAt, &a.TrackCount, &a.Duration, &a.Quality)
}

func scanMusicArtist(row rowScanner, a *model.MusicArtist) error {
	return row.Scan(&a.ID, &a.LibraryID, &a.Name, &a.Overview, &a.MusicBrainzID, &a.ImagePath,
		&a.AlbumCount, &a.TrackCount)
}

// scanMusicTrack scans musicTrackColumns; extra destinations come first, in
// the order the caller selected them before the track columns.
func scanMusicTrack(row rowScanner, t *model.MusicTrack, extra ...any) error {
	var rg replayGainColumns
	dest := append(extra,
		&t.ID, &t.LibraryID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle, &t.AlbumArtistName,
		&t.TrackNumber, &t.DiscNumber, &t.Duration, &t.Year, &t.Genre, &t.Container, &t.Codec, &t.Bitrate,
		&t.SampleRate, &t.BitDepth, &t.Channels, &t.FileSize, &t.FilePath, &t.CoverPath, &t.CreatedAt)
	if err := row.Scan(append(dest, rg.dest()...)...); err != nil {
		return err
	}
	t.ReplayGain = rg.replayGain()
	return nil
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
		cond, condArgs := searchCond(f.Search, "al.title", "ar.name")
		where = append(where, cond)
		args = append(args, condArgs...)
	}
	if cond := qualityCond("q", f.Quality); cond != "" {
		where = append(where, "EXISTS (SELECT 1 FROM music_tracks q WHERE q.album_id = al.id AND "+cond+")")
	}
	if f.Genre != "" {
		where = append(where, "al.genre = ? COLLATE NOCASE")
		args = append(args, f.Genre)
	}
	if f.FromYear > 0 || f.ToYear > 0 {
		where = append(where, "al.year BETWEEN ? AND ?")
		args = append(args, min(f.FromYear, f.ToYear), max(f.FromYear, f.ToYear))
	}
	if f.StarredBy > 0 {
		where = append(where, starredCond("album", "al.id"))
		args = append(args, f.StarredBy)
	}
	if f.PlayedBy > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM music_plays p JOIN music_tracks pt ON pt.id = p.track_id WHERE p.user_id = ? AND pt.album_id = al.id)")
		args = append(args, f.PlayedBy)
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
	case "year_asc":
		order = "al.year, al.title COLLATE NOCASE"
	case "added":
		order = "al.created_at DESC, al.id DESC"
	case "random":
		order = "RANDOM()"
	case "recent", "most_played":
		if f.PlayedBy > 0 {
			agg := "MAX(p.played_at)"
			if f.Sort == "most_played" {
				agg = "COUNT(*)"
			}
			order = "(SELECT " + agg + " FROM music_plays p JOIN music_tracks pt ON pt.id = p.track_id WHERE p.user_id = ? AND pt.album_id = al.id) DESC, al.id DESC"
			args = append(args, f.PlayedBy)
			break
		}
		order = "al.title COLLATE NOCASE"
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
		cond, condArgs := searchCond(f.Search, "ar.name")
		where = append(where, cond)
		args = append(args, condArgs...)
	}
	if f.StarredBy > 0 {
		where = append(where, starredCond("artist", "ar.id"))
		args = append(args, f.StarredBy)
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
		cond, condArgs := searchCond(f.Search, "t.title", "t.artist_name", "al.title")
		where = append(where, cond)
		args = append(args, condArgs...)
	}
	if cond := qualityCond("t", f.Quality); cond != "" {
		where = append(where, cond)
	}
	if f.Genre != "" {
		where = append(where, "t.genre = ? COLLATE NOCASE")
		args = append(args, f.Genre)
	}
	if f.FromYear > 0 || f.ToYear > 0 {
		where = append(where, "t.year BETWEEN ? AND ?")
		args = append(args, min(f.FromYear, f.ToYear), max(f.FromYear, f.ToYear))
	}
	if f.StarredBy > 0 {
		where = append(where, starredCond("track", "t.id"))
		args = append(args, f.StarredBy)
	}
	return whereClause(where), args
}

func (r *MusicRepo) ListTracks(ctx context.Context, f MusicTrackFilter) ([]model.MusicTrack, error) {
	from, args := f.from()
	where, whereArgs := f.where()
	args = append(args, whereArgs...)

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
	case "recent":
		if f.PlayedBy > 0 {
			order = "p.last_played_at DESC, t.id DESC"
			break
		}
		fallthrough
	case "most_played":
		if f.PlayedBy > 0 {
			order = "p.plays DESC, p.last_played_at DESC, t.id DESC"
			break
		}
		fallthrough
	default:
		if f.AlbumID > 0 {
			order = "t.disc_number, t.track_number, t.title COLLATE NOCASE"
		} else {
			order = "t.title COLLATE NOCASE"
		}
	}

	columns := musicTrackColumns
	if f.PlayedBy > 0 {
		columns = "p.plays, p.last_played_at, " + columns
	}
	query := "SELECT " + columns + from + where + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list music tracks: %w", err)
	}
	defer rows.Close()

	tracks := []model.MusicTrack{}
	for rows.Next() {
		var t model.MusicTrack
		if f.PlayedBy > 0 {
			var lastPlayed string
			if err := scanMusicTrack(rows, &t, &t.PlayCount, &lastPlayed); err != nil {
				return nil, fmt.Errorf("scan music track: %w", err)
			}
			at, err := parsePlayedAt(lastPlayed)
			if err != nil {
				return nil, err
			}
			t.LastPlayedAt = &at
		} else if err := scanMusicTrack(rows, &t); err != nil {
			return nil, fmt.Errorf("scan music track: %w", err)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// CountTracksMatching counts the tracks ListTracks lists for f, all pages.
func (r *MusicRepo) CountTracksMatching(ctx context.Context, f MusicTrackFilter) (int, error) {
	from, args := f.from()
	where, whereArgs := f.where()
	args = append(args, whereArgs...)
	var n int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+from+where, args...).Scan(&n); err != nil {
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

// searchCond is the condition, and its arguments, that one of columns holds
// query, or that each of its words is in some column: clients search
// "title artist" as one text. A one-letter word must start a word there, or
// the B of "Artist B" would be found in "Album".
func searchCond(query string, columns ...string) (string, []any) {
	var args []any
	anyColumn := func(pattern string) string {
		var matches []string
		for _, column := range columns {
			matches = append(matches, "' ' || "+column+" LIKE ?")
			args = append(args, pattern)
		}
		return "(" + strings.Join(matches, " OR ") + ")"
	}

	phrase := anyColumn("%" + query + "%")
	var words []string
	for _, word := range strings.Fields(query) {
		word = strings.TrimFunc(word, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) })
		switch utf8.RuneCountInString(word) {
		case 0:
		case 1:
			words = append(words, anyColumn("% "+word+"%"))
		default:
			words = append(words, anyColumn("%"+word+"%"))
		}
	}
	if len(words) == 0 {
		return phrase, args
	}
	return "(" + phrase + " OR (" + strings.Join(words, " AND ") + "))", args
}

// qualityCond is the condition a track (as alias) meets for a quality
// filter: "lossless" codecs as ffprobe names them, or "hires": lossless above
// CD quality (24-bit, or more than 48 kHz; DSD reports 352.8 kHz and up).
// Any other quality matches every track ("").
func qualityCond(alias, quality string) string {
	lossless := fmt.Sprintf(`(%[1]s.codec IN ('flac', 'alac', 'ape', 'wavpack', 'tta', 'wmalossless', 'mlp', 'truehd')
		OR %[1]s.codec LIKE 'pcm\_%%' ESCAPE '\' OR %[1]s.codec LIKE 'dsd\_%%' ESCAPE '\')`, alias)
	switch quality {
	case "lossless":
		return lossless
	case "hires":
		return fmt.Sprintf("(%[2]s AND (%[1]s.bit_depth >= 24 OR %[1]s.sample_rate > 48000))", alias, lossless)
	}
	return ""
}

// starredCond matches the items of kind itemType (column id) that a user
// starred. It takes the user ID as its argument.
func starredCond(itemType, id string) string {
	return "EXISTS (SELECT 1 FROM music_favorites f WHERE f.user_id = ? AND f.item_type = '" + itemType + "' AND f.item_id = " + id + ")"
}

func whereClause(conds []string) string {
	if len(conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(conds, " AND ")
}
