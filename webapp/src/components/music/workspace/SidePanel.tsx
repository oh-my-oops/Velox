import { Link } from 'react-router'
import { LuCirclePlus, LuX } from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { ResponsiveImage } from '@/components/ResponsiveImage'
import { FormatButton, SignalPath } from '../FormatInfo'
import { LyricsView } from '../LyricsView'
import { MusicCover } from '../MusicCover'
import { QueueView } from '../QueueView'
import { TrackRow } from '../TrackRow'
import { iconButton } from '../ui'
import { useMusicArtist, useMusicLyrics } from '@/hooks/stores/useMusic'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { coverColor } from '@/lib/music/color'
import { useMusicStore } from '@/stores/music'
import type { MusicTrack } from '@/types/music'

const head = 'flex min-h-14 items-center gap-1 pb-1 pl-4 pr-3 pt-3'
const body =
  'min-h-0 flex-1 overflow-y-auto px-4 pb-4 pt-1 [scrollbar-color:var(--color-ink-400)_transparent] [scrollbar-width:thin]'
const card = 'mt-4 overflow-hidden rounded-lg'
const cardHead =
  'flex items-center justify-between gap-2 px-4 pb-2 pt-3.5 text-[15px] font-bold text-white'
const cardLink =
  'shrink-0 whitespace-nowrap text-[13px] font-bold text-fog-600 hover:text-white hover:underline'

// SidePanel shows, on the right of the music pages, what is playing (with
// its lyrics, its artist, the next song and the signal path) or the queue.
export function SidePanel() {
  const { t } = useTranslation('music')
  const side = useMusicStore((s) => s.side)
  const setSide = useMusicStore((s) => s.setSide)
  const track = useMusicStore((s) => s.queue[s.index]?.track)
  if (!track) return null

  const close = (
    <button
      onClick={() => setSide(null)}
      aria-label={t('player.close')}
      title={t('player.close')}
      className={iconButton}
    >
      <LuX size={18} />
    </button>
  )

  return (
    <aside
      aria-label={side === 'queue' ? t('side.queue') : t('player.nowPlaying')}
      style={{ '--np-c': coverColor(track.cover) } as React.CSSProperties}
      className="music-np hidden min-h-0 flex-col overflow-hidden rounded-lg bg-[#121212] lg:flex"
    >
      {side === 'queue' ? (
        <>
          <header className={head}>
            <h2 className="flex-1 text-base font-bold text-white">{t('side.queue')}</h2>
            {close}
          </header>
          <div className={body}>
            <QueueView />
          </div>
        </>
      ) : (
        <NowPlayingSide track={track} close={close} />
      )}
    </aside>
  )
}

function NowPlayingSide({ track, close }: { track: MusicTrack; close: React.ReactNode }) {
  const { t } = useTranslation('music')
  const setSide = useMusicStore((s) => s.setSide)
  const setNowPlaying = useMusicStore((s) => s.setNowPlaying)
  const jumpTo = useMusicStore((s) => s.jumpTo)
  const queue = useMusicStore((s) => s.queue)
  const nextIndex = useMusicStore((s) =>
    s.index + 1 < s.queue.length ? s.index + 1 : s.repeat === 'all' && s.queue.length > 1 ? 0 : -1,
  )
  const next = queue[nextIndex]?.track
  const { data: lyrics } = useMusicLyrics(track.id)
  const { data: artist } = useMusicArtist(track.artist_id ?? 0)
  const { menu, addToPlaylist, modal } = useTrackMenu()

  return (
    <>
      <header className={head}>
        <Link
          to={`/music/albums/${track.album_id}`}
          className="min-w-0 truncate text-base font-bold text-white hover:underline"
        >
          {track.album_title}
        </Link>
        <span className="flex-1" />
        <ActionMenu items={menu(track)} size={18} />
        {close}
      </header>

      <div className={body}>
        <button
          onClick={() => setNowPlaying('lyrics')}
          aria-label={t('player.open')}
          className="block w-full"
        >
          <MusicCover
            image={track.cover}
            alt={track.album_title}
            sizes="320px"
            className="w-full !rounded-lg"
          />
        </button>

        <div className="mt-4 flex items-center gap-3">
          <div className="min-w-0 flex-1">
            <Link
              to={`/music/albums/${track.album_id}`}
              className="block truncate text-2xl font-extrabold leading-[1.2] tracking-[-0.02em] text-white hover:underline"
            >
              {track.title}
            </Link>
            {track.artist_id ? (
              <Link
                to={`/music/artists/${track.artist_id}`}
                className="mt-0.5 block truncate text-[15px] text-fog-600 hover:text-white hover:underline"
              >
                {track.artist_name}
              </Link>
            ) : (
              <p className="mt-0.5 truncate text-[15px] text-fog-600">{track.artist_name}</p>
            )}
          </div>
          <button
            onClick={() => addToPlaylist([track.id])}
            aria-label={t('actions.addToPlaylist')}
            title={t('actions.addToPlaylist')}
            className={iconButton}
          >
            <LuCirclePlus size={22} />
          </button>
        </div>
        <FormatButton
          track={track}
          onClick={() => setNowPlaying('audio')}
          className="-ml-2.5 mt-2 text-fog-600"
        />

        {lyrics && (
          <section className={`${card} music-lyrics-card`}>
            <div className={cardHead}>
              {t('player.lyrics')}
              <button onClick={() => setNowPlaying('lyrics')} className={cardLink}>
                {t('side.expand')}
              </button>
            </div>
            <LyricsView trackId={track.id} compact />
          </section>
        )}

        {artist && (
          <section className={`${card} bg-ink-300`}>
            {artist.image ? (
              <div className="relative aspect-[16/10]">
                <ResponsiveImage
                  data={artist.image}
                  sizes="320px"
                  alt={artist.name}
                  className="!absolute inset-0 h-full w-full"
                />
                <span className="absolute left-4 top-3.5 text-[15px] font-bold text-white [text-shadow:0_1px_8px_rgb(0_0_0/0.5)]">
                  {t('side.aboutArtist')}
                </span>
              </div>
            ) : (
              <div className={cardHead}>{t('side.aboutArtist')}</div>
            )}
            <div className="px-4 pb-4 pt-3.5">
              <Link
                to={`/music/artists/${artist.id}`}
                className="text-base font-bold text-white hover:underline"
              >
                {artist.name}
              </Link>
              <p className="mt-1.5 line-clamp-4 whitespace-pre-line text-[13px] leading-[1.55] text-fog-600">
                {artist.overview ||
                  [
                    artist.album_count > 0 && t('count.albums', { count: artist.album_count }),
                    t('count.songs', { count: artist.track_count }),
                  ]
                    .filter(Boolean)
                    .join(' · ')}
              </p>
            </div>
          </section>
        )}

        <section className={`${card} bg-ink-300`}>
          <div className={cardHead}>
            {t('side.nextUp')}
            <button onClick={() => setSide('queue')} className={cardLink}>
              {t('side.openQueue')}
            </button>
          </div>
          {next ? (
            <div className="mx-2 mb-2">
              <TrackRow
                track={next}
                current={false}
                onPlay={() => jumpTo(nextIndex)}
                aside={false}
              />
            </div>
          ) : (
            <p className="px-4 pb-[18px] pt-1 text-sm text-fog-600">{t('player.queueEmpty')}</p>
          )}
        </section>

        <section className={`${card} bg-ink-300`}>
          <div className={cardHead}>{t('signal.title')}</div>
          <div className="px-4 pb-4">
            <SignalPath track={track} />
          </div>
        </section>
      </div>
      {modal}
    </>
  )
}
