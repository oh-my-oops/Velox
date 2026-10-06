import type { MusicTrack } from '@/types/music'

// formatTime renders seconds as m:ss, or h:mm:ss past an hour.
export function formatTime(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds || 0))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const ss = String(s % 60).padStart(2, '0')
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${ss}` : `${m}:${ss}`
}

// The lossless codecs as ffprobe names them, besides pcm_* and dsd_*. Keep in
// sync with qualityCond in the server's music repository.
const LOSSLESS = new Set(['flac', 'alac', 'ape', 'wavpack', 'tta', 'wmalossless', 'mlp', 'truehd'])

const CODEC_NAMES: Record<string, string> = {
  flac: 'FLAC',
  alac: 'ALAC',
  mp3: 'MP3',
  aac: 'AAC',
  opus: 'Opus',
  vorbis: 'Vorbis',
  ape: 'APE',
  wavpack: 'WavPack',
  tta: 'TTA',
  wmav1: 'WMA',
  wmav2: 'WMA',
  wmapro: 'WMA Pro',
  wmalossless: 'WMA Lossless',
}

export function isLossless(t: MusicTrack): boolean {
  return LOSSLESS.has(t.codec) || t.codec.startsWith('pcm_') || t.codec.startsWith('dsd_')
}

// isHiRes: lossless above CD quality (24-bit, or more than 48 kHz).
export function isHiRes(t: MusicTrack): boolean {
  return isLossless(t) && (t.bit_depth >= 24 || t.sample_rate > 48000)
}

// codecName names a track's codec the way players do: "FLAC", "PCM", "DSD64".
export function codecName(t: MusicTrack): string {
  if (t.codec.startsWith('pcm_')) return 'PCM'
  // ffprobe reports DSD at an eighth of its rate: DSD64 is 352.8 kHz.
  if (t.codec.startsWith('dsd_')) {
    return t.sample_rate > 0 ? `DSD${Math.round((t.sample_rate * 8) / 44100)}` : 'DSD'
  }
  return CODEC_NAMES[t.codec] ?? t.codec.toUpperCase()
}

// kHz renders 44100 as "44.1 kHz".
export function kHz(rate: number): string {
  return `${Number((rate / 1000).toFixed(1))} kHz`
}

// audioFormat sums up a track's audio: "FLAC · 24-bit / 96 kHz", "MP3 · 320 kbps".
export function audioFormat(t: MusicTrack): string {
  const name = codecName(t)
  if (t.codec.startsWith('dsd_')) return name
  let detail = ''
  if (isLossless(t)) {
    detail = [
      t.bit_depth > 0 ? `${t.bit_depth}-bit` : '',
      t.sample_rate > 0 ? kHz(t.sample_rate) : '',
    ]
      .filter(Boolean)
      .join(' / ')
  } else if (t.bitrate > 0) {
    detail = `${Math.round(t.bitrate / 1000)} kbps`
  }
  return detail ? `${name} · ${detail}` : name
}

// -6.2 → "−6.2 dB", 3 → "+3.0 dB".
export function formatDb(db: number): string {
  return `${db > 0 ? '+' : db < 0 ? '−' : ''}${Math.abs(db).toFixed(1)} dB`
}

const AGO: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 86400],
  ['month', 30 * 86400],
  ['week', 7 * 86400],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
]

// timeAgo renders a past date as "2 days ago" in the given language.
export function timeAgo(iso: string, lang: string): string {
  const seconds = (Date.now() - new Date(iso).getTime()) / 1000
  const rtf = new Intl.RelativeTimeFormat(lang, { numeric: 'auto' })
  for (const [unit, size] of AGO) {
    if (seconds >= size) return rtf.format(-Math.floor(seconds / size), unit)
  }
  return rtf.format(0, 'minute')
}
