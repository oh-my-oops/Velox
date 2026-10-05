import { useEffect } from 'react'
import { LuLoaderCircle, LuPlay, LuShuffle } from 'react-icons/lu'
import { useIntersectionObserver } from '@/hooks/useIntersectionObserver'

export const GRID =
  'grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6'

export function Spinner() {
  return (
    <div className="flex h-48 items-center justify-center text-fog-500">
      <LuLoaderCircle size={28} className="animate-spin" />
    </div>
  )
}

export function EmptyState({ icon, text }: { icon: React.ReactNode; text: string }) {
  return (
    <div className="flex h-56 flex-col items-center justify-center gap-3 rounded-lg bg-ink-100 px-6 text-center text-fog-500">
      {icon}
      <p className="max-w-md text-sm">{text}</p>
    </div>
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

interface DetailHeaderProps {
  art: React.ReactNode
  eyebrow: string
  title: string
  meta: React.ReactNode
  children?: React.ReactNode // action buttons
}

// DetailHeader is the top of the album, artist and playlist pages.
export function DetailHeader({ art, eyebrow, title, meta, children }: DetailHeaderProps) {
  return (
    <div className="flex flex-col items-center gap-6 text-center sm:flex-row sm:items-end sm:text-left">
      <div className="w-48 shrink-0 shadow-2xl shadow-black/50 sm:w-56">{art}</div>
      <div className="min-w-0 space-y-3">
        <p className="text-xs font-semibold uppercase tracking-widest text-fog-500">{eyebrow}</p>
        <h1 className="break-words text-3xl font-bold text-white sm:text-5xl">{title}</h1>
        <div className="text-sm text-fog-600">{meta}</div>
        <div className="flex flex-wrap items-center justify-center gap-3 pt-2 sm:justify-start">
          {children}
        </div>
      </div>
    </div>
  )
}

export function PlayButtons({
  onPlay,
  onShuffle,
  disabled,
  playLabel,
  shuffleLabel,
}: {
  onPlay: () => void
  onShuffle: () => void
  disabled?: boolean
  playLabel: string
  shuffleLabel: string
}) {
  return (
    <>
      <button
        onClick={onPlay}
        disabled={disabled}
        className="flex items-center gap-2 rounded-full bg-crimson-500 px-6 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-crimson-600 disabled:opacity-40"
      >
        <LuPlay size={16} className="fill-current" />
        {playLabel}
      </button>
      <button
        onClick={onShuffle}
        disabled={disabled}
        className="flex items-center gap-2 rounded-full bg-white/10 px-5 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-white/20 disabled:opacity-40"
      >
        <LuShuffle size={16} />
        {shuffleLabel}
      </button>
    </>
  )
}
