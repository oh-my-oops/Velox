// Package musicerr holds the MUSIC:1xxxx error codes: albums, artists, tracks
// and playlists.
package musicerr

import (
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
)

// AlbumNotFound — 10001 404: no album with that ID, or the user may not see it.
func AlbumNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10001", "Album not found")
}

// ArtistNotFound — 10002 404.
func ArtistNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10002", "Artist not found")
}

// TrackNotFound — 10003 404.
func TrackNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10003", "Track not found")
}

// FileNotFound — 10004 404: the track's audio file is gone from disk.
func FileNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10004", "Audio file not found")
}

// PlaylistNotFound — 10005 404: no playlist with that ID belongs to the user.
func PlaylistNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10005", "Playlist not found")
}

// PlaylistItemNotFound — 10006 404: the playlist has no item with that ID.
func PlaylistItemNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10006", "This track is not in the playlist")
}

// InvalidPlaylistName — 10007 400: the name is empty or over 200 characters.
func InvalidPlaylistName() apperror.AppError {
	return apperror.BadRequest("MUSIC:10007", "Playlist name must be 1-200 characters")
}

// NoTracks — 10008 400: no track IDs were given.
func NoTracks() apperror.AppError {
	return apperror.BadRequest("MUSIC:10008", "Choose at least one track")
}

// UnknownTrack — 10009 400: a track ID doesn't exist, or the user may not see it.
func UnknownTrack() apperror.AppError {
	return apperror.BadRequest("MUSIC:10009", "Some of the tracks could not be found")
}

// InvalidPlaylistOrder — 10010 400: the new order doesn't list every item of
// the playlist exactly once, as when the client's copy is out of date.
func InvalidPlaylistOrder() apperror.AppError {
	return apperror.BadRequest("MUSIC:10010", "The playlist has changed. Reload it and try again.")
}

// UnsupportedAudioFormat — 10011 400: the stream format is neither the
// original nor "flac".
func UnsupportedAudioFormat() apperror.AppError {
	return apperror.BadRequest("MUSIC:10011", "Unsupported audio format")
}

// LyricsUnavailable — 10012 502: the track has no lyrics of its own and the
// online lyrics lookup failed. The next request looks up again.
func LyricsUnavailable() apperror.AppError {
	return apperror.New("MUSIC:10012", http.StatusBadGateway, "Lyrics could not be loaded. Try again later.")
}

// HeadphoneEQUnavailable — 10013 502: the list of headphone EQ profiles
// (AutoEq) or one of them could not be downloaded.
func HeadphoneEQUnavailable() apperror.AppError {
	return apperror.New("MUSIC:10013", http.StatusBadGateway, "Headphone EQ profiles could not be loaded. Try again later.")
}

// HeadphoneNotFound — 10014 404: AutoEq has no headphone at that path.
func HeadphoneNotFound() apperror.AppError {
	return apperror.NotFound("MUSIC:10014", "Headphone not found")
}
