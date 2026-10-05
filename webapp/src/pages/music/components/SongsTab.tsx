import { useState } from 'react'
import { LuMusic, LuShuffle } from 'react-icons/lu'
import { TrackList } from '@/components/music/TrackList'
import { Select } from '@/components/ui/Select'
import { fetchMusicTracks, useMusicTracks } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import { EmptyState, LoadMore, Spinner } from './shared'

// Shuffle-all takes a random sample: the queue stays a sane size.
const SHUFFLE_ALL_SIZE = 500

export function SongsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState('title')
  const playTracks = useMusicStore((s) => s.playTracks)
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicTracks({
    search: search || undefined,
    sort,
  })
  const tracks = data?.pages.flatMap((p) => p.items) ?? []

  const shuffleAll = async () => {
    const sample = await fetchMusicTracks({
      search: search || undefined,
      sort: 'random',
      limit: SHUFFLE_ALL_SIZE,
    })
    playTracks(sample, 0, { shuffle: true })
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <button
          onClick={shuffleAll}
          disabled={tracks.length === 0}
          className="flex items-center gap-2 rounded-full bg-crimson-500 px-5 py-2 text-sm font-semibold text-white transition-colors hover:bg-crimson-600 disabled:opacity-40"
        >
          <LuShuffle size={16} />
          {t('actions.shuffleAll')}
        </button>
        <Select size="sm" value={sort} onChange={(e) => setSort(e.target.value)}>
          {['title', 'artist', 'album', 'added'].map((s) => (
            <option key={s} value={s}>
              {t(`sort.${s}`)}
            </option>
          ))}
        </Select>
      </div>
      {isLoading ? (
        <Spinner />
      ) : tracks.length === 0 ? (
        <EmptyState
          icon={<LuMusic size={40} />}
          text={search ? t('empty.search') : t('empty.library')}
        />
      ) : (
        <>
          {/* Playing from the list queues everything loaded so far. */}
          <TrackList tracks={tracks} onPlay={(i) => playTracks(tracks, i)} />
          <LoadMore
            hasNextPage={hasNextPage}
            isFetchingNextPage={isFetchingNextPage}
            fetchNextPage={fetchNextPage}
          />
        </>
      )}
    </div>
  )
}
