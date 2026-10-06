/* eslint-disable react-refresh/only-export-components */
import { useState } from 'react'
import { Link } from 'react-router'
import { LuArrowDownUp, LuCheck, LuPause, LuPlay } from 'react-icons/lu'
import { useTranslation } from '@/hooks/useTranslation'
import type { MusicQuality } from '@/types/music'

// Small pieces shared by the music pages, the side panel and the player.

export const iconButton =
  'grid h-8 w-8 shrink-0 place-items-center rounded-full text-fog-600 transition-colors hover:bg-white/7 hover:text-white'

export const pillButton =
  'inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full bg-white/7 px-3.5 text-[13px] font-semibold text-white transition-colors hover:bg-white/12 disabled:opacity-40'

export const sortButton =
  'inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap px-1.5 text-[13px] font-semibold text-fog-600 transition-colors hover:text-white'

// A player button; `on` lights it red with a dot under it.
export const playerButton = (on = false, size = 'h-8 w-8') =>
  `relative grid ${size} shrink-0 place-items-center transition-[color,transform] hover:scale-[1.04] ${
    on
      ? "text-crimson-500 after:absolute after:bottom-0 after:left-1/2 after:h-1 after:w-1 after:-translate-x-1/2 after:rounded-full after:bg-current after:content-['']"
      : 'text-fog-600 hover:text-white'
  }`

// A card of the sound settings.
export const soundCard = 'rounded-[10px] bg-white/7 p-4'
export const soundTitle = 'mb-1 text-[15px] font-bold text-white'
export const soundHint = 'text-xs leading-normal text-fog-600'

// EqBars marks what is playing; they stand still while paused.
export function EqBars({ paused = false }: { paused?: boolean }) {
  return (
    <span className={`eq-bars ${paused ? 'paused' : ''}`} aria-hidden>
      <i />
      <i />
      <i />
    </span>
  )
}

const FAB_SIZES = {
  lg: ['h-14 w-14', 24],
  md: ['h-12 w-12', 22],
  sm: ['h-10 w-10', 20],
  xs: ['h-8 w-8', 16],
} as const

// PlayFab is the round red play/pause button.
export function PlayFab({
  playing,
  onClick,
  label,
  size = 'lg',
  className = '',
}: {
  playing: boolean
  onClick: (e: React.MouseEvent) => void
  label: string
  size?: keyof typeof FAB_SIZES
  className?: string
}) {
  const [box, icon] = FAB_SIZES[size]
  const Icon = playing ? LuPause : LuPlay
  return (
    <button
      onClick={onClick}
      aria-label={label}
      title={label}
      className={`grid shrink-0 place-items-center rounded-full bg-crimson-500 text-white shadow-[0_8px_24px_rgb(0_0_0/0.3)] transition hover:scale-[1.04] hover:brightness-110 ${box} ${className}`}
    >
      <Icon size={icon} className={`fill-current ${playing ? '' : 'ml-0.5'}`} />
    </button>
  )
}

// QualityBadge flags lossless and Hi-Res music.
export function QualityBadge({ quality }: { quality: '' | MusicQuality | null }) {
  const { t } = useTranslation('music')
  if (!quality) return null
  return (
    <span className="inline-block shrink-0 rounded bg-white/12 px-[5px] align-[1px] text-[10px] font-bold leading-4 tracking-[0.02em] text-white">
      {t(`quality.${quality}`)}
    </span>
  )
}

export function Chip({
  selected,
  onClick,
  children,
  className = '',
  ...rest
}: {
  selected: boolean
  onClick: () => void
  children: React.ReactNode
  className?: string
} & Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, 'onClick'>) {
  return (
    <button
      onClick={onClick}
      className={`h-8 shrink-0 whitespace-nowrap rounded-full px-3.5 text-sm transition-colors ${
        selected ? 'bg-white text-black' : 'bg-white/7 text-white hover:bg-white/12'
      } ${className}`}
      {...rest}
    >
      {children}
    </button>
  )
}

// SectionHead titles a shelf, with a link to the whole list.
export function SectionHead({ title, to }: { title: string; to?: string }) {
  const { t } = useTranslation('music')
  return (
    <div className="mb-2 flex items-baseline justify-between gap-4">
      <h2 className="text-xl font-extrabold tracking-[-0.02em] text-white @min-[600px]/main:text-2xl">
        {to ? (
          <Link to={to} className="hover:underline">
            {title}
          </Link>
        ) : (
          title
        )}
      </h2>
      {to && (
        <Link
          to={to}
          className="whitespace-nowrap text-sm font-bold text-fog-600 hover:text-white hover:underline"
        >
          {t('home.seeAll')}
        </Link>
      )}
    </div>
  )
}

// Shelf shows its cards on one row: as many as fit.
export function Shelf({ children }: { children: React.ReactNode }) {
  return (
    <div className="-mx-3 grid auto-rows-[0] grid-cols-[repeat(auto-fill,minmax(176px,1fr))] grid-rows-[auto] overflow-hidden">
      {children}
    </div>
  )
}

// CardGrid shows every card, wrapping.
export function CardGrid({ children }: { children: React.ReactNode }) {
  return (
    <div className="-mx-3 grid grid-cols-[repeat(auto-fill,minmax(150px,1fr))] gap-y-2 @min-[600px]/main:grid-cols-[repeat(auto-fill,minmax(176px,1fr))]">
      {children}
    </div>
  )
}

// SortMenu picks the order of a list.
export function SortMenu<T extends string>({
  value,
  options,
  onChange,
}: {
  value: T
  options: { value: T; label: string }[]
  onChange: (value: T) => void
}) {
  const { t } = useTranslation('music')
  const [open, setOpen] = useState(false)
  return (
    <div className="relative">
      <button
        onClick={() => setOpen(!open)}
        aria-expanded={open}
        title={t('library.sortBy')}
        className={sortButton}
      >
        <LuArrowDownUp size={16} />
        {options.find((o) => o.value === value)?.label}
      </button>
      {open && (
        <>
          <button
            aria-hidden
            tabIndex={-1}
            onClick={() => setOpen(false)}
            className="fixed inset-0 z-10 cursor-default"
          />
          <div
            role="menu"
            className="absolute right-0 top-full z-20 mt-1 min-w-[160px] overflow-hidden rounded-lg bg-[#2a2a2a] py-1 shadow-xl ring-1 ring-white/10"
          >
            {options.map((o) => (
              <button
                key={o.value}
                role="menuitemradio"
                aria-checked={o.value === value}
                onClick={() => {
                  onChange(o.value)
                  setOpen(false)
                }}
                className={`flex w-full items-center justify-between gap-3 px-4 py-2 text-left text-sm transition-colors hover:bg-white/10 ${
                  o.value === value ? 'text-crimson-500' : 'text-fog-800'
                }`}
              >
                {o.label}
                {o.value === value && <LuCheck size={16} />}
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  )
}
