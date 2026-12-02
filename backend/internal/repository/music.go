package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
)

// MusicRepo owns the music_artists / music_albums / music_tracks aggregate.
// Scanner writes live here; list/detail reads are in music_query.go.
type MusicRepo struct {
	db DBTX
}

func NewMusicRepo(db DBTX) *MusicRepo {
	return &MusicRepo{db: db}
}

// MusicTrackFile is the part of a track row the scanner needs to tell whether
// a file changed, and to match a vanished file against its renamed copy.
type MusicTrackFile struct {
	ID       int64
	Size     int64
	Mtime    int64
	Title    string
	Duration float64
}

// ListTrackFiles returns every track of a library keyed by file path.
func (r *MusicRepo) ListTrackFiles(ctx context.Context, libraryID int64) (map[string]MusicTrackFile, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, file_path, file_size, file_mtime, title, duration
		FROM music_tracks WHERE library_id = ?`, libraryID)
	if err != nil {
		return nil, fmt.Errorf("list music track files: %w", err)
	}
	defer rows.Close()

	files := make(map[string]MusicTrackFile)
	for rows.Next() {
		var path string
		var f MusicTrackFile
		if err := rows.Scan(&f.ID, &path, &f.Size, &f.Mtime, &f.Title, &f.Duration); err != nil {
			return nil, fmt.Errorf("scan music track file: %w", err)
		}
		files[path] = f
	}
	return files, rows.Err()
}

// UpsertArtist returns the id of the artist with this name key, creating the
// row if needed. An existing artist keeps its name; a missing MusicBrainz id
// is filled in.
func (r *MusicRepo) UpsertArtist(ctx context.Context, libraryID int64, name, nameKey, mbid string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO music_artists (library_id, name, name_key, musicbrainz_id)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (library_id, name_key) DO UPDATE SET
			musicbrainz_id = CASE WHEN music_artists.musicbrainz_id = '' THEN excluded.musicbrainz_id ELSE music_artists.musicbrainz_id END
		RETURNING id`,
		libraryID, name, nameKey, mbid,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert music artist %q: %w", name, err)
	}
	return id, nil
}

// UpsertAlbum returns the id and current cover path of the album with this
// key, creating it if needed. Year, genre, MusicBrainz id and artist are only
// filled in while still empty, so the first tagged track wins.
func (r *MusicRepo) UpsertAlbum(ctx context.Context, a *model.MusicAlbum, albumKey string) (int64, string, error) {
	var id int64
	var coverPath string
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO music_albums (library_id, artist_id, title, album_key, year, genre, musicbrainz_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (library_id, album_key) DO UPDATE SET
			artist_id      = COALESCE(music_albums.artist_id, excluded.artist_id),
			year           = CASE WHEN music_albums.year = 0 THEN excluded.year ELSE music_albums.year END,
			genre          = CASE WHEN music_albums.genre = '' THEN excluded.genre ELSE music_albums.genre END,
			musicbrainz_id = CASE WHEN music_albums.musicbrainz_id = '' THEN excluded.musicbrainz_id ELSE music_albums.musicbrainz_id END
		RETURNING id, cover_path`,
		a.LibraryID, a.ArtistID, a.Title, albumKey, a.Year, a.Genre, a.MusicBrainzID,
	).Scan(&id, &coverPath)
	if err != nil {
		return 0, "", fmt.Errorf("upsert music album %q: %w", a.Title, err)
	}
	return id, coverPath, nil
}

// UpsertTrack inserts or updates the row for t.FilePath and returns its id.
func (r *MusicRepo) UpsertTrack(ctx context.Context, t *model.MusicTrack) (int64, error) {
	var id int64
	rg := t.ReplayGainTags
	// A changed file is analyzed again (LoudnessAnalyzer); an unchanged one
	// keeps its measurement, also on a forced scan.
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO music_tracks (
			library_id, album_id, artist_id, title, artist_name, track_number, disc_number,
			duration, year, genre, file_path, file_size, file_mtime, container, codec,
			bitrate, sample_rate, bit_depth, channels, embedded_lyrics,
			rg_track_gain, rg_track_peak, rg_album_gain, rg_album_peak
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (file_path) DO UPDATE SET
			measured_lufs   = CASE WHEN `+unchangedFile+` THEN measured_lufs END,
			measured_peak   = CASE WHEN `+unchangedFile+` THEN measured_peak END,
			measured_at     = CASE WHEN `+unchangedFile+` THEN measured_at END,
			rg_track_gain   = excluded.rg_track_gain,
			rg_track_peak   = excluded.rg_track_peak,
			rg_album_gain   = excluded.rg_album_gain,
			rg_album_peak   = excluded.rg_album_peak,
			library_id      = excluded.library_id,
			album_id        = excluded.album_id,
			artist_id       = excluded.artist_id,
			title           = excluded.title,
			artist_name     = excluded.artist_name,
			track_number    = excluded.track_number,
			disc_number     = excluded.disc_number,
			duration        = excluded.duration,
			year            = excluded.year,
			genre           = excluded.genre,
			file_size       = excluded.file_size,
			file_mtime      = excluded.file_mtime,
			container       = excluded.container,
			codec           = excluded.codec,
			bitrate         = excluded.bitrate,
			sample_rate     = excluded.sample_rate,
			bit_depth       = excluded.bit_depth,
			channels        = excluded.channels,
			embedded_lyrics = excluded.embedded_lyrics,
			updated_at      = CURRENT_TIMESTAMP
		RETURNING id`,
		t.LibraryID, t.AlbumID, t.ArtistID, t.Title, t.ArtistName, t.TrackNumber, t.DiscNumber,
		t.Duration, t.Year, t.Genre, t.FilePath, t.FileSize, t.FileMtime, t.Container, t.Codec,
		t.Bitrate, t.SampleRate, t.BitDepth, t.Channels, t.EmbeddedLyrics,
		rg.TrackGain, rg.TrackPeak, rg.AlbumGain, rg.AlbumPeak,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert music track %q: %w", t.FilePath, err)
	}
	return id, nil
}

// SetAlbumCover stores the cover image path of an album.
func (r *MusicRepo) SetAlbumCover(ctx context.Context, albumID int64, coverPath string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE music_albums SET cover_path = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		coverPath, albumID)
	if err != nil {
		return fmt.Errorf("set album %d cover: %w", albumID, err)
	}
	return checkRowsAffected(res)
}

// MarkFolderCompilations hands folder-grouped albums (album_key "dir:…", i.e.
// no album artist tag) that hold tracks by more than one artist to the
// Various Artists artist.
func (r *MusicRepo) MarkFolderCompilations(ctx context.Context, libraryID, variousID int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE music_albums SET artist_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE library_id = ?
		  AND album_key LIKE 'dir:%'
		  AND artist_id IS NOT ?
		  AND (SELECT COUNT(DISTINCT t.artist_id) FROM music_tracks t WHERE t.album_id = music_albums.id) > 1`,
		variousID, libraryID, variousID)
	if err != nil {
		return fmt.Errorf("mark folder compilations: %w", err)
	}
	return nil
}

// MovePlaylistItems points every playlist entry of one track at another, so a
// renamed file keeps its place in playlists before the old row is deleted.
func (r *MusicRepo) MovePlaylistItems(ctx context.Context, fromTrackID, toTrackID int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE music_playlist_tracks SET track_id = ? WHERE track_id = ?`,
		toTrackID, fromTrackID); err != nil {
		return fmt.Errorf("move playlist items %d -> %d: %w", fromTrackID, toTrackID, err)
	}
	return nil
}

// DeleteTracks removes tracks by id. Playlist entries cascade.
func (r *MusicRepo) DeleteTracks(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	query := `DELETE FROM music_tracks WHERE id IN (?` + strings.Repeat(",?", len(ids)-1) + `)`
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("delete music tracks: %w", err)
	}
	return nil
}

// DeleteOrphans removes albums without tracks, then artists without albums or
// tracks. It returns the ids of the deleted albums and artists so the caller
// can remove their images.
func (r *MusicRepo) DeleteOrphans(ctx context.Context, libraryID int64) (albumIDs, artistIDs []int64, err error) {
	albumIDs, err = r.deleteReturningIDs(ctx, `
		DELETE FROM music_albums
		WHERE library_id = ?
		  AND NOT EXISTS (SELECT 1 FROM music_tracks t WHERE t.album_id = music_albums.id)
		RETURNING id`, libraryID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete orphan albums: %w", err)
	}
	artistIDs, err = r.deleteReturningIDs(ctx, `
		DELETE FROM music_artists
		WHERE library_id = ?
		  AND NOT EXISTS (SELECT 1 FROM music_albums al WHERE al.artist_id = music_artists.id)
		  AND NOT EXISTS (SELECT 1 FROM music_tracks t WHERE t.artist_id = music_artists.id)
		RETURNING id`, libraryID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete orphan artists: %w", err)
	}
	return albumIDs, artistIDs, nil
}

func (r *MusicRepo) deleteReturningIDs(ctx context.Context, query string, args ...any) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// TrackLyrics is the stored lyrics state of one track.
type TrackLyrics struct {
	Embedded  string
	Fetched   string
	FetchedAt *time.Time
}

// GetTrackLyrics returns the embedded and online lyrics stored for a track.
func (r *MusicRepo) GetTrackLyrics(ctx context.Context, trackID int64) (*TrackLyrics, error) {
	l := &TrackLyrics{}
	err := r.db.QueryRowContext(ctx,
		`SELECT embedded_lyrics, fetched_lyrics, lyrics_fetched_at FROM music_tracks WHERE id = ?`,
		trackID,
	).Scan(&l.Embedded, &l.Fetched, &l.FetchedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get track %d lyrics: %w", trackID, err)
	}
	return l, nil
}

// SaveFetchedLyrics stores the result of an online lyrics lookup. An empty
// text still records the lookup so it isn't repeated on every request.
func (r *MusicRepo) SaveFetchedLyrics(ctx context.Context, trackID int64, text string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE music_tracks SET fetched_lyrics = ?, lyrics_fetched_at = CURRENT_TIMESTAMP WHERE id = ?`,
		text, trackID)
	if err != nil {
		return fmt.Errorf("save track %d lyrics: %w", trackID, err)
	}
	return checkRowsAffected(res)
}

// MusicArtistLookup is an artist waiting for an online metadata lookup.
type MusicArtistLookup struct {
	ID          int64
	Name        string
	MBID        string
	HasImage    bool
	HasOverview bool
}

// ArtistsToLookUp lists the listed artists (see listedArtist) of a library
// not yet looked up online, or all of them when force is set. The Unknown
// Artist and Various Artists placeholders are left out.
func (r *MusicRepo) ArtistsToLookUp(ctx context.Context, libraryID int64, force bool) ([]MusicArtistLookup, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ar.id, ar.name, ar.musicbrainz_id, ar.image_path != '', ar.overview != ''
		FROM music_artists ar
		WHERE ar.library_id = ?
		  AND (? OR ar.metadata_checked_at IS NULL)
		  AND LOWER(ar.name) NOT IN (LOWER(?), LOWER(?))
		  AND `+listedArtist+`
		ORDER BY ar.id`,
		libraryID, force, model.UnknownArtist, model.VariousArtists, model.VariousArtists)
	if err != nil {
		return nil, fmt.Errorf("list artists to look up: %w", err)
	}
	defer rows.Close()

	var artists []MusicArtistLookup
	for rows.Next() {
		var a MusicArtistLookup
		if err := rows.Scan(&a.ID, &a.Name, &a.MBID, &a.HasImage, &a.HasOverview); err != nil {
			return nil, fmt.Errorf("scan artist to look up: %w", err)
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

// SaveArtistLookup records an artist's online lookup, filling only the MBID,
// image and overview that are still empty.
func (r *MusicRepo) SaveArtistLookup(ctx context.Context, id int64, mbid, imagePath, overview string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE music_artists SET
			musicbrainz_id      = CASE WHEN musicbrainz_id = '' THEN ? ELSE musicbrainz_id END,
			image_path          = CASE WHEN image_path = '' THEN ? ELSE image_path END,
			overview            = CASE WHEN overview = '' THEN ? ELSE overview END,
			metadata_checked_at = CURRENT_TIMESTAMP,
			updated_at          = CURRENT_TIMESTAMP
		WHERE id = ?`,
		mbid, imagePath, overview, id)
	if err != nil {
		return fmt.Errorf("save artist %d lookup: %w", id, err)
	}
	return nil
}

// MusicAlbumLookup is an album waiting for an online cover lookup.
type MusicAlbumLookup struct {
	ID         int64
	Title      string
	ArtistName string
	MBID       string
}

// AlbumsToLookUp lists the coverless albums of a library not yet looked up
// online, or all coverless ones when force is set. Albums by Unknown Artist
// are left out: there is nothing to search with.
func (r *MusicRepo) AlbumsToLookUp(ctx context.Context, libraryID int64, force bool) ([]MusicAlbumLookup, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT al.id, al.title, a.name, al.musicbrainz_id
		FROM music_albums al
		JOIN music_artists a ON a.id = al.artist_id
		WHERE al.library_id = ? AND al.cover_path = ''
		  AND (? OR al.metadata_checked_at IS NULL)
		  AND LOWER(a.name) != LOWER(?)
		ORDER BY al.id`,
		libraryID, force, model.UnknownArtist)
	if err != nil {
		return nil, fmt.Errorf("list albums to look up: %w", err)
	}
	defer rows.Close()

	var albums []MusicAlbumLookup
	for rows.Next() {
		var a MusicAlbumLookup
		if err := rows.Scan(&a.ID, &a.Title, &a.ArtistName, &a.MBID); err != nil {
			return nil, fmt.Errorf("scan album to look up: %w", err)
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

// MarkAlbumLookedUp records an album's online cover lookup.
func (r *MusicRepo) MarkAlbumLookedUp(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE music_albums SET metadata_checked_at = CURRENT_TIMESTAMP WHERE id = ?`, id); err != nil {
		return fmt.Errorf("mark album %d looked up: %w", id, err)
	}
	return nil
}
