import { useState } from 'react'
import { NewPlaylistCard, PlaylistCard } from '@/components/music/MusicCards'
import { NewPlaylistModal } from '@/components/music/NewPlaylistModal'
import { CardGrid, SortMenu } from '@/components/music/ui'
import { useMusicPlaylists } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { Spinner } from './shared'

const SORTS = ['recent', 'name'] as const

export function PlaylistsTab() {
  const { t } = useTranslation('music')
  const { data: playlists = [], isLoading } = useMusicPlaylists()
  // The server lists the last changed first.
  const [sort, setSort] = useState<(typeof SORTS)[number]>('recent')
  const [creating, setCreating] = useState(false)

  if (isLoading) return <Spinner />
  const list =
    sort === 'name' ? [...playlists].sort((a, b) => a.name.localeCompare(b.name)) : playlists
  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2.5">
        <span className="text-[13px] text-fog-600">
          {t('count.playlists', { count: playlists.length })}
        </span>
        <span className="flex-1" />
        <SortMenu
          value={sort}
          options={SORTS.map((s) => ({
            value: s,
            label: s === 'recent' ? t('library.recent') : t('sort.name'),
          }))}
          onChange={setSort}
        />
      </div>
      <CardGrid>
        <NewPlaylistCard onClick={() => setCreating(true)} />
        {list.map((playlist) => (
          <PlaylistCard key={playlist.id} playlist={playlist} />
        ))}
      </CardGrid>
      {creating && <NewPlaylistModal onClose={() => setCreating(false)} />}
    </>
  )
}
