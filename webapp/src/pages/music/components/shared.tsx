import { Fragment, useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { LuArrowLeft, LuLoaderCircle } from 'react-icons/lu'
import { PlayFab } from '@/components/music/ui'
import { useIntersectionObserver } from '@/hooks/useIntersectionObserver'
import { Segmented } from '@/components/ui/Segmented'
import { usePageColor, useScrolledPast } from '@/hooks/useMusicPage'
import { useTranslation } from '@/hooks/useTranslation'
import type { MusicQuality } from '@/types/music'

// A section of a music page: its side margins follow the page width.
export const section = 'mt-7 px-6 @max-[600px]/main:mt-6 @max-[600px]/main:px-4'

// The bar at the top of a music page; it takes the page colour once the page
// has scrolled.
export const pageHead =
  'sticky top-0 z-[5] flex min-h-16 items-center gap-3 px-6 py-3 transition-colors duration-200 @max-[600px]/main:px-4'

export function Spinner() {
  return (
    <div className="flex h-48 items-center justify-center text-fog-500">
      <LuLoaderCircle size={28} className="animate-spin" />
    </div>
  )
}

export function EmptyState({ icon, text }: { icon: React.ReactNode; text: string }) {
  return (
    <div className="flex h-56 flex-col items-center justify-center gap-3 rounded-lg bg-white/[0.04] px-6 text-center text-fog-500">
      {icon}
      <p className="max-w-md text-sm">{text}</p>
    </div>
  )
}

// QualityFilter narrows a list to lossless or Hi-Res music.
export function QualityFilter({
  value,
  onChange,
}: {
  value: MusicQuality | undefined
  onChange: (quality: MusicQuality | undefined) => void
}) {
  const { t } = useTranslation('music')
  return (
    <Segmented<MusicQuality | undefined>
      options={[
        { value: undefined, label: t('quality.any') },
        { value: 'lossless', label: t('quality.lossless') },
        { value: 'hires', label: t('quality.hires') },
      ]}
      value={value}
      onChange={onChange}
    />
  )
}

interface LoadMoreProps {
  hasNextPage: boolean
  isFetchingNextPage: boolean
  fetchNextPage: () => unknown
}

// LoadMore fetches the next page when it scrolls into view.
export function LoadMore({ hasNextPage, isFetchingNextPage, fetchNextPage }: LoadMoreProps) {
  const { targetRef, isIntersecting } = useIntersectionObserver({ rootMargin: '400px' })

  useEffect(() => {
    if (isIntersecting && hasNextPage && !isFetchingNextPage) fetchNextPage()
  }, [isIntersecting, hasNextPage, isFetchingNextPage, fetchNextPage])

  if (!hasNextPage) return null
  return (
    <div ref={targetRef} className="flex h-20 items-center justify-center text-fog-500">
      <LuLoaderCircle size={24} className="animate-spin" />
    </div>
  )
}

interface DetailPageProps {
  kind: React.ReactNode // "Album", with its quality badge
  title: string
  art: React.ReactNode
  meta: React.ReactNode[] // shown with dots between them
  color: string // of the cover: the page is tinted with it
  playing: boolean
  onPlay?: () => void // no play button without it
  actions: React.ReactNode // the buttons after play
  children: React.ReactNode
}

// DetailPage is an album, artist or playlist page: a hero in the colour of
// the cover, a row of buttons, then the songs. Once the hero scrolls away,
// the bar at the top shows play and the title.
export function DetailPage({
  kind,
  title,
  art,
  meta,
  color,
  playing,
  onPlay,
  actions,
  children,
}: DetailPageProps) {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const heroRef = useRef<HTMLDivElement>(null)
  const [heroHeight, setHeroHeight] = useState(300)
  const scrolled = useScrolledPast(heroHeight - 80)
  const playLabel = playing ? t('player.pause') : t('actions.play')
  usePageColor(color)

  useEffect(() => {
    const hero = heroRef.current
    if (!hero) return
    const observer = new ResizeObserver(() => setHeroHeight(hero.offsetHeight))
    observer.observe(hero)
    return () => observer.disconnect()
  }, [])

  const shown = scrolled ? 'opacity-100' : 'pointer-events-none opacity-0'
  return (
    <div>
      <header className={`${pageHead} -mb-16 ${scrolled ? 'music-head-scrolled' : ''}`}>
        <button
          onClick={() => navigate(-1)}
          aria-label={t('actions.back')}
          title={t('actions.back')}
          className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-black/55 text-white transition-colors hover:bg-black/75"
        >
          <LuArrowLeft size={18} />
        </button>
        {onPlay && (
          <PlayFab
            playing={playing}
            onClick={onPlay}
            label={playLabel}
            size="sm"
            className={`transition-opacity ${shown}`}
          />
        )}
        <span
          aria-hidden
          className={`truncate text-[22px] font-extrabold tracking-[-0.02em] text-white transition-opacity ${shown}`}
        >
          {title}
        </span>
      </header>

      <div
        ref={heroRef}
        className="music-hero flex items-end gap-6 px-6 pb-6 pt-[84px] @max-[560px]/main:flex-col @max-[560px]/main:items-start @max-[560px]/main:px-4 @max-[560px]/main:pb-5 @max-[560px]/main:pt-[72px]"
      >
        <div className="w-[clamp(128px,24cqi,232px)] shrink-0 @max-[560px]/main:w-[min(60%,240px)] @max-[560px]/main:self-center">
          {art}
        </div>
        <div className="min-w-0">
          <p className="flex items-center gap-2 text-sm font-medium text-white">{kind}</p>
          <h1 className="mb-3.5 mt-2 text-[clamp(32px,8.4cqi,96px)] font-extrabold leading-none tracking-[-0.045em] text-white [overflow-wrap:anywhere]">
            {title}
          </h1>
          <div className="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-sm text-white/75">
            {meta.filter(Boolean).map((m, i) => (
              <Fragment key={i}>
                {i > 0 && <span aria-hidden>•</span>}
                {m}
              </Fragment>
            ))}
          </div>
        </div>
      </div>

      <div className="music-hero-body px-6 @max-[560px]/main:px-4">
        <div className="flex items-center gap-5 py-6 @max-[560px]/main:gap-3.5">
          {onPlay && <PlayFab playing={playing} onClick={onPlay} label={playLabel} />}
          {actions}
        </div>
        {children}
      </div>
    </div>
  )
}
