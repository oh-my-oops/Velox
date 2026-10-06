import { useAudioSettings } from '@/stores/audioSettings'
import type { MusicTrack } from '@/types/music'

// ReplayGain raises a track by at most this much: more would make a quiet
// recording's hiss loud.
const MAX_GAIN_DB = 15

export interface AppliedGain {
  source: 'track' | 'album'
  db: number // preamp, clipping prevention and the limit included
}

// replayGain is the volume change for a track, null when ReplayGain is off or
// the track has no data (it then plays unchanged). neighbours are the tracks
// before and after it in the queue: in auto mode a track played among others
// of its album gets the album gain, so the album keeps its quiet and loud
// songs.
export function replayGain(
  track: MusicTrack,
  neighbours: (MusicTrack | undefined)[],
): AppliedGain | null {
  const { replayGain: mode, preamp, preventClipping } = useAudioSettings.getState()
  const rg = track.replaygain
  if (mode === 'off' || !rg) return null
  const source =
    mode !== 'auto'
      ? mode
      : neighbours.some((n) => n?.album_id === track.album_id)
        ? 'album'
        : 'track'
  const gain = source === 'album' ? rg.album_gain : rg.track_gain
  const peak = source === 'album' ? rg.album_peak : rg.track_peak
  let db = Math.min(gain + preamp, MAX_GAIN_DB)
  if (preventClipping && peak > 0) db = Math.min(db, -20 * Math.log10(peak))
  return { source, db }
}

export function linear(gain: AppliedGain | null): number {
  return gain ? 10 ** (gain.db / 20) : 1
}
