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
import { playerButton } from './ui'
import { formatTime } from '@/lib/music/format'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicProgress, useMusicStore } from '@/stores/music'

// SeekBar seeks when the drag ends, not on every step of it. `thumb` keeps
// the knob shown (full-screen player).
export function SeekBar({
  thumb = false,
  className = '',
}: {
  thumb?: boolean
  className?: string
}) {
  const time = useMusicProgress((s) => s.time)
  const duration = useMusicProgress((s) => s.duration)
  const seek = useMusicStore((s) => s.seek)
  const [dragValue, setDragValue] = useState<number | null>(null)
  const value = Math.min(dragValue ?? time, duration || 0)

  const commit = () => {
    if (dragValue !== null) seek(dragValue)
    setDragValue(null)
  }

  return (
    <input
      type="range"
      min={0}
      max={duration || 0}
      step={0.1}
      value={value}
      disabled={!duration}
      onChange={(e) => setDragValue(Number(e.target.value))}
      onPointerUp={commit}
      onKeyUp={commit}
      aria-label="Seek"
      style={{ '--fill': `${duration ? (value / duration) * 100 : 0}%` } as React.CSSProperties}
      className={`music-range ${thumb ? 'thumb' : ''} ${className}`}
    />
  )
}

// useTimes: the position and the length of the track.
function useTimes() {
  const time = useMusicProgress((s) => s.time)
  const duration = useMusicProgress((s) => s.duration)
  // Before the track is loaded (e.g. a queue restored after a reload) the
  // engine knows no duration yet; the library's is shown instead.
  const trackDuration = useMusicStore((s) => s.queue[s.index]?.track.duration ?? 0)
  return [formatTime(time), formatTime(duration || trackDuration)]
}

// ProgressBar is the seek bar of the player bar, between the two times.
export function ProgressBar({ className = '' }: { className?: string }) {
  const [time, length] = useTimes()
  return (
    <div className={`flex items-center gap-2 text-xs tabular-nums text-fog-600 ${className}`}>
      <span className="min-w-10 text-right">{time}</span>
      <SeekBar className="min-w-0 flex-1" />
      <span className="min-w-10">{length}</span>
    </div>
  )
}

// Times are the position and length under the full-screen seek bar.
export function Times() {
  const [time, length] = useTimes()
  return (
    <div className="mt-0.5 flex justify-between text-xs tabular-nums text-white/70">
      <span>{time}</span>
      <span>{length}</span>
    </div>
  )
}

// PlaybackButtons: shuffle, previous, play, next, repeat. Large ones are
// the full-screen player's.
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
  const skip = large ? 30 : 18
  const box = large ? 'h-12 w-12' : 'h-8 w-8'
  const skipClass = large
    ? 'grid h-12 w-12 place-items-center text-white transition-transform hover:scale-[1.04]'
    : playerButton()
  const repeatLabel = repeat === 'one' ? t('player.repeatOne') : t('player.repeat')

  return (
    <div
      className={`flex items-center ${large ? 'mx-auto mt-2.5 w-full max-w-[420px] justify-between' : 'gap-4'}`}
    >
      <button
        onClick={toggleShuffle}
        className={playerButton(shuffled, box)}
        aria-label={t('player.shuffle')}
        aria-pressed={shuffled}
        title={t('player.shuffle')}
      >
        <LuShuffle size={icon} />
      </button>
      <button
        onClick={prev}
        className={skipClass}
        aria-label={t('player.previous')}
        title={t('player.previous')}
      >
        <LuSkipBack size={skip} className="fill-current" />
      </button>
      <button
        onClick={togglePlay}
        aria-label={isPlaying ? t('player.pause') : t('player.play')}
        title={isPlaying ? t('player.pause') : t('player.play')}
        className={`grid shrink-0 place-items-center rounded-full bg-white text-black transition-transform hover:scale-[1.06] ${large ? 'h-[68px] w-[68px]' : 'h-8 w-8'}`}
      >
        {buffering && isPlaying ? (
          <LuLoaderCircle size={large ? 30 : 16} className="animate-spin" />
        ) : isPlaying ? (
          <LuPause size={large ? 30 : 16} className="fill-current" />
        ) : (
          <LuPlay size={large ? 30 : 16} className="ml-0.5 fill-current" />
        )}
      </button>
      <button
        onClick={next}
        className={skipClass}
        aria-label={t('player.next')}
        title={t('player.next')}
      >
        <LuSkipForward size={skip} className="fill-current" />
      </button>
      <button
        onClick={cycleRepeat}
        className={playerButton(repeat !== 'off', box)}
        aria-label={repeatLabel}
        aria-pressed={repeat !== 'off'}
        title={repeatLabel}
      >
        {repeat === 'one' ? <LuRepeat1 size={icon} /> : <LuRepeat size={icon} />}
      </button>
    </div>
  )
}

// VolumeControl: mute button and slider.
export function VolumeControl({ className = '' }: { className?: string }) {
  const { t } = useTranslation('music')
  const volume = useMusicStore((s) => s.volume)
  const muted = useMusicStore((s) => s.muted)
  const setVolume = useMusicStore((s) => s.setVolume)
  const toggleMute = useMusicStore((s) => s.toggleMute)
  const Icon = muted || volume === 0 ? LuVolumeX : volume < 0.5 ? LuVolume1 : LuVolume2
  const value = muted ? 0 : volume

  return (
    <div className="flex items-center gap-1">
      <button
        onClick={toggleMute}
        className={playerButton()}
        aria-label={muted ? t('player.unmute') : t('player.mute')}
        title={muted ? t('player.unmute') : t('player.mute')}
      >
        <Icon size={18} />
      </button>
      <input
        type="range"
        min={0}
        max={1}
        step={0.01}
        value={value}
        onChange={(e) => setVolume(Number(e.target.value))}
        aria-label="Volume"
        style={{ '--fill': `${value * 100}%` } as React.CSSProperties}
        className={`music-range ${className}`}
      />
    </div>
  )
}
