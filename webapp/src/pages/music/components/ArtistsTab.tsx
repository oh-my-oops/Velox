import { useState } from 'react'
import { LuMicVocal } from 'react-icons/lu'
import { ArtistCard } from '@/components/music/MusicCards'
import { CardGrid, SortMenu } from '@/components/music/ui'
import { useMusicArtists } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { EmptyState, LoadMore, Spinner } from './shared'

const SORTS = ['name', 'added'] as const

export function ArtistsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState<(typeof SORTS)[number]>('name')
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicArtists({
    search: search || undefined,
    sort,
  })
  const artists = data?.pages.flatMap((p) => p.items) ?? []
  const total = data?.pages[0]?.pagination?.total ?? artists.length

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2.5">
        <span className="text-[13px] text-fog-600">{t('count.artists', { count: total })}</span>
        <span className="flex-1" />
        <SortMenu
          value={sort}
          options={SORTS.map((s) => ({ value: s, label: t(`sort.${s}`) }))}
          onChange={setSort}
        />
      </div>
      {isLoading ? (
        <Spinner />
      ) : artists.length === 0 ? (
        <EmptyState
          icon={<LuMicVocal size={40} />}
          text={search ? t('empty.search') : t('empty.library')}
        />
      ) : (
        <>
          <CardGrid>
            {artists.map((artist) => (
              <ArtistCard key={artist.id} artist={artist} />
            ))}
          </CardGrid>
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
