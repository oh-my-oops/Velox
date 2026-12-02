// Package streamerr holds the STREAM:1xxxx error codes: direct play, HLS
// playlists and segments, and their transcode sessions.
package streamerr

import (
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
)

// SegmentNotFound — 10001 404: the HLS segment is not on disk and the
// transcode did not produce it in time.
func SegmentNotFound() apperror.AppError {
	return apperror.NotFound("STREAM:10001", "Segment not found")
}

// TranscoderUnavailable — 10002 503: FFmpeg could not be started for the
// stream; a retry may work.
func TranscoderUnavailable() apperror.AppError {
	return apperror.New("STREAM:10002", http.StatusServiceUnavailable, "Transcoder failed to start")
}

// ABRDisabledForSession — 10003 409: adaptive bitrate HLS was asked for with a
// stream session ID. Its cache is shared by every viewer, so isolated sessions
// can't use it.
func ABRDisabledForSession() apperror.AppError {
	return apperror.Conflict("STREAM:10003", "Adaptive bitrate playback is disabled for isolated stream sessions")
}
