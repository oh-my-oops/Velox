import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { LuSearch, LuX } from 'react-icons/lu'
import { Chip } from '@/components/music/ui'
import { useScrolledPast } from '@/hooks/useMusicPage'
import { useTranslation } from '@/hooks/useTranslation'
import { isTauri } from '@/platform'
import { AlbumsTab } from './components/AlbumsTab'
import { AllView } from './components/AllView'
import { ArtistsTab } from './components/ArtistsTab'
import { DownloadsTab } from './components/DownloadsTab'
import { HistoryTab } from './components/HistoryTab'
import { PlaylistsTab } from './components/PlaylistsTab'
import { SongsTab } from './components/SongsTab'
import { pageHead } from './components/shared'

const TABS = ['all', 'albums', 'artists', 'songs', 'playlists', 'history', 'downloads'] as const
type Tab = (typeof TABS)[number]
// Songs saved on the computer: the desktop app only.
const SHOWN = TABS.filter((x) => x !== 'downloads' || isTauri())

export default function MusicPage() {
  const { t } = useTranslation('music')
  const [params, setParams] = useSearchParams()
  const tab: Tab = SHOWN.find((x) => x === params.get('tab')) ?? 'all'
  const search = params.get('q') ?? ''
  const [query, setQuery] = useState(search)
  const scrolled = useScrolledPast(8)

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
      if (next === 'all') p.delete('tab')
      else p.set('tab', next)
      return p
    })

  return (
    <>
      <header className={`${pageHead} ${scrolled ? 'music-head-scrolled' : ''}`}>
        <h1 className="sr-only">{t('title')}</h1>
        <div
          role="tablist"
          className="flex min-w-0 gap-2 overflow-x-auto [scrollbar-width:none] @max-[600px]/main:[mask-image:linear-gradient(to_right,#000_calc(100%-24px),transparent)]"
        >
          {SHOWN.map((x) => (
            <Chip
              key={x}
              role="tab"
              aria-selected={tab === x}
              selected={tab === x}
              onClick={() => selectTab(x)}
            >
              {t(`tabs.${x}`)}
            </Chip>
          ))}
        </div>
        {tab !== 'playlists' && tab !== 'history' && tab !== 'downloads' && (
          // On a narrow page the box folds into an icon until it is used.
          <label className="ml-auto flex h-10 w-[260px] shrink-0 cursor-text items-center gap-2 rounded-full bg-ink-200 px-3.5 text-fog-500 shadow-[inset_0_0_0_1px_rgb(255_255_255/0.1)] transition-[width] duration-200 focus-within:text-white focus-within:shadow-[inset_0_0_0_1px_rgb(255_255_255/0.3)] @max-[840px]/main:w-10 @max-[840px]/main:cursor-pointer @max-[840px]/main:px-[11px] @max-[840px]/main:focus-within:w-[220px] @max-[840px]/main:focus-within:px-3.5 @max-[840px]/main:has-[input:not(:placeholder-shown)]:w-[220px] @max-[840px]/main:has-[input:not(:placeholder-shown)]:px-3.5">
            <LuSearch size={18} className="shrink-0" />
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t('search')}
              aria-label={t('search')}
              className="w-0 min-w-0 flex-1 bg-transparent text-sm text-white outline-none placeholder:text-fog-500"
            />
            {query && (
              <button
                onClick={() => setQuery('')}
                className="shrink-0 text-fog-500 hover:text-white"
                aria-label={t('clearSearch')}
              >
                <LuX size={16} />
              </button>
            )}
          </label>
        )}
      </header>

      {tab === 'all' ? (
        <AllView search={search} />
      ) : (
        <section className="mt-1 px-6 @max-[600px]/main:px-4">
          {tab === 'albums' && <AlbumsTab search={search} />}
          {tab === 'artists' && <ArtistsTab search={search} />}
          {tab === 'songs' && <SongsTab search={search} />}
          {tab === 'playlists' && <PlaylistsTab />}
          {tab === 'history' && <HistoryTab />}
          {tab === 'downloads' && <DownloadsTab />}
        </section>
      )}
    </>
  )
}
