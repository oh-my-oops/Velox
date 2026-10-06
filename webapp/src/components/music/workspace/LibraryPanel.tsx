import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router'
import { LuLibrary, LuList, LuPlus, LuSearch, LuVolume2, LuX } from 'react-icons/lu'
import { MusicCover } from '../MusicCover'
import { PlaylistCover } from '../MusicCards'
import { NewPlaylistModal } from '../NewPlaylistModal'
import { Chip, iconButton, sortButton } from '../ui'
import { LoadMore } from '@/pages/music/components/shared'
import {
  useMusicAlbums,
  useMusicArtists,
  useMusicHistory,
  useMusicPlaylists,
} from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import type { ImageResource } from '@/types/api'
import type { MusicPlaylist } from '@/types/music'

type Filter = 'playlists' | 'albums' | 'artists'
const FILTERS: Filter[] = ['playlists', 'albums', 'artists']

interface Item {
  kind: Filter
  id: number
  to: string
  title: string
  sub: string
  image?: ImageResource | null
  playlist?: MusicPlaylist
}

// LibraryPanel lists the playlists, albums and artists on the left of the
// music pages: playlists last changed first, albums last played (then last
// added) first, artists A–Z; or everything by name. Below 1280px it narrows
// to the covers alone.
export function LibraryPanel() {
  const { t } = useTranslation('music')
  const { pathname } = useLocation()
  const playingAlbum = useMusicStore((s) => s.queue[s.index]?.track.album_id)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const [filter, setFilter] = useState<Filter | null>(null)
  const [byName, setByName] = useState(false)
  const [text, setText] = useState<string | null>(null) // null: search closed
  const [query, setQuery] = useState('')
  const [creating, setCreating] = useState(false)

  // The lists follow the search box once typing pauses.
  useEffect(() => {
    const q = text?.trim() ?? ''
    if (q === query) return
    const timer = setTimeout(() => setQuery(q), 300)
    return () => clearTimeout(timer)
  }, [text, query])

  const { data: playlists = [] } = useMusicPlaylists()
  const { data: history } = useMusicHistory('recent')
  const albums = useMusicAlbums({ sort: byName ? 'title' : 'added', search: query || undefined })
  const artists = useMusicArtists({ search: query || undefined })

  const items: Item[] = []
  if (!filter || filter === 'playlists') {
    const q = query.toLowerCase()
    const list = playlists.filter((p) => p.name.toLowerCase().includes(q))
    if (byName) list.sort((a, b) => a.name.localeCompare(b.name))
    for (const p of list) {
      items.push({
        kind: 'playlists',
        id: p.id,
        to: `/music/playlists/${p.id}`,
        title: p.name,
        sub: `${t('labels.playlist')} · ${t('count.songs', { count: p.track_count })}`,
        playlist: p,
      })
    }
  }
  if (!filter || filter === 'albums') {
    const seen = new Set<number>()
    const add = (id: number, title: string, artist: string, image: ImageResource | null) => {
      if (seen.has(id)) return
      seen.add(id)
      items.push({
        kind: 'albums',
        id,
        to: `/music/albums/${id}`,
        title,
        sub: `${t('labels.album')} · ${artist}`,
        image,
      })
    }
    if (!byName && !query) {
      for (const tr of history?.pages[0]?.items ?? []) {
        add(tr.album_id, tr.album_title, tr.album_artist_name || tr.artist_name, tr.cover)
      }
    }
    for (const a of albums.data?.pages.flatMap((p) => p.items) ?? []) {
      add(a.id, a.title, a.artist_name, a.cover)
    }
  }
  // Artists come after every album has loaded.
  const showArtists = (!filter && !albums.hasNextPage) || filter === 'artists'
  if (showArtists) {
    for (const a of artists.data?.pages.flatMap((p) => p.items) ?? []) {
      items.push({
        kind: 'artists',
        id: a.id,
        to: `/music/artists/${a.id}`,
        title: a.name,
        sub: t('labels.artist'),
        image: a.image,
      })
    }
  }
  const more =
    filter === 'playlists' ? null : filter === 'albums' || !showArtists ? albums : artists

  return (
    <aside
      aria-label={t('library.title')}
      className="hidden min-h-0 flex-col overflow-hidden rounded-lg bg-[#121212] lg:flex"
    >
      <div className="flex flex-col items-center gap-2 px-0 pb-2 pt-3 xl:flex-row xl:justify-between xl:pl-4 xl:pr-3">
        <h2
          title={t('library.title')}
          className="inline-flex h-10 items-center gap-3 text-base font-bold text-fog-600"
        >
          <LuLibrary size={24} />
          <span className="max-xl:hidden">{t('library.title')}</span>
        </h2>
        <button
          onClick={() => setCreating(true)}
          aria-label={t('actions.newPlaylist')}
          title={t('actions.newPlaylist')}
          className={iconButton}
        >
          <LuPlus size={20} />
        </button>
      </div>

      <div className="flex gap-2 px-4 pb-2.5 pt-1.5 max-xl:hidden">
        {filter && (
          <Chip
            selected={false}
            onClick={() => setFilter(null)}
            aria-label={t('library.clearFilter')}
            className="grid w-8 place-items-center !px-0"
          >
            <LuX size={16} />
          </Chip>
        )}
        {FILTERS.filter((f) => !filter || f === filter).map((f) => (
          <Chip
            key={f}
            selected={filter === f}
            aria-pressed={filter === f}
            onClick={() => setFilter(filter === f ? null : f)}
          >
            {t(`tabs.${f}`)}
          </Chip>
        ))}
      </div>

      <div className="flex items-center justify-between gap-2 pb-1 pl-3 pr-2.5 max-xl:hidden">
        {text === null ? (
          <button
            onClick={() => setText('')}
            aria-label={t('library.search')}
            title={t('library.search')}
            className={iconButton}
          >
            <LuSearch size={18} />
          </button>
        ) : (
          <label className="flex h-8 min-w-0 flex-1 items-center gap-2 rounded bg-white/12 px-2 text-fog-600 focus-within:text-white">
            <LuSearch size={16} className="shrink-0" />
            <input
              value={text}
              onChange={(e) => setText(e.target.value)}
              onBlur={() => !text.trim() && setText(null)}
              onKeyDown={(e) => e.key === 'Escape' && setText(null)}
              placeholder={t('library.search')}
              aria-label={t('library.search')}
              className="min-w-0 flex-1 bg-transparent text-sm text-white outline-none placeholder:text-fog-500"
              autoFocus
            />
          </label>
        )}
        <button
          onClick={() => setByName(!byName)}
          title={t('library.sortBy')}
          className={sortButton}
        >
          {byName ? t('sort.name') : t('library.recent')}
          <LuList size={16} />
        </button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-2 [scrollbar-color:var(--color-ink-400)_transparent] [scrollbar-width:thin]">
        {items.map((item) => {
          const current = item.kind === 'albums' && item.id === playingAlbum
          return (
            <Link
              key={`${item.kind}-${item.id}`}
              to={item.to}
              title={item.title}
              className={`grid items-center justify-center gap-3 rounded-md px-0 py-1.5 transition-colors xl:grid-cols-[48px_minmax(0,1fr)_auto] xl:justify-stretch xl:p-2 ${
                pathname === item.to ? 'bg-white/12' : 'hover:bg-white/7'
              }`}
            >
              {item.playlist ? (
                <PlaylistCover playlist={item.playlist} sizes="48px" className="w-12 !rounded" />
              ) : (
                <MusicCover
                  image={item.image}
                  alt=""
                  sizes="48px"
                  kind={item.kind === 'artists' ? 'artist' : 'album'}
                  className={`w-12 ${item.kind === 'artists' ? '' : '!rounded'}`}
                />
              )}
              <span className="min-w-0 max-xl:hidden">
                <span
                  className={`block truncate text-[15px] font-medium ${current ? 'text-crimson-500' : 'text-white'}`}
                >
                  {item.title}
                </span>
                <span className="mt-0.5 block truncate text-[13px] text-fog-600">{item.sub}</span>
              </span>
              {current && isPlaying && (
                <LuVolume2 size={16} className="text-crimson-500 max-xl:hidden" />
              )}
            </Link>
          )
        })}
        {more && (
          <LoadMore
            hasNextPage={more.hasNextPage}
            isFetchingNextPage={more.isFetchingNextPage}
            fetchNextPage={more.fetchNextPage}
          />
        )}
      </div>

      {creating && <NewPlaylistModal onClose={() => setCreating(false)} />}
    </aside>
  )
}
