import { useEffect } from 'react'
import { Link } from 'react-router'
import {
  LuListMusic,
  LuMaximize2,
  LuMicVocal,
  LuPause,
  LuPlay,
  LuSkipForward,
} from 'react-icons/lu'
import { MusicCover } from './MusicCover'
import { NowPlaying } from './NowPlaying'
import { PlaybackButtons, ProgressBar, VolumeControl } from './PlayerControls'
import * as audio from '@/lib/music/audio'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicProgress, useMusicStore } from '@/stores/music'

// MusicPlayer is the player bar (desktop) or mini player (mobile) plus the
// full-screen player. It lives in the Layout: opening a video or signing out
// unmounts it, which stops the music.
export function MusicPlayer() {
  const { t } = useTranslation('music')
  const track = useMusicStore((s) => s.queue[s.index]?.track)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const failed = useMusicStore((s) => s.failed)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const next = useMusicStore((s) => s.next)
  const view = useMusicStore((s) => s.nowPlaying)
  const setView = useMusicStore((s) => s.setNowPlaying)
  const progress = useMusicProgress((s) => (s.duration ? (s.time / s.duration) * 100 : 0))

  useEffect(() => () => audio.pause(), [])

  if (!track) return null

  const iconButton = (active: boolean) =>
    `rounded-full p-2 transition-colors ${active ? 'text-crimson-500' : 'text-fog-600 hover:text-white'}`

  return (
    <>
      {/* Desktop bar */}
      <div className="fixed inset-x-0 bottom-0 z-40 hidden h-20 grid-cols-[minmax(0,1fr)_minmax(0,2fr)_minmax(0,1fr)] items-center gap-4 border-t border-white/5 bg-ink-100/95 px-4 backdrop-blur-md lg:grid">
        <div className="flex min-w-0 items-center gap-3">
          <button
            onClick={() => setView('lyrics')}
            className="shrink-0"
            aria-label={t('player.open')}
          >
            <MusicCover image={track.cover} alt="" sizes="56px" className="w-14" />
          </button>
          <div className="min-w-0">
            <Link
              to={`/music/albums/${track.album_id}`}
              className="block truncate text-sm font-medium text-white hover:underline"
            >
              {track.title}
            </Link>
            {failed ? (
              <p className="truncate text-xs text-crimson-500">{t('player.failed')}</p>
            ) : track.artist_id ? (
              <Link
                to={`/music/artists/${track.artist_id}`}
                className="block truncate text-xs text-fog-500 hover:text-white hover:underline"
              >
                {track.artist_name}
              </Link>
            ) : (
              <p className="truncate text-xs text-fog-500">{track.artist_name}</p>
            )}
          </div>
        </div>

        <div className="flex flex-col items-center gap-0.5">
          <PlaybackButtons />
          <ProgressBar className="w-full max-w-2xl" />
        </div>

        <div className="flex items-center justify-end gap-1">
          <button
            onClick={() => setView(view === 'lyrics' ? null : 'lyrics')}
            className={iconButton(view === 'lyrics')}
            aria-label={t('player.lyrics')}
            title={t('player.lyrics')}
          >
            <LuMicVocal size={18} />
          </button>
          <button
            onClick={() => setView(view === 'queue' ? null : 'queue')}
            className={iconButton(view === 'queue')}
            aria-label={t('player.queue')}
            title={t('player.queue')}
          >
            <LuListMusic size={18} />
          </button>
          <VolumeControl />
          <button
            onClick={() => setView('lyrics')}
            className={iconButton(false)}
            aria-label={t('player.open')}
            title={t('player.open')}
          >
            <LuMaximize2 size={16} />
          </button>
        </div>
      </div>

      {/* Mobile mini player, just above the tab bar */}
      <div className="fixed inset-x-2 bottom-[calc(max(env(safe-area-inset-bottom),0.75rem)_+_4rem)] z-40 lg:hidden">
        <div
          role="button"
          tabIndex={0}
          onClick={() => setView('lyrics')}
          onKeyDown={(e) => e.key === 'Enter' && setView('lyrics')}
          className="relative flex items-center gap-3 overflow-hidden rounded-lg bg-ink-300/95 p-2 pr-1 shadow-xl shadow-black/50 backdrop-blur-md"
        >
          <MusicCover image={track.cover} alt="" sizes="40px" className="w-10 shrink-0" />
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium text-white">{track.title}</p>
            <p className={`truncate text-xs ${failed ? 'text-crimson-500' : 'text-fog-500'}`}>
              {failed ? t('player.failed') : track.artist_name}
            </p>
          </div>
          <button
            onClick={(e) => {
              e.stopPropagation()
              togglePlay()
            }}
            className="p-2 text-white"
            aria-label={isPlaying ? t('player.pause') : t('player.play')}
          >
            {isPlaying ? (
              <LuPause size={22} className="fill-current" />
            ) : (
              <LuPlay size={22} className="fill-current" />
            )}
          </button>
          <button
            onClick={(e) => {
              e.stopPropagation()
              next()
            }}
            className="p-2 text-white"
            aria-label={t('player.next')}
          >
            <LuSkipForward size={20} className="fill-current" />
          </button>
          <div className="absolute inset-x-2 bottom-0 h-0.5 bg-white/10">
            <div className="h-full bg-white" style={{ width: `${progress}%` }} />
          </div>
        </div>
      </div>

      <NowPlaying />
    </>
  )
}
