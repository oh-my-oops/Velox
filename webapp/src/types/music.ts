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
  cover: ImageResource | null
  created_at: string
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

export interface MusicListParams {
  library_id?: number
  artist_id?: number
  album_id?: number
  search?: string
  sort?: string
  limit?: number
  offset?: number
}
