import { Link } from 'react-router'
import { LuListMusic, LuPlay } from 'react-icons/lu'
import { MusicCover } from './MusicCover'
import { useFetchMusicAlbum } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import type { MusicAlbum, MusicArtist, MusicPlaylist } from '@/types/music'

const CARD_SIZES = '(max-width: 640px) 45vw, (max-width: 1280px) 22vw, 240px'

export function AlbumCard({
  album,
  showArtist = true,
}: {
  album: MusicAlbum
  showArtist?: boolean
}) {
  const { t } = useTranslation('music')
  const fetchAlbum = useFetchMusicAlbum()
  const playTracks = useMusicStore((s) => s.playTracks)

  const play = async (e: React.MouseEvent) => {
    e.preventDefault()
    const detail = await fetchAlbum(album.id)
    playTracks(detail.tracks)
  }

  return (
    <Link to={`/music/albums/${album.id}`} className="group block min-w-0">
      <div className="relative">
        <MusicCover image={album.cover} alt={album.title} sizes={CARD_SIZES} />
        <button
          onClick={play}
          aria-label={t('actions.play')}
          className="absolute bottom-2 right-2 flex h-11 w-11 translate-y-1 items-center justify-center rounded-full bg-crimson-500 text-white opacity-0 shadow-lg transition-all hover:scale-105 group-hover:translate-y-0 group-hover:opacity-100"
        >
          <LuPlay size={20} className="ml-0.5 fill-white" />
        </button>
      </div>
      <p className="mt-2 truncate text-sm font-medium text-white">{album.title}</p>
      <p className="truncate text-xs text-fog-500">
        {[showArtist && album.artist_name, album.year > 0 && album.year]
          .filter(Boolean)
          .join(' · ')}
      </p>
    </Link>
  )
}

export function ArtistCard({ artist }: { artist: MusicArtist }) {
  const { t } = useTranslation('music')
  return (
    <Link to={`/music/artists/${artist.id}`} className="group block min-w-0 text-center">
      <MusicCover
        image={artist.image}
        alt={artist.name}
        sizes={CARD_SIZES}
        kind="artist"
        className="transition-transform duration-300 group-hover:scale-[1.03]"
      />
      <p className="mt-2 truncate text-sm font-medium text-white">{artist.name}</p>
      <p className="truncate text-xs text-fog-500">
        {artist.album_count > 0
          ? t('count.albums', { count: artist.album_count })
          : t('count.songs', { count: artist.track_count })}
      </p>
    </Link>
  )
}

// PlaylistCover shows the first album covers of a playlist as a 2×2 mosaic.
export function PlaylistCover({
  playlist,
  className = '',
}: {
  playlist: MusicPlaylist
  className?: string
}) {
  const covers = playlist.covers
  if (covers.length === 0) {
    return (
      <div
        className={`flex aspect-square items-center justify-center rounded-md bg-ink-300 text-fog-500 ${className}`}
      >
        <LuListMusic className="h-1/3 w-1/3" />
      </div>
    )
  }
  if (covers.length < 4) {
    return (
      <MusicCover image={covers[0]} alt={playlist.name} sizes={CARD_SIZES} className={className} />
    )
  }
  return (
    <div className={`grid aspect-square grid-cols-2 overflow-hidden rounded-md ${className}`}>
      {covers.slice(0, 4).map((cover, i) => (
        <MusicCover
          key={i}
          image={cover}
          alt=""
          sizes="(max-width: 640px) 25vw, 120px"
          className="!rounded-none"
        />
      ))}
    </div>
  )
}

export function PlaylistCard({ playlist }: { playlist: MusicPlaylist }) {
  const { t } = useTranslation('music')
  return (
    <Link to={`/music/playlists/${playlist.id}`} className="group block min-w-0">
      <PlaylistCover playlist={playlist} className="transition-opacity group-hover:opacity-90" />
      <p className="mt-2 truncate text-sm font-medium text-white">{playlist.name}</p>
      <p className="truncate text-xs text-fog-500">
        {t('count.songs', { count: playlist.track_count })}
      </p>
    </Link>
  )
}
