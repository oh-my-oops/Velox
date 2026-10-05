import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { LuSearch, LuX } from 'react-icons/lu'
import { useTranslation } from '@/hooks/useTranslation'
import { AlbumsTab } from './components/AlbumsTab'
import { ArtistsTab } from './components/ArtistsTab'
import { PlaylistsTab } from './components/PlaylistsTab'
import { SongsTab } from './components/SongsTab'

const TABS = ['albums', 'artists', 'songs', 'playlists'] as const
type Tab = (typeof TABS)[number]

export default function MusicPage() {
  const { t } = useTranslation('music')
  const [params, setParams] = useSearchParams()
  const tab: Tab = TABS.find((x) => x === params.get('tab')) ?? 'albums'
  const search = params.get('q') ?? ''
  const [query, setQuery] = useState(search)

  // Typing updates the URL (and the lists) once it pauses.
  useEffect(() => {
    if (query.trim() === search) return
    const timer = setTimeout(() => {
      setParams(
        (p) => {
          if (query.trim()) p.set('q', query.trim())
          else p.delete('q')
          return p
        },
        { replace: true },
      )
    }, 300)
    return () => clearTimeout(timer)
  }, [query, search, setParams])

  const selectTab = (next: Tab) =>
    setParams((p) => {
      p.set('tab', next)
      return p
    })

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <h1 className="text-3xl font-bold text-white">{t('title')}</h1>
        {tab !== 'playlists' && (
          <div className="relative w-full sm:w-72">
            <LuSearch
              size={16}
              className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fog-500"
            />
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t('search')}
              className="w-full rounded-full bg-ink-200 py-2 pl-9 pr-9 text-sm text-white outline-none ring-1 ring-white/10 transition-all placeholder:text-fog-500 focus:ring-white/30"
            />
            {query && (
              <button
                onClick={() => setQuery('')}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-fog-500 hover:text-white"
                aria-label="Clear"
              >
                <LuX size={16} />
              </button>
            )}
          </div>
        )}
      </div>

      <div className="flex gap-2 overflow-x-auto">
        {TABS.map((x) => (
          <button
            key={x}
            onClick={() => selectTab(x)}
            className={`shrink-0 rounded-full px-4 py-1.5 text-sm font-medium transition-colors ${
              tab === x ? 'bg-white text-black' : 'bg-ink-200 text-fog-700 hover:bg-ink-300'
            }`}
          >
            {t(`tabs.${x}`)}
          </button>
        ))}
      </div>

      {tab === 'albums' && <AlbumsTab search={search} />}
      {tab === 'artists' && <ArtistsTab search={search} />}
      {tab === 'songs' && <SongsTab search={search} />}
      {tab === 'playlists' && <PlaylistsTab />}
    </div>
  )
}
