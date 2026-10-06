import { useState } from 'react'
import { LuDisc3, LuLayoutGrid, LuList } from 'react-icons/lu'
import { AlbumCard, AlbumRow } from '@/components/music/MusicCards'
import { CardGrid, SortMenu, iconButton } from '@/components/music/ui'
import { useMusicAlbums } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import type { MusicQuality } from '@/types/music'
import { EmptyState, LoadMore, QualityFilter, Spinner } from './shared'

const SORTS = ['added', 'title', 'artist', 'year'] as const

export function AlbumsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState<(typeof SORTS)[number]>('added')
  const [quality, setQuality] = useState<MusicQuality>()
  const [grid, setGrid] = useState(true)
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicAlbums({
    search: search || undefined,
    quality,
    sort,
  })
  const albums = data?.pages.flatMap((p) => p.items) ?? []
  const total = data?.pages[0]?.pagination?.total ?? albums.length

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2.5">
        <QualityFilter value={quality} onChange={setQuality} />
        <span className="text-[13px] text-fog-600">{t('count.albums', { count: total })}</span>
        <span className="flex-1" />
        <SortMenu
          value={sort}
          options={SORTS.map((s) => ({ value: s, label: t(`sort.${s}`) }))}
          onChange={setSort}
        />
        <button
          onClick={() => setGrid(!grid)}
          aria-label={t('library.toggleView')}
          title={t('library.toggleView')}
          className={iconButton}
        >
          {grid ? <LuList size={18} /> : <LuLayoutGrid size={18} />}
        </button>
      </div>
      {isLoading ? (
        <Spinner />
      ) : albums.length === 0 ? (
        <EmptyState
          icon={<LuDisc3 size={40} />}
          text={search || quality ? t('empty.search') : t('empty.library')}
        />
      ) : (
        <>
          {grid ? (
            <CardGrid>
              {albums.map((album) => (
                <AlbumCard key={album.id} album={album} />
              ))}
            </CardGrid>
          ) : (
            <div className="-mx-2">
              {albums.map((album) => (
                <AlbumRow key={album.id} album={album} />
              ))}
            </div>
          )}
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
