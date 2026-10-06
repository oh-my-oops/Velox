import { Link } from 'react-router'
import { LuListMusic, LuPlus } from 'react-icons/lu'
import { MusicCover } from './MusicCover'
import { EqBars, PlayFab, QualityBadge } from './ui'
import { useFetchMusicAlbum, useFetchMusicPlaylist } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import type { MusicAlbum, MusicArtist, MusicPlaylist } from '@/types/music'

const CARD_SIZES = '(max-width: 640px) 45vw, 200px'
const card = 'group relative block min-w-0 rounded-lg p-3 transition-colors hover:bg-white/7'
const cardTitle = 'mt-2.5 flex items-center gap-1.5 text-[15px] font-semibold text-white'
const cardSub = 'mt-1 line-clamp-2 text-[13px] leading-[1.4] text-fog-600'

// useAlbumPlayback plays an album from its card, or pauses it when it is
// the one playing.
function useAlbumPlayback(albumId: number) {
  const fetchAlbum = useFetchMusicAlbum()
  const playTracks = useMusicStore((s) => s.playTracks)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const current = useMusicStore((s) => s.queue[s.index]?.track.album_id === albumId)
  const playing = useMusicStore((s) => s.isPlaying) && current

  const play = async (e: React.MouseEvent) => {
    e.preventDefault()
    e.stopPropagation()
    if (current) return togglePlay()
    playTracks((await fetchAlbum(albumId)).tracks)
  }
  return { current, playing, play }
}

function usePlaylistPlayback(playlistId: number) {
  const fetchPlaylist = useFetchMusicPlaylist()
  const playTracks = useMusicStore((s) => s.playTracks)
  return async (e: React.MouseEvent) => {
    e.preventDefault()
    e.stopPropagation()
    playTracks((await fetchPlaylist(playlistId)).tracks)
  }
}

export function AlbumCard({
  album,
  showArtist = true,
}: {
  album: MusicAlbum
  showArtist?: boolean
}) {
  const { t } = useTranslation('music')
  const { current, playing, play } = useAlbumPlayback(album.id)
  const paused = useMusicStore((s) => !s.isPlaying)
  const sub = [album.year > 0 && album.year, showArtist && album.artist_name]
    .filter(Boolean)
    .join(' · ')

  return (
    <Link to={`/music/albums/${album.id}`} className={card}>
      <div className="relative">
        <MusicCover
          image={album.cover}
          alt={album.title}
          sizes={CARD_SIZES}
          className="w-full shadow-[0_8px_24px_rgb(0_0_0/0.5)]"
        />
        <PlayFab
          playing={playing}
          onClick={play}
          label={`${playing ? t('player.pause') : t('actions.play')} ${album.title}`}
          size="md"
          className={`absolute bottom-2 right-2 transition-[opacity,translate] duration-200 group-hover:translate-y-0 group-hover:opacity-100 ${
            playing ? 'translate-y-0 opacity-100' : 'translate-y-2 opacity-0'
          }`}
        />
      </div>
      <p className={cardTitle}>
        {current && <EqBars paused={paused} />}
        <span className="truncate">{album.title}</span>
      </p>
      <p className={cardSub}>
        <QualityBadge quality={album.quality} /> {sub}
      </p>
    </Link>
  )
}

// AlbumRow is an album in the list view of the albums tab.
export function AlbumRow({ album }: { album: MusicAlbum }) {
  const { t } = useTranslation('music')
  const current = useMusicStore((s) => s.queue[s.index]?.track.album_id === album.id)
  const paused = useMusicStore((s) => !s.isPlaying)
  const sub = [t('labels.album'), album.artist_name, album.year > 0 && album.year]
    .filter(Boolean)
    .join(' · ')
  return (
    <Link
      to={`/music/albums/${album.id}`}
      className="grid min-h-16 grid-cols-[48px_minmax(0,1fr)_auto] items-center gap-3 rounded px-2 transition-colors hover:bg-white/7"
    >
      <MusicCover image={album.cover} alt="" sizes="48px" className="w-12 !rounded" />
      <span className="min-w-0">
        <span className="flex items-center gap-2 text-[15px] text-white">
          {current && <EqBars paused={paused} />}
          <span className="truncate">{album.title}</span>
        </span>
        <span className="mt-0.5 block truncate text-[13px] text-fog-600">{sub}</span>
      </span>
      <QualityBadge quality={album.quality} />
    </Link>
  )
}

export function ArtistCard({ artist }: { artist: MusicArtist }) {
  const { t } = useTranslation('music')
  return (
    <Link to={`/music/artists/${artist.id}`} className={`${card} text-center`}>
      <MusicCover
        image={artist.image}
        alt={artist.name}
        sizes={CARD_SIZES}
        kind="artist"
        className="w-full shadow-[0_8px_24px_rgb(0_0_0/0.5)]"
      />
      <p className={`${cardTitle} justify-center`}>
        <span className="truncate">{artist.name}</span>
      </p>
      <p className={cardSub}>
        {t('labels.artist')} ·{' '}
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
  sizes = CARD_SIZES,
}: {
  playlist: MusicPlaylist
  className?: string
  sizes?: string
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
    return <MusicCover image={covers[0]} alt={playlist.name} sizes={sizes} className={className} />
  }
  return (
    <div className={`grid aspect-square grid-cols-2 overflow-hidden rounded-md ${className}`}>
      {covers.slice(0, 4).map((cover, i) => (
        <MusicCover key={i} image={cover} alt="" sizes="120px" className="!rounded-none" />
      ))}
    </div>
  )
}

export function PlaylistCard({ playlist }: { playlist: MusicPlaylist }) {
  const { t } = useTranslation('music')
  const play = usePlaylistPlayback(playlist.id)
  return (
    <Link to={`/music/playlists/${playlist.id}`} className={card}>
      <div className="relative">
        <PlaylistCover playlist={playlist} className="w-full shadow-[0_8px_24px_rgb(0_0_0/0.5)]" />
        {playlist.track_count > 0 && (
          <PlayFab
            playing={false}
            onClick={play}
            label={`${t('actions.play')} ${playlist.name}`}
            size="md"
            className="absolute bottom-2 right-2 translate-y-2 opacity-0 transition-[opacity,translate] duration-200 group-hover:translate-y-0 group-hover:opacity-100"
          />
        )}
      </div>
      <p className={cardTitle}>
        <span className="truncate">{playlist.name}</span>
      </p>
      <p className={cardSub}>
        {t('labels.playlist')} · {t('count.songs', { count: playlist.track_count })}
      </p>
    </Link>
  )
}

export function NewPlaylistCard({ onClick }: { onClick: () => void }) {
  const { t } = useTranslation('music')
  return (
    <button onClick={onClick} className={`${card} text-left`}>
      <div className="grid aspect-square w-full place-items-center rounded-md bg-[#2a2a2a] text-fog-600">
        <LuPlus size={40} />
      </div>
      <p className={cardTitle}>
        <span className="truncate">{t('actions.newPlaylist')}</span>
      </p>
      <p className={cardSub}>{t('playlist.create')}</p>
    </button>
  )
}

const tile =
  'group flex h-14 items-center overflow-hidden rounded bg-white/7 pr-2 transition-colors hover:bg-white/12 @min-[600px]/main:h-16 @min-[600px]/main:gap-3 @min-[600px]/main:pr-2.5'
const tileArt =
  'h-14 w-14 shrink-0 !rounded-none shadow-[0_8px_24px_rgb(0_0_0/0.5)] mr-2.5 @min-[600px]/main:mr-0 @min-[600px]/main:h-16 @min-[600px]/main:w-16'
const tileTitle =
  'line-clamp-2 min-w-0 flex-1 text-[13px] font-bold leading-[1.25] text-white @min-[600px]/main:text-sm'

// AlbumTile is a quick-access tile of the music home.
export function AlbumTile({
  album,
  onHover,
}: {
  album: Pick<MusicAlbum, 'id' | 'title' | 'cover'>
  onHover?: (hovered: boolean) => void
}) {
  const { t } = useTranslation('music')
  const { current, playing, play } = useAlbumPlayback(album.id)
  const paused = useMusicStore((s) => !s.isPlaying)
  return (
    <Link
      to={`/music/albums/${album.id}`}
      className={tile}
      onMouseEnter={() => onHover?.(true)}
      onMouseLeave={() => onHover?.(false)}
    >
      <MusicCover image={album.cover} alt="" sizes="64px" className={tileArt} />
      <span className={tileTitle}>{album.title}</span>
      <span className="relative grid h-8 w-8 shrink-0 place-items-center">
        {current && (
          <span className="@min-[600px]/main:group-hover:invisible">
            <EqBars paused={paused} />
          </span>
        )}
        <span className="absolute inset-0 hidden @min-[600px]/main:block">
          <PlayFab
            playing={playing}
            onClick={play}
            label={`${playing ? t('player.pause') : t('actions.play')} ${album.title}`}
            size="xs"
            className="opacity-0 transition-opacity group-hover:opacity-100"
          />
        </span>
      </span>
    </Link>
  )
}

export function PlaylistTile({
  playlist,
  onHover,
}: {
  playlist: MusicPlaylist
  onHover?: (hovered: boolean) => void
}) {
  const { t } = useTranslation('music')
  const play = usePlaylistPlayback(playlist.id)
  return (
    <Link
      to={`/music/playlists/${playlist.id}`}
      className={tile}
      onMouseEnter={() => onHover?.(true)}
      onMouseLeave={() => onHover?.(false)}
    >
      <PlaylistCover playlist={playlist} sizes="64px" className={tileArt} />
      <span className={tileTitle}>{playlist.name}</span>
      <span className="relative grid h-8 w-8 shrink-0 place-items-center">
        {playlist.track_count > 0 && (
          <span className="absolute inset-0 hidden @min-[600px]/main:block">
            <PlayFab
              playing={false}
              onClick={play}
              label={`${t('actions.play')} ${playlist.name}`}
              size="xs"
              className="opacity-0 transition-opacity group-hover:opacity-100"
            />
          </span>
        )}
      </span>
    </Link>
  )
}
