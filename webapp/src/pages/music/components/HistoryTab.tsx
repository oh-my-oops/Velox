import { useState } from 'react'
import { LuHistory, LuTrash2 } from 'react-icons/lu'
import { TrackRow } from '@/components/music/TrackRow'
import { pillButton } from '@/components/music/ui'
import { Segmented } from '@/components/ui/Segmented'
import { useClearMusicHistory, useMusicHistory } from '@/hooks/stores/useMusic'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import { EmptyState, LoadMore, Spinner } from './shared'
import { confirmed } from '@/lib/desktop/confirm'

type HistorySort = 'recent' | 'most_played'

// HistoryTab lists the songs the user listened to, most recent or most played
// first.
export function HistoryTab() {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState<HistorySort>('recent')
  const playTracks = useMusicStore((s) => s.playTracks)
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicHistory(sort)
  const clear = useClearMusicHistory()
  const { menu, modal } = useTrackMenu()
  const tracks = data?.pages.flatMap((p) => p.items) ?? []
  const mostPlayed = sort === 'most_played'

  const clearHistory = async () => {
    if (await confirmed(t('history.clearConfirm'))) clear.mutate()
  }

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2.5">
        <Segmented<HistorySort>
          options={[
            { value: 'recent', label: t('history.recent') },
            { value: 'most_played', label: t('history.mostPlayed') },
          ]}
          value={sort}
          onChange={setSort}
        />
        <span className="flex-1" />
        <button
          onClick={clearHistory}
          disabled={tracks.length === 0 || clear.isPending}
          className={pillButton}
        >
          <LuTrash2 size={16} />
          {t('history.clear')}
        </button>
      </div>
      {isLoading ? (
        <Spinner />
      ) : tracks.length === 0 ? (
        <EmptyState icon={<LuHistory size={40} />} text={t('history.empty')} />
      ) : (
        <>
          <div className="-mx-2">
            {tracks.map((track, i) => (
              <TrackRow
                key={track.id}
                track={track}
                onPlay={() => playTracks(tracks, i)}
                rank={mostPlayed ? i + 1 : undefined}
                aside={
                  mostPlayed ? t('history.plays', { count: track.play_count ?? 0 }) : undefined
                }
                menu={menu(track)}
              />
            ))}
          </div>
          <LoadMore
            hasNextPage={hasNextPage}
            isFetchingNextPage={isFetchingNextPage}
            fetchNextPage={fetchNextPage}
          />
        </>
      )}
      {modal}
    </>
  )
}
