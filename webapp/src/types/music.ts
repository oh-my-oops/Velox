// Music library types (GET /api/music/...)

import type { ImageResource } from '@velox/shared/types'

export interface MusicArtist {
  id: number
  library_id: number
  name: string
  overview: string
  album_count: number
  track_count: number
  image: ImageResource | null
}

export interface MusicAlbum {
  id: number
  library_id: number
  title: string
  artist_id: number | null
  artist_name: string
  year: number
  genre: string
  track_count: number
  duration: number
  quality: '' | MusicQuality // the best of its tracks
  cover: ImageResource | null
  created_at: string
}

// The volume change that plays a track as loud as any other, alone or as part
// of its album. Gains in dB; peaks linear (1 = full scale, 0 = unknown).
export type EqFilterType = 'peaking' | 'lowshelf' | 'highshelf'

// One band of a parametric equalizer.
export interface EqFilter {
  type: EqFilterType
  freq: number // Hz
  gain: number // dB
  q: number
}

// A headphone with an EQ profile (AutoEq).
export interface Headphone {
  name: string
  source: string // who measured it
  rig?: string // the measurement rig, for sources with several
  path: string
}

export interface HeadphoneProfile {
  name: string
  preamp: number // dB; keeps the boosts from clipping
  filters: EqFilter[]
}

export interface MusicReplayGain {
  track_gain: number
  track_peak: number
  album_gain: number
  album_peak: number
}

export interface MusicTrack {
  id: number
  library_id: number
  title: string
  artist_id: number | null
  artist_name: string
  album_id: number
  album_title: string
  album_artist_name: string
  track_number: number
  disc_number: number
  duration: number
  year: number
  genre: string
  container: string
  codec: string
  bitrate: number
  sample_rate: number
  bit_depth: number
  channels: number
  file_size: number
  cover: ImageResource | null
  replaygain: MusicReplayGain | null
  created_at: string
  // The signed-in user's plays: history lists (sort recent / most_played),
  // album and playlist pages. Absent when 0.
  play_count?: number
  last_played_at?: string
}

export interface MusicAlbumDetail extends MusicAlbum {
  tracks: MusicTrack[]
}

export interface MusicArtistDetail extends MusicArtist {
  albums: MusicAlbum[]
  appears_on: MusicAlbum[]
}

export interface MusicPlaylist {
  id: number
  name: string
  track_count: number
  duration: number
  covers: ImageResource[]
  created_at: string
  updated_at: string
}

export interface MusicPlaylistItem extends MusicTrack {
  item_id: number
}

export interface MusicPlaylistDetail extends MusicPlaylist {
  tracks: MusicPlaylistItem[]
}

export interface MusicLyrics {
  source: 'file' | 'embedded' | 'lrclib'
  synced: boolean
  lines: { time: number; text: string }[]
}

// MusicQuality filters lists by audio quality: lossless codecs, or hires
// (lossless above CD quality).
export type MusicQuality = 'lossless' | 'hires'

export interface MusicListParams {
  library_id?: number
  artist_id?: number
  album_id?: number
  search?: string
  quality?: MusicQuality
  sort?: string
  limit?: number
  offset?: number
}
