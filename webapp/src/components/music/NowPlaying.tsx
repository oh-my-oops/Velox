import { useEffect } from 'react'
import { Link } from 'react-router'
import { LuChevronDown } from 'react-icons/lu'
import { resolveImageUrl } from '@velox/shared/lib/image'
import { LyricsView } from './LyricsView'
import { MusicCover } from './MusicCover'
import { PlaybackButtons, ProgressBar, VolumeControl } from './PlayerControls'
import { QueueView } from './QueueView'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore, type NowPlayingView } from '@/stores/music'

// NowPlaying is the full-screen player: big cover and controls, with the
// lyrics or the queue beside them.
export function NowPlaying() {
  const { t } = useTranslation('music')
  const view = useMusicStore((s) => s.nowPlaying)
  const setView = useMusicStore((s) => s.setNowPlaying)
  const track = useMusicStore((s) => s.queue[s.index]?.track)
  const failed = useMusicStore((s) => s.failed)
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
  const cover = resolveImageUrl(track.cover?.url)
  const tab = (v: NowPlayingView, label: string) => (
    <button
      onClick={() => setView(v)}
      className={`rounded-full px-4 py-1.5 text-sm font-medium transition-colors ${
        view === v ? 'bg-white text-black' : 'bg-white/10 text-fog-700 hover:bg-white/20'
      }`}
    >
      {label}
    </button>
  )

  return (
    <div className="fixed inset-0 z-[60] flex flex-col overflow-y-auto bg-ink-50 lg:overflow-hidden">
      {cover && (
        <div aria-hidden className="pointer-events-none fixed inset-0 overflow-hidden">
          <img
            src={cover}
            alt=""
            className="h-full w-full scale-125 object-cover opacity-30 blur-3xl"
          />
        </div>
      )}

      <div className="relative flex items-center justify-between px-4 pb-2 pt-[max(env(safe-area-inset-top),0.75rem)] lg:px-8">
        <button
          onClick={close}
          className="p-2 text-fog-700 hover:text-white"
          aria-label={t('player.close')}
        >
          <LuChevronDown size={28} />
        </button>
        <p className="text-xs font-semibold uppercase tracking-widest text-fog-600">
          {t('player.nowPlaying')}
        </p>
        <span className="w-11" />
      </div>

      <div className="relative mx-auto grid w-full max-w-6xl flex-1 gap-8 px-6 pb-10 lg:min-h-0 lg:grid-cols-2 lg:px-10">
        <section className="flex flex-col items-center justify-center gap-5">
          <MusicCover
            image={track.cover}
            alt={track.album_title}
            sizes="(max-width: 1024px) 80vw, 440px"
            className="w-full max-w-[min(440px,78vw)] shadow-2xl shadow-black/60"
          />
          <div className="w-full max-w-[440px] text-center lg:text-left">
            <p className="truncate text-2xl font-bold text-white">{track.title}</p>
            <p className="truncate text-fog-600">
              {track.artist_id ? (
                <Link
                  to={`/music/artists/${track.artist_id}`}
                  onClick={close}
                  className="hover:text-white hover:underline"
                >
                  {track.artist_name}
                </Link>
              ) : (
                track.artist_name
              )}
              {' · '}
              <Link
                to={`/music/albums/${track.album_id}`}
                onClick={close}
                className="hover:text-white hover:underline"
              >
                {track.album_title}
              </Link>
            </p>
          </div>
          <ProgressBar className="w-full max-w-[440px]" />
          <PlaybackButtons large />
          {failed && <p className="text-sm text-crimson-500">{t('player.failed')}</p>}
          <div className="hidden lg:block">
            <VolumeControl />
          </div>
        </section>

        <section className="flex h-[70vh] flex-col lg:h-auto lg:min-h-0">
          <div className="mb-3 flex gap-2">
            {tab('lyrics', t('player.lyrics'))}
            {tab('queue', t('player.queue'))}
          </div>
          <div className="min-h-0 flex-1 rounded-xl bg-black/25 p-3">
            {view === 'lyrics' ? <LyricsView trackId={track.id} /> : <QueueView />}
          </div>
        </section>
      </div>
    </div>
  )
}
