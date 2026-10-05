import { LuAudioLines, LuX } from 'react-icons/lu'
import { MusicCover } from './MusicCover'
import { formatTime } from '@/lib/music/format'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore, type QueueEntry } from '@/stores/music'

// Rendering thousands of rows would only slow the panel down.
const SHOWN = 200

export function QueueView() {
  const { t } = useTranslation('music')
  const queue = useMusicStore((s) => s.queue)
  const index = useMusicStore((s) => s.index)
  const jumpTo = useMusicStore((s) => s.jumpTo)
  const removeAt = useMusicStore((s) => s.removeAt)

  const current = queue[index]
  const upcoming = queue.slice(index + 1, index + 1 + SHOWN)
  const hidden = queue.length - (index + 1) - upcoming.length

  const row = (entry: QueueEntry, at: number, isCurrent: boolean) => (
    <div
      key={entry.qid}
      role="button"
      tabIndex={0}
      onClick={() => !isCurrent && jumpTo(at)}
      onKeyDown={(e) => e.key === 'Enter' && !isCurrent && jumpTo(at)}
      className="group flex items-center gap-3 rounded-md p-2 transition-colors hover:bg-white/5"
    >
      <MusicCover image={entry.track.cover} alt="" sizes="40px" className="w-10 shrink-0" />
      <div className="min-w-0 flex-1">
        <p className={`truncate text-sm ${isCurrent ? 'text-crimson-500' : 'text-white'}`}>
          {entry.track.title}
        </p>
        <p className="truncate text-xs text-fog-500">{entry.track.artist_name}</p>
      </div>
      {isCurrent ? (
        <LuAudioLines size={16} className="text-crimson-500" />
      ) : (
        <>
          <span className="text-xs tabular-nums text-fog-500 group-hover:hidden">
            {formatTime(entry.track.duration)}
          </span>
          <button
            onClick={(e) => {
              e.stopPropagation()
              removeAt(at)
            }}
            aria-label={t('player.remove')}
            className="hidden p-1 text-fog-500 hover:text-white group-hover:block"
          >
            <LuX size={16} />
          </button>
        </>
      )}
    </div>
  )

  return (
    <div className="h-full overflow-y-auto">
      {current && (
        <>
          <p className="px-2 pb-1 text-xs font-semibold uppercase tracking-wider text-fog-500">
            {t('player.nowPlaying')}
          </p>
          {row(current, index, true)}
        </>
      )}
      <p className="px-2 pb-1 pt-4 text-xs font-semibold uppercase tracking-wider text-fog-500">
        {t('player.queue')}
      </p>
      {upcoming.length === 0 ? (
        <p className="px-2 text-sm text-fog-500">{t('player.queueEmpty')}</p>
      ) : (
        upcoming.map((entry, i) => row(entry, index + 1 + i, false))
      )}
      {hidden > 0 && (
        <p className="px-2 pt-2 text-xs text-fog-500">
          {t('player.moreInQueue', { count: hidden })}
        </p>
      )}
    </div>
  )
}
