import { TrackRow } from './TrackRow'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'

// Rendering thousands of rows would only slow the panel down.
const SHOWN = 200
const heading = 'mb-2 mt-3 text-base font-bold text-white'

// QueueView lists what is playing and what comes next.
export function QueueView() {
  const { t } = useTranslation('music')
  const queue = useMusicStore((s) => s.queue)
  const index = useMusicStore((s) => s.index)
  const jumpTo = useMusicStore((s) => s.jumpTo)
  const removeAt = useMusicStore((s) => s.removeAt)
  const togglePlay = useMusicStore((s) => s.togglePlay)

  const current = queue[index]
  const upcoming = queue.slice(index + 1, index + 1 + SHOWN)
  const hidden = queue.length - (index + 1) - upcoming.length

  return (
    <div>
      {current && (
        <>
          <h3 className={heading}>{t('player.nowPlaying')}</h3>
          <div className="-mx-2">
            <TrackRow track={current.track} current onPlay={togglePlay} aside={false} />
          </div>
        </>
      )}
      <h3 className={heading}>{t('player.queue')}</h3>
      {upcoming.length === 0 ? (
        <p className="text-sm text-fog-500">{t('player.queueEmpty')}</p>
      ) : (
        <div className="-mx-2">
          {upcoming.map((entry, i) => (
            <TrackRow
              key={entry.qid}
              track={entry.track}
              current={false}
              onPlay={() => jumpTo(index + 1 + i)}
              aside={false}
              onRemove={() => removeAt(index + 1 + i)}
            />
          ))}
        </div>
      )}
      {hidden > 0 && (
        <p className="py-2 text-[13px] text-fog-500">
          {t('player.moreInQueue', { count: hidden })}
        </p>
      )}
    </div>
  )
}
