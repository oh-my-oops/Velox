import { Link } from 'react-router'
import { useTranslation } from '@/hooks/useTranslation'

// MoviesTvSwitch moves between Movies and Series, which share one tab on phones.
export function MoviesTvSwitch({ current }: { current: 'movies' | 'series' }) {
  const { t } = useTranslation('navigation')

  return (
    <div className="mb-2 flex gap-2 lg:hidden">
      {(['movies', 'series'] as const).map((page) => (
        <Link
          key={page}
          to={`/${page}`}
          aria-current={page === current ? 'page' : undefined}
          className={`flex h-8 items-center rounded-full px-3.5 text-sm font-semibold transition-colors ${
            page === current ? 'bg-white text-black' : 'bg-white/7 text-white hover:bg-white/12'
          }`}
        >
          {t(`nav.${page}`)}
        </Link>
      ))}
    </div>
  )
}
