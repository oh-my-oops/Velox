import { LuX } from 'react-icons/lu'
import { ActionMenu, type ActionMenuItem } from '@/components/ActionMenu'
import { DownloadMark } from './Downloads'
import { MusicCover } from './MusicCover'
import { EqBars, iconButton } from './ui'
import { formatTime } from '@/lib/music/format'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import { useTrackDownload } from '@/stores/musicDownloads'
import type { MusicTrack } from '@/types/music'

interface TrackRowProps {
  track: MusicTrack
  onPlay: () => void
  // Defaults to whether this song is the one playing.
  current?: boolean
  rank?: number
  // Right-hand text: the duration unless given; false leaves it out.
  aside?: string | false
  // The trailing button: the song's menu, or removing it from the queue.
  menu?: ActionMenuItem[]
  onRemove?: () => void
}

// TrackRow is a song with its cover: home, history, the queue. Clicking the
// one playing pauses it.
export function TrackRow({ track, onPlay, current, rank, aside, menu, onRemove }: TrackRowProps) {
  const { t } = useTranslation('music')
  const playingId = useMusicStore((s) => s.queue[s.index]?.track.id)
  const paused = useMusicStore((s) => !s.isPlaying)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const download = useTrackDownload(track.id)
  const isCurrent = current ?? track.id === playingId
  const play = isCurrent ? togglePlay : onPlay
  const columns = [
    rank !== undefined && '24px',
    '48px',
    'minmax(0,1fr)',
    aside !== false && 'auto',
    (menu || onRemove) && '32px',
  ].filter(Boolean)

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={play}
      onKeyDown={(e) => e.key === 'Enter' && play()}
      style={{ gridTemplateColumns: columns.join(' ') }}
      className="group grid min-h-16 cursor-pointer items-center gap-3 rounded px-2 transition-colors hover:bg-white/7"
    >
      {rank !== undefined && (
        <span className="text-center text-[15px] tabular-nums text-fog-600">{rank}</span>
      )}
      <MusicCover image={track.cover} alt="" sizes="48px" className="w-12 !rounded" />
      <div className="min-w-0">
        <p
          className={`flex items-center gap-2 text-[15px] ${isCurrent ? 'text-crimson-500' : 'text-white'}`}
        >
          {isCurrent && <EqBars paused={paused} />}
          <span className="truncate">{track.title}</span>
        </p>
        <p className="mt-0.5 truncate text-[13px] text-fog-600">{track.artist_name}</p>
      </div>
      {aside !== false && (
        <span className="flex items-center gap-3 whitespace-nowrap text-[13px] tabular-nums text-fog-600">
          {download && <DownloadMark download={download} />}
          {aside ?? formatTime(track.duration)}
        </span>
      )}
      {menu && (
        <div
          onClick={(e) => e.stopPropagation()}
          className="pointer-fine:opacity-0 group-hover:opacity-100 group-focus-within:opacity-100"
        >
          <ActionMenu items={menu} size={18} />
        </div>
      )}
      {onRemove && (
        <button
          onClick={(e) => {
            e.stopPropagation()
            onRemove()
          }}
          aria-label={t('player.remove')}
          title={t('player.remove')}
          className={`${iconButton} pointer-fine:opacity-0 group-hover:opacity-100 focus:opacity-100`}
        >
          <LuX size={18} />
        </button>
      )}
    </div>
  )
}
