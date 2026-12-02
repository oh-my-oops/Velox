// Package audiotrackerr holds the AUDIO_TRACK:1xxxx error codes: the audio
// tracks of a media file.
package audiotrackerr

import "github.com/oh-my-oops/velox/internal/apperror"

// NotFound — 10001 404: no audio track with that ID, or not on that media file.
func NotFound() apperror.AppError {
	return apperror.NotFound("AUDIO_TRACK:10001", "Audio track not found")
}
