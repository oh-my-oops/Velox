import { useState } from 'react'
import { LuDisc3, LuSearch } from 'react-icons/lu'
import {
  AlbumCard,
  AlbumTile,
  ArtistCard,
  NewPlaylistCard,
  PlaylistCard,
  PlaylistTile,
} from '@/components/music/MusicCards'
import { NewPlaylistModal } from '@/components/music/NewPlaylistModal'
import { TrackRow } from '@/components/music/TrackRow'
import { SectionHead, Shelf } from '@/components/music/ui'
import {
  useMusicAlbums,
  useMusicArtists,
  useMusicHistory,
  useMusicPlaylists,
  useMusicTracks,
} from '@/hooks/stores/useMusic'
import { usePageColor } from '@/hooks/useMusicPage'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { coverColor } from '@/lib/music/color'
import { useMusicStore } from '@/stores/music'
import type { MusicAlbum, MusicPlaylist } from '@/types/music'
import { EmptyState, Spinner, section } from './shared'

const QUICK_TILES = 8
const MOST_PLAYED = 6
const SHELF = 12
const SEARCH_SONGS = 5

type TileAlbum = Pick<MusicAlbum, 'id' | 'title' | 'cover'>
type Tile = { album: TileAlbum; playlist?: never } | { playlist: MusicPlaylist; album?: never }

// AllView is the "All" tab of the music home: quick access to what was
// played last, then a row of each kind. While searching, the matches of each
// kind.
export function AllView({ search }: { search: string }) {
  return search ? <SearchResults search={search} /> : <Home />
}

function Home() {
  const { t } = useTranslation('music')
  const playTracks = useMusicStore((s) => s.playTracks)
  const { data: history } = useMusicHistory('recent')
  const { data: most } = useMusicHistory('most_played')
  const newest = useMusicAlbums({ sort: 'added' })
  const { data: artists } = useMusicArtists()
  const { data: playlists = [] } = useMusicPlaylists()
  const { menu, modal } = useTrackMenu()
  const [hovered, setHovered] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  // The page takes the colour of the tile under the pointer.
  usePageColor(hovered)

  if (newest.isLoading) return <Spinner />
  const albums = newest.data?.pages[0]?.items ?? []
  if (albums.length === 0) {
    return (
      <div className={section}>
        <EmptyState icon={<LuDisc3 size={40} />} text={t('empty.library')} />
      </div>
    )
  }

  // Albums played last, then the playlists, then the albums added last.
  const tiles: Tile[] = []
  const seen = new Set<number>()
  const addAlbum = (album: TileAlbum) => {
    if (tiles.length >= QUICK_TILES || seen.has(album.id)) return
    seen.add(album.id)
    tiles.push({ album })
  }
  for (const tr of history?.pages[0]?.items ?? []) {
    addAlbum({ id: tr.album_id, title: tr.album_title, cover: tr.cover })
  }
  for (const playlist of playlists) {
    if (tiles.length < QUICK_TILES) tiles.push({ playlist })
  }
  for (const album of albums) addAlbum(album)

  const mostPlayed = most?.pages[0]?.items.slice(0, MOST_PLAYED) ?? []
  const hover = (color: string) => (on: boolean) => setHovered(on ? color : null)

  return (
    <>
      <section className="mt-1 px-6 @max-[600px]/main:px-4">
        <div className="grid grid-cols-2 gap-2 @min-[600px]/main:gap-x-3 @min-[800px]/main:grid-cols-4">
          {tiles.map((tile) =>
            tile.playlist ? (
              <PlaylistTile
                key={`p${tile.playlist.id}`}
                playlist={tile.playlist}
                onHover={hover(coverColor(tile.playlist.covers[0]))}
              />
            ) : (
              <AlbumTile
                key={`a${tile.album.id}`}
                album={tile.album}
                onHover={hover(coverColor(tile.album.cover))}
              />
            ),
          )}
        </div>
      </section>

      <section className={section}>
        <SectionHead title={t('home.newest')} to="?tab=albums" />
        <Shelf>
          {albums.slice(0, SHELF).map((album) => (
            <AlbumCard key={album.id} album={album} />
          ))}
        </Shelf>
      </section>

      {mostPlayed.length > 0 && (
        <section className={section}>
          <SectionHead title={t('history.mostPlayed')} to="?tab=history" />
          <div className="-mx-2 grid grid-cols-1 gap-x-6 @min-[800px]/main:grid-cols-2">
            {mostPlayed.map((track, i) => (
              <TrackRow
                key={track.id}
                track={track}
                onPlay={() => playTracks(mostPlayed, i)}
                rank={i + 1}
                aside={t('history.plays', { count: track.play_count ?? 0 })}
                menu={menu(track)}
              />
            ))}
          </div>
        </section>
      )}

      {(artists?.pages[0]?.items.length ?? 0) > 0 && (
        <section className={section}>
          <SectionHead title={t('home.artists')} to="?tab=artists" />
          <Shelf>
            {artists!.pages[0].items.slice(0, SHELF).map((artist) => (
              <ArtistCard key={artist.id} artist={artist} />
            ))}
          </Shelf>
        </section>
      )}

      <section className={section}>
        <SectionHead title={t('home.playlists')} to="?tab=playlists" />
        <Shelf>
          <NewPlaylistCard onClick={() => setCreating(true)} />
          {playlists.slice(0, SHELF).map((playlist) => (
            <PlaylistCard key={playlist.id} playlist={playlist} />
          ))}
        </Shelf>
      </section>

      {creating && <NewPlaylistModal onClose={() => setCreating(false)} />}
      {modal}
    </>
  )
}

function SearchResults({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const playTracks = useMusicStore((s) => s.playTracks)
  const tracks = useMusicTracks({ search })
  const albums = useMusicAlbums({ search })
  const artists = useMusicArtists({ search })
  const { menu, modal } = useTrackMenu()

  if (tracks.isLoading || albums.isLoading || artists.isLoading) return <Spinner />
  const songs = tracks.data?.pages[0]?.items.slice(0, SEARCH_SONGS) ?? []
  const albumList = albums.data?.pages[0]?.items ?? []
  const artistList = artists.data?.pages[0]?.items ?? []
  const q = `&q=${encodeURIComponent(search)}`
  if (songs.length + albumList.length + artistList.length === 0) {
    return (
      <div className={section}>
        <EmptyState icon={<LuSearch size={40} />} text={t('empty.search')} />
      </div>
    )
  }

  return (
    <>
      {songs.length > 0 && (
        <section className="mt-1 px-6 @max-[600px]/main:px-4">
          <SectionHead title={t('tabs.songs')} to={`?tab=songs${q}`} />
          <div className="-mx-2">
            {songs.map((track, i) => (
              <TrackRow
                key={track.id}
                track={track}
                onPlay={() => playTracks(songs, i)}
                menu={menu(track)}
              />
            ))}
          </div>
        </section>
      )}
      {albumList.length > 0 && (
        <section className={section}>
          <SectionHead title={t('tabs.albums')} to={`?tab=albums${q}`} />
          <Shelf>
            {albumList.slice(0, SHELF).map((album) => (
              <AlbumCard key={album.id} album={album} />
            ))}
          </Shelf>
        </section>
      )}
      {artistList.length > 0 && (
        <section className={section}>
          <SectionHead title={t('tabs.artists')} to={`?tab=artists${q}`} />
          <Shelf>
            {artistList.slice(0, SHELF).map((artist) => (
              <ArtistCard key={artist.id} artist={artist} />
            ))}
          </Shelf>
        </section>
      )}
      {modal}
    </>
  )
}
