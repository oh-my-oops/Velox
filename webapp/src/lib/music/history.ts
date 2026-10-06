import { api } from '@velox/shared/api'
import type { MusicTrack } from '@/types/music'

// A play counts once the track has played for half its length or four
// minutes (Last.fm's rule). Tracks under 30 seconds never count.
const MIN_TRACK_SECONDS = 30
const ENOUGH_SECONDS = 240
// Longer steps between time updates are seeks, not listening.
const MAX_STEP_SECONDS = 2

let trackId = 0
let duration = 0
let listened = 0
let lastTime = -1
let reported = false

// startListening begins counting a new play of a track. The track's own
// duration is used: a converted stream may not know its length.
export function startListening(track: MusicTrack) {
  trackId = track.id
  duration = track.duration
  listened = 0
  lastTime = -1
  reported = false
}

// heard counts the playback time since the last update, and reports the play
// to the listening history once it is long enough.
export function heard(time: number) {
  const step = time - lastTime
  if (lastTime >= 0 && step > 0 && step < MAX_STEP_SECONDS) listened += step
  lastTime = time
  if (reported || trackId === 0 || duration < MIN_TRACK_SECONDS) return
  if (listened >= Math.min(duration / 2, ENOUGH_SECONDS)) {
    reported = true
    // Best effort: a lost play isn't worth bothering the listener about.
    api.post(`/music/tracks/${trackId}/plays`).catch(() => {})
  }
}
