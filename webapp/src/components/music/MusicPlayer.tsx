import { useEffect } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import {
  LuCirclePlus,
  LuListMusic,
  LuMaximize2,
  LuMicVocal,
  LuPanelRight,
  LuPause,
  LuPlay,
  LuSkipForward,
} from 'react-icons/lu'
import { MusicCover } from './MusicCover'
import { NowPlaying } from './NowPlaying'
import { PlaybackButtons, ProgressBar, VolumeControl } from './PlayerControls'
import { playerButton } from './ui'
import * as audio from '@/lib/music/audio'
import { coverColor } from '@/lib/music/color'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicProgress, useMusicStore, type SidePanel } from '@/stores/music'

// MusicPlayer is the player bar (desktop) or the mini player floating over
// the tab bar (mobile), plus the full-screen player. It lives in the Layout:
// opening a video or signing out unmounts it, which stops the music.
export function MusicPlayer() {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const track = useMusicStore((s) => s.queue[s.index]?.track)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const failed = useMusicStore((s) => s.failed)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const next = useMusicStore((s) => s.next)
  const side = useMusicStore((s) => s.side)
  const setSide = useMusicStore((s) => s.setSide)
  const setView = useMusicStore((s) => s.setNowPlaying)
  const progress = useMusicProgress((s) => (s.duration ? (s.time / s.duration) * 100 : 0))
  const { addToPlaylist, modal } = useTrackMenu()

  useEffect(() => () => audio.pause(), [])

  if (!track) return null

  // The side panel belongs to the music pages: elsewhere, its buttons go there.
  const inMusic = pathname.startsWith('/music')
  const toggleSide = (panel: SidePanel) => {
    if (!inMusic) {
      setSide(panel)
      navigate('/music')
    } else {
      setSide(side === panel ? null : panel)
    }
  }
  const sideButton = (panel: SidePanel, label: string, icon: React.ReactNode) => (
    <button
      onClick={() => toggleSide(panel)}
      className={playerButton(inMusic && side === panel)}
      aria-label={label}
      aria-pressed={inMusic && side === panel}
      title={label}
    >
      {icon}
    </button>
  )

  return (
    <>
      {/* Desktop bar */}
      <footer
        aria-label={t('player.bar')}
        className="fixed inset-x-0 bottom-0 z-40 hidden h-20 grid-cols-[minmax(0,1fr)_minmax(0,2fr)_minmax(0,1fr)] items-center gap-4 bg-ink-0 pl-3 pr-4 lg:grid"
      >
        <div className="flex min-w-0 items-center gap-3">
          <button
            onClick={() => setView('lyrics')}
            className="shrink-0"
            aria-label={t('player.open')}
          >
            <MusicCover image={track.cover} alt="" sizes="56px" className="w-14 !rounded" />
          </button>
          <div className="min-w-0">
            <Link
              to={`/music/albums/${track.album_id}`}
              className="block truncate text-sm font-medium text-white hover:underline"
            >
              {track.title}
            </Link>
            {failed ? (
              <p className="mt-0.5 truncate text-xs text-crimson-500">{t('player.failed')}</p>
            ) : track.artist_id ? (
              <Link
                to={`/music/artists/${track.artist_id}`}
                className="mt-0.5 block truncate text-xs text-fog-600 hover:text-white hover:underline"
              >
                {track.artist_name}
              </Link>
            ) : (
              <p className="mt-0.5 truncate text-xs text-fog-600">{track.artist_name}</p>
            )}
          </div>
          <button
            onClick={() => addToPlaylist([track.id])}
            className={playerButton()}
            aria-label={t('actions.addToPlaylist')}
            title={t('actions.addToPlaylist')}
          >
            <LuCirclePlus size={18} />
          </button>
        </div>

        <div className="flex w-full max-w-[722px] flex-col items-center gap-1 justify-self-center">
          <PlaybackButtons />
          <ProgressBar className="w-full" />
        </div>

        <div className="flex items-center justify-end gap-0.5 xl:gap-1.5">
          {sideButton('now', t('side.toggle'), <LuPanelRight size={18} />)}
          <button
            onClick={() => setView('lyrics')}
            className={playerButton()}
            aria-label={t('player.lyrics')}
            title={t('player.lyrics')}
          >
            <LuMicVocal size={18} />
          </button>
          {sideButton('queue', t('side.queue'), <LuListMusic size={18} />)}
          <VolumeControl className="w-16 xl:w-[93px]" />
          <button
            onClick={() => setView('lyrics')}
            className={playerButton()}
            aria-label={t('player.open')}
            title={t('player.open')}
          >
            <LuMaximize2 size={16} />
          </button>
        </div>
      </footer>

      {/* Mobile mini player, just above the tab bar, in the cover's colour */}
      <div
        role="button"
        tabIndex={0}
        onClick={() => setView('lyrics')}
        onKeyDown={(e) => e.key === 'Enter' && setView('lyrics')}
        aria-label={t('player.open')}
        style={{ '--np-c': coverColor(track.cover) } as React.CSSProperties}
        className="music-np music-mini fixed inset-x-2 bottom-[calc(max(env(safe-area-inset-bottom),0.75rem)_+_4rem_+_4px)] z-40 flex h-14 items-center gap-3 overflow-hidden rounded-lg pl-2 pr-1 shadow-[0_10px_28px_rgb(0_0_0/0.5)] lg:hidden"
      >
        <MusicCover image={track.cover} alt="" sizes="40px" className="w-10 shrink-0 !rounded" />
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium text-white">{track.title}</p>
          <p className={`truncate text-xs ${failed ? 'text-crimson-500' : 'text-white/70'}`}>
            {failed ? t('player.failed') : track.artist_name}
          </p>
        </div>
        <button
          onClick={(e) => {
            e.stopPropagation()
            togglePlay()
          }}
          className="grid h-10 w-10 shrink-0 place-items-center text-white"
          aria-label={isPlaying ? t('player.pause') : t('player.play')}
        >
          {isPlaying ? (
            <LuPause size={24} className="fill-current" />
          ) : (
            <LuPlay size={24} className="fill-current" />
          )}
        </button>
        <button
          onClick={(e) => {
            e.stopPropagation()
            next()
          }}
          className="grid h-10 w-10 shrink-0 place-items-center text-white"
          aria-label={t('player.next')}
        >
          <LuSkipForward size={22} className="fill-current" />
        </button>
        <div className="absolute inset-x-2 bottom-0 h-0.5 overflow-hidden rounded-[1px] bg-white/20">
          <div className="h-full bg-white" style={{ width: `${progress}%` }} />
        </div>
      </div>

      <NowPlaying />
      {modal}
    </>
  )
}
