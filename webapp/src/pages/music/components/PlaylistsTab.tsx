import { LuListMusic } from 'react-icons/lu'
import { PlaylistCard } from '@/components/music/MusicCards'
import { useMusicPlaylists } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { EmptyState, GRID, Spinner } from './shared'

export function PlaylistsTab() {
  const { t } = useTranslation('music')
  const { data: playlists, isLoading } = useMusicPlaylists()

  if (isLoading) return <Spinner />
  if (!playlists?.length)
    return <EmptyState icon={<LuListMusic size={40} />} text={t('empty.playlists')} />
  return (
    <div className={GRID}>
      {playlists.map((playlist) => (
        <PlaylistCard key={playlist.id} playlist={playlist} />
      ))}
    </div>
  )
}
