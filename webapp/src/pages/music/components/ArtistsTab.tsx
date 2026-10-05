import { LuMicVocal } from 'react-icons/lu'
import { ArtistCard } from '@/components/music/MusicCards'
import { useMusicArtists } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { EmptyState, GRID, LoadMore, Spinner } from './shared'

export function ArtistsTab({ search }: { search: string }) {
  const { t } = useTranslation('music')
  const { data, isLoading, hasNextPage, isFetchingNextPage, fetchNextPage } = useMusicArtists({
    search: search || undefined,
  })
  const artists = data?.pages.flatMap((p) => p.items) ?? []

  if (isLoading) return <Spinner />
  if (artists.length === 0) {
    return (
      <EmptyState
        icon={<LuMicVocal size={40} />}
        text={search ? t('empty.search') : t('empty.library')}
      />
    )
  }
  return (
    <>
      <div className={GRID}>
        {artists.map((artist) => (
          <ArtistCard key={artist.id} artist={artist} />
        ))}
      </div>
      <LoadMore
        hasNextPage={hasNextPage}
        isFetchingNextPage={isFetchingNextPage}
        fetchNextPage={fetchNextPage}
      />
    </>
  )
}
