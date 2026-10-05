import { useState } from 'react'
import { LuDisc3 } from 'react-icons/lu'
import { AlbumCard } from '@/components/music/MusicCards'
import { Select } from '@/components/ui/Select'
import { useMusicAlbums } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { EmptyState, GRID, LoadMore, Spinner } from './shared'

export function AlbumsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const [sort, setSort] = useState('title')
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicAlbums({
    search: search || undefined,
    sort,
  })
  const albums = data?.pages.flatMap((p) => p.items) ?? []

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        <Select size="sm" value={sort} onChange={(e) => setSort(e.target.value)}>
          {['title', 'artist', 'year', 'added'].map((s) => (
            <option key={s} value={s}>
              {t(`sort.${s}`)}
            </option>
          ))}
        </Select>
      </div>
      {isLoading ? (
        <Spinner />
      ) : albums.length === 0 ? (
        <EmptyState
          icon={<LuDisc3 size={40} />}
          text={search ? t('empty.search') : t('empty.library')}
        />
      ) : (
        <>
          <div className={GRID}>
            {albums.map((album) => (
              <AlbumCard key={album.id} album={album} />
            ))}
          </div>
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
