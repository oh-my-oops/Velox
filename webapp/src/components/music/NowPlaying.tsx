import { useEffect } from 'react'
import { Link } from 'react-router'
import { LuChevronDown, LuCirclePlus } from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { AudioPanel } from './AudioPanel'
import { FormatButton } from './FormatInfo'
import { LyricsView } from './LyricsView'
import { MusicCover } from './MusicCover'
import { PlaybackButtons, SeekBar, Times, VolumeControl } from './PlayerControls'
import { QueueView } from './QueueView'
import { SleepTimerButton } from './SleepTimerButton'
import { Chip } from './ui'
import { coverColor } from '@/lib/music/color'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore, type NowPlayingView } from '@/stores/music'

const VIEWS: NowPlayingView[] = ['lyrics', 'queue', 'audio']
const VIEW_LABELS = { lyrics: 'player.lyrics', queue: 'player.queue', audio: 'player.audio' }

// NowPlaying is the full-screen player, in the colour of the cover: the
// cover and the controls, with the lyrics, the queue or the sound settings
// below them (beside them on wide screens).
export function NowPlaying() {
  const { t } = useTranslation('music')
  const view = useMusicStore((s) => s.nowPlaying)
  const setView = useMusicStore((s) => s.setNowPlaying)
  const track = useMusicStore((s) => s.queue[s.index]?.track)
  const failed = useMusicStore((s) => s.failed)
  const { menu, addToPlaylist, modal } = useTrackMenu()
  const open = view !== null && !!track

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setView(null)
    document.addEventListener('keydown', onKey)
    // The page behind must not scroll along.
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = overflow
    }
  }, [open, setView])

  if (view === null || !track) return null
  const close = () => setView(null)

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t('player.nowPlaying')}
      style={{ '--np-c': coverColor(track.cover) } as React.CSSProperties}
      className="music-np fixed inset-0 z-[60] flex animate-[music-np-in_0.38s_cubic-bezier(0.2,0.8,0.2,1)] flex-col overflow-hidden bg-[#121212]"
    >
      <div aria-hidden className="music-np-bg absolute inset-0" />

      <header className="relative flex shrink-0 items-center gap-2 px-4 pb-1.5 pt-[max(env(safe-area-inset-top),14px)] sm:px-6">
        <button
          onClick={close}
          aria-label={t('player.close')}
          title={t('player.close')}
          className="grid h-11 w-11 shrink-0 place-items-center rounded-full text-white/80 transition-colors hover:bg-white/7 hover:text-white"
        >
          <LuChevronDown size={28} />
        </button>
        <div className="min-w-0 flex-1 text-center leading-tight">
          <span className="block text-[11px] font-semibold uppercase tracking-[0.14em] text-white/72">
            {t('player.playingFromAlbum')}
          </span>
          <Link
            to={`/music/albums/${track.album_id}`}
            onClick={close}
            className="block truncate text-sm font-bold text-white hover:underline"
          >
            {track.album_title}
          </Link>
        </div>
        <div className="grid h-11 w-11 shrink-0 place-items-center text-white/80">
          <ActionMenu items={menu(track)} />
        </div>
      </header>

      <div className="relative min-h-0 flex-1 overflow-y-auto px-6 pb-8 pt-2 min-[900px]:mx-auto min-[900px]:grid min-[900px]:w-full min-[900px]:max-w-[1320px] min-[900px]:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] min-[900px]:gap-16 min-[900px]:overflow-hidden min-[900px]:px-12 min-[900px]:pb-9">
        <div className="mx-auto w-full max-w-[520px] min-[900px]:flex min-[900px]:min-h-0 min-[900px]:max-w-[clamp(260px,calc(100dvh-430px),480px)] min-[900px]:flex-col min-[900px]:justify-center">
          <MusicCover
            image={track.cover}
            alt={track.album_title}
            sizes="(max-width: 900px) 90vw, 480px"
            className="w-full !rounded-lg shadow-[0_24px_64px_rgb(0_0_0/0.55)]"
          />
          <div className="mt-6 flex items-center gap-4">
            <div className="min-w-0 flex-1">
              <p className="truncate text-[26px] font-extrabold leading-[1.2] tracking-[-0.02em] text-white">
                {track.title}
              </p>
              {track.artist_id ? (
                <Link
                  to={`/music/artists/${track.artist_id}`}
                  onClick={close}
                  className="mt-0.5 block truncate text-base text-white/72 hover:text-white hover:underline"
                >
                  {track.artist_name}
                </Link>
              ) : (
                <p className="mt-0.5 truncate text-base text-white/72">{track.artist_name}</p>
              )}
            </div>
            <button
              onClick={() => addToPlaylist([track.id])}
              aria-label={t('actions.addToPlaylist')}
              title={t('actions.addToPlaylist')}
              className="grid h-10 w-10 shrink-0 place-items-center rounded-full text-white/80 transition-colors hover:bg-white/7 hover:text-white"
            >
              <LuCirclePlus size={26} />
            </button>
          </div>
          <div className="@container my-1.5 flex items-center justify-between gap-2">
            <FormatButton
              track={track}
              onClick={() => setView('audio')}
              chevron
              className="-ml-2.5 min-w-0 text-white/72"
            />
            <SleepTimerButton />
          </div>
          <SeekBar thumb className="mt-1.5 w-full" />
          <Times />
          <PlaybackButtons large />
          {failed && (
            <p className="mt-2 text-center text-sm text-crimson-500">{t('player.failed')}</p>
          )}
          {/* Phones have their own volume keys. */}
          <div className="mt-3.5 hidden justify-center min-[600px]:flex">
            <VolumeControl className="w-[140px]" />
          </div>
        </div>

        <div className="mx-auto mt-7 flex w-full max-w-[520px] flex-col min-[900px]:m-0 min-[900px]:min-h-0 min-[900px]:max-w-none">
          <div role="tablist" className="mb-3 flex gap-2">
            {VIEWS.map((v) => (
              <Chip
                key={v}
                role="tab"
                aria-selected={view === v}
                selected={view === v}
                onClick={() => setView(v)}
              >
                {t(VIEW_LABELS[v])}
              </Chip>
            ))}
          </div>
          <div className="relative h-[560px] overflow-hidden rounded-xl bg-black/28 shadow-[0_16px_40px_rgb(0_0_0/0.35)] min-[900px]:h-auto min-[900px]:min-h-0 min-[900px]:flex-1">
            {view === 'lyrics' && <LyricsView key={track.id} trackId={track.id} />}
            {view === 'queue' && (
              <div className="h-full overflow-y-auto py-4 pl-6 pr-4 [scrollbar-width:none]">
                <QueueView />
              </div>
            )}
            {view === 'audio' && <AudioPanel track={track} />}
          </div>
        </div>
      </div>
      {modal}
    </div>
  )
}
