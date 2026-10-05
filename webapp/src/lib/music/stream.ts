import { api } from '@velox/shared/api'
import { getPlatform } from '@velox/shared/platform'
import type { MusicTrack } from '@/types/music'

// <audio> can't send an Authorization header, so stream URLs carry an api_key
// that lasts 6 hours instead of the 15-minute access token.
let streamKey: { value: string; expiresAt: number } | null = null
let pendingKey: Promise<string> | null = null

async function getStreamKey(): Promise<string> {
  if (streamKey && streamKey.expiresAt - Date.now() > 10 * 60 * 1000) return streamKey.value
  pendingKey ??= api
    .post<{ api_key: string; expires_in: number }>('/music/stream-key')
    .then((r) => {
      streamKey = { value: r.api_key, expiresAt: Date.now() + r.expires_in * 1000 }
      return r.api_key
    })
    .finally(() => {
      pendingKey = null
    })
  return pendingKey
}

export function clearStreamKey() {
  streamKey = null
}

// mimeType is the browser MIME type of a track's original file, or null for
// formats no browser plays (APE, WavPack, DSD, WMA, TTA).
function mimeType(t: MusicTrack): string | null {
  switch (t.codec) {
    case 'mp3':
      return 'audio/mpeg'
    case 'flac':
      return t.container === 'ogg' ? 'audio/ogg; codecs="flac"' : 'audio/flac'
    case 'aac':
      return t.container === 'aac' ? 'audio/aac' : 'audio/mp4; codecs="mp4a.40.2"'
    case 'alac':
      return 'audio/mp4; codecs="alac"'
    case 'opus':
      return 'audio/ogg; codecs="opus"'
    case 'vorbis':
      return 'audio/ogg; codecs="vorbis"'
  }
  if (t.codec.startsWith('pcm_')) {
    if (t.container === 'wav') return 'audio/wav'
    if (t.container === 'aiff') return 'audio/aiff'
  }
  return null
}

let probe: HTMLAudioElement | null = null

// needsTranscode tells whether this browser can't play the original file, so
// the server has to send a FLAC copy.
export function needsTranscode(t: MusicTrack): boolean {
  const mime = mimeType(t)
  if (!mime) return true
  probe ??= document.createElement('audio')
  return probe.canPlayType(mime) === ''
}

export async function streamUrl(t: MusicTrack, forceFlac = false): Promise<string> {
  const params = new URLSearchParams({ api_key: await getStreamKey() })
  if (forceFlac || needsTranscode(t)) params.set('format', 'flac')
  return `${getPlatform().getApiBaseUrl()}/music/tracks/${t.id}/stream?${params}`
}
