// Package livetverr holds the LIVETV:1xxxx error codes: IPTV playlists,
// channels and the stream proxy.
package livetverr

import (
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
)

// ChannelNotFound — 10001 404: no active, visible channel with that ID.
func ChannelNotFound() apperror.AppError {
	return apperror.NotFound("LIVETV:10001", "Channel not found")
}

// PlaylistNotFound — 10002 404: no IPTV playlist with that ID.
func PlaylistNotFound() apperror.AppError {
	return apperror.NotFound("LIVETV:10002", "Playlist not found")
}

// NoStreamURL — 10003 502: the channel has no stream address.
func NoStreamURL() apperror.AppError {
	return apperror.New("LIVETV:10003", http.StatusBadGateway, "This channel has no stream")
}

// InvalidStreamURL — 10004 400: the channel's stream address can't be requested.
func InvalidStreamURL() apperror.AppError {
	return apperror.BadRequest("LIVETV:10004", "This channel's stream address is invalid")
}

// LinkExpired — 10005 403: the signed proxy link is past its expiry.
func LinkExpired() apperror.AppError {
	return apperror.Forbidden("LIVETV:10005", "This stream link has expired")
}

// LinkInvalid — 10006 403: the proxy link's signature doesn't match.
func LinkInvalid() apperror.AppError {
	return apperror.Forbidden("LIVETV:10006", "This stream link is invalid")
}

// SourceUnavailable — 10007 502: the channel's source can't be reached, or its
// answer can't be read.
func SourceUnavailable() apperror.AppError {
	return apperror.New("LIVETV:10007", http.StatusBadGateway, "Could not load the channel stream")
}

// SourceError — 10008 4xx/5xx: the channel's source answered with this error
// status, which is passed on. A 401 goes out as 502: clients take a 401 as an
// expired Velox session.
func SourceError(status int) apperror.AppError {
	if status == http.StatusUnauthorized {
		status = http.StatusBadGateway
	}
	return apperror.New("LIVETV:10008", status, "The channel source returned an error")
}
