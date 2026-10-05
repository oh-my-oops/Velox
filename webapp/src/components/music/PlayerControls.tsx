import { useState } from 'react'
import {
  LuLoaderCircle,
  LuPause,
  LuPlay,
  LuRepeat,
  LuRepeat1,
  LuShuffle,
  LuSkipBack,
  LuSkipForward,
  LuVolume1,
  LuVolume2,
  LuVolumeX,
} from 'react-icons/lu'
import { formatTime } from '@/lib/music/format'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicProgress, useMusicStore } from '@/stores/music'

// ProgressBar seeks when the drag ends, not on every step of it.
export function ProgressBar({ className = '' }: { className?: string }) {
  const time = useMusicProgress((s) => s.time)
  const duration = useMusicProgress((s) => s.duration)
  // Before the track is loaded (e.g. a queue restored after a reload) the
  // engine knows no duration yet; the library's is shown instead.
  const trackDuration = useMusicStore((s) => s.queue[s.index]?.track.duration ?? 0)
  const seek = useMusicStore((s) => s.seek)
  const [dragValue, setDragValue] = useState<number | null>(null)
  const value = dragValue ?? time

  const commit = () => {
    if (dragValue !== null) seek(dragValue)
    setDragValue(null)
  }

  return (
    <div className={`flex items-center gap-2 text-[11px] tabular-nums text-fog-500 ${className}`}>
      <span className="w-10 text-right">{formatTime(value)}</span>
      <input
        type="range"
        min={0}
        max={duration || 0}
        step={0.1}
        value={Math.min(value, duration || 0)}
        disabled={!duration}
        onChange={(e) => setDragValue(Number(e.target.value))}
        onPointerUp={commit}
        onKeyUp={commit}
        aria-label="Seek"
        className="h-1 flex-1 cursor-pointer accent-crimson-500"
      />
      <span className="w-10">{formatTime(duration || trackDuration)}</span>
    </div>
  )
}

export function PlaybackButtons({ large = false }: { large?: boolean }) {
  const { t } = useTranslation('music')
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const buffering = useMusicStore((s) => s.buffering)
  const shuffled = useMusicStore((s) => s.unshuffled !== null)
  const repeat = useMusicStore((s) => s.repeat)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const next = useMusicStore((s) => s.next)
  const prev = useMusicStore((s) => s.prev)
  const toggleShuffle = useMusicStore((s) => s.toggleShuffle)
  const cycleRepeat = useMusicStore((s) => s.cycleRepeat)

  const icon = large ? 24 : 18
  const toggle = (on: boolean) =>
    `relative rounded-full p-2 transition-colors ${on ? 'text-crimson-500' : 'text-fog-600 hover:text-white'}`

  return (
    <div className={`flex items-center justify-center ${large ? 'gap-6' : 'gap-3'}`}>
      <button
        onClick={toggleShuffle}
        className={toggle(shuffled)}
        aria-label={t('player.shuffle')}
        title={t('player.shuffle')}
      >
        <LuShuffle size={icon - 2} />
      </button>
      <button
        onClick={prev}
        className="p-2 text-fog-700 hover:text-white"
        aria-label={t('player.previous')}
      >
        <LuSkipBack size={icon} className="fill-current" />
      </button>
      <button
        onClick={togglePlay}
        aria-label={isPlaying ? t('player.pause') : t('player.play')}
        className={`flex items-center justify-center rounded-full bg-white text-black transition-transform hover:scale-105 ${large ? 'h-16 w-16' : 'h-9 w-9'}`}
      >
        {buffering && isPlaying ? (
          <LuLoaderCircle size={icon} className="animate-spin" />
        ) : isPlaying ? (
          <LuPause size={icon} className="fill-current" />
        ) : (
          <LuPlay size={icon} className="ml-0.5 fill-current" />
        )}
      </button>
      <button
        onClick={next}
        className="p-2 text-fog-700 hover:text-white"
        aria-label={t('player.next')}
      >
        <LuSkipForward size={icon} className="fill-current" />
      </button>
      <button
        onClick={cycleRepeat}
        className={toggle(repeat !== 'off')}
        aria-label={repeat === 'one' ? t('player.repeatOne') : t('player.repeat')}
        title={repeat === 'one' ? t('player.repeatOne') : t('player.repeat')}
      >
        {repeat === 'one' ? <LuRepeat1 size={icon - 2} /> : <LuRepeat size={icon - 2} />}
      </button>
    </div>
  )
}

export function VolumeControl() {
  const { t } = useTranslation('music')
  const volume = useMusicStore((s) => s.volume)
  const muted = useMusicStore((s) => s.muted)
  const setVolume = useMusicStore((s) => s.setVolume)
  const toggleMute = useMusicStore((s) => s.toggleMute)
  const Icon = muted || volume === 0 ? LuVolumeX : volume < 0.5 ? LuVolume1 : LuVolume2

  return (
    <div className="flex items-center gap-2">
      <button
        onClick={toggleMute}
        className="p-1 text-fog-600 hover:text-white"
        aria-label={muted ? t('player.unmute') : t('player.mute')}
      >
        <Icon size={18} />
      </button>
      <input
        type="range"
        min={0}
        max={1}
        step={0.01}
        value={muted ? 0 : volume}
        onChange={(e) => setVolume(Number(e.target.value))}
        aria-label="Volume"
        className="h-1 w-24 cursor-pointer accent-white"
      />
    </div>
  )
}
