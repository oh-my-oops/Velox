import { useState } from 'react'
import { LuMusic, LuShuffle } from 'react-icons/lu'
import { TrackList } from '@/components/music/TrackList'
import { PlayFab, SortMenu, pillButton } from '@/components/music/ui'
import { fetchMusicTracks, useMusicTracks } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import type { MusicQuality } from '@/types/music'
import { EmptyState, LoadMore, QualityFilter, Spinner } from './shared'

// Shuffle-all takes a random sample: the queue stays a sane size.
const SHUFFLE_ALL_SIZE = 500
const SORTS = ['title', 'artist', 'album', 'added'] as const

export function SongsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState<(typeof SORTS)[number]>('title')
  const [quality, setQuality] = useState<MusicQuality>()
  const playTracks = useMusicStore((s) => s.playTracks)
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicTracks({
    search: search || undefined,
    quality,
    sort,
  })
  const tracks = data?.pages.flatMap((p) => p.items) ?? []
  const total = data?.pages[0]?.pagination?.total ?? tracks.length

  const shuffleAll = async () => {
    const sample = await fetchMusicTracks({
      search: search || undefined,
      quality,
      sort: 'random',
      limit: SHUFFLE_ALL_SIZE,
    })
    playTracks(sample, 0, { shuffle: true })
  }

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2.5">
        {tracks.length > 0 && (
          <PlayFab
            playing={false}
            onClick={() => playTracks(tracks)}
            label={t('actions.playAll')}
            size="sm"
          />
        )}
        <button onClick={shuffleAll} disabled={tracks.length === 0} className={pillButton}>
          <LuShuffle size={16} />
          {t('actions.shuffleAll')}
        </button>
        <QualityFilter value={quality} onChange={setQuality} />
        <span className="text-[13px] text-fog-600">{t('count.songs', { count: total })}</span>
        <span className="flex-1" />
        <SortMenu
          value={sort}
          options={SORTS.map((s) => ({ value: s, label: t(`sort.${s}`) }))}
          onChange={setSort}
        />
      </div>
      {isLoading ? (
        <Spinner />
      ) : tracks.length === 0 ? (
        <EmptyState
          icon={<LuMusic size={40} />}
          text={search || quality ? t('empty.search') : t('empty.library')}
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
    </>
  )
}
