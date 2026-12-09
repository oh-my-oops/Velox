import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router'
import { LuHouse, LuFilm, LuFolderOpen, LuMonitorPlay, LuMusic } from 'react-icons/lu'
import { useAuthStore } from '@/stores/auth'
import { useTranslation } from '@/hooks/useTranslation'
import { useHasMusicLibrary } from '@/hooks/stores/useMusic'

const mobileItems = [
  { labelKey: 'nav.home', path: '/', icon: LuHouse },
  // Movies and Series share one tab; their pages switch between the two.
  { labelKey: 'nav.moviesTv', path: '/movies', icon: LuFilm },
  { labelKey: 'nav.music', path: '/music', icon: LuMusic },
  { labelKey: 'nav.liveTv', path: '/livetv', icon: LuMonitorPlay, isLive: true },
  { labelKey: 'nav.browse', path: '/browse', icon: LuFolderOpen },
]

const VIDEO_PATH_KEY = 'velox-movies-tv-tab'

export function MobileTabBar() {
  const location = useLocation()
  const { isAuthenticated } = useAuthStore()
  const { t } = useTranslation('navigation')
  const hasMusic = useHasMusicLibrary()
  const items = mobileItems.filter((item) => item.path !== '/music' || hasMusic)

  // The Movies & TV tab reopens whichever of the two was open last, also after
  // the app is opened again.
  const [videoPath, setVideoPath] = useState(() =>
    localStorage.getItem(VIDEO_PATH_KEY) === '/series' ? '/series' : '/movies',
  )
  if (
    (location.pathname === '/movies' || location.pathname === '/series') &&
    location.pathname !== videoPath
  ) {
    setVideoPath(location.pathname)
  }
  useEffect(() => {
    localStorage.setItem(VIDEO_PATH_KEY, videoPath)
  }, [videoPath])

  if (!isAuthenticated) return null

  return (
    <nav className="fixed inset-x-0 bottom-0 z-50 border-t border-white/5 bg-black/95 px-2 pb-[max(env(safe-area-inset-bottom),0.75rem)] pt-2 backdrop-blur-md lg:hidden">
      <div
        className={`mx-auto grid max-w-md gap-1 md:max-w-3xl ${items.length > 4 ? 'grid-cols-5' : 'grid-cols-4'}`}
      >
        {items.map((item) => {
          const path = item.path === '/movies' ? videoPath : item.path
          const isActive = location.pathname === path
          const Icon = item.icon

          return (
            <Link
              key={item.path}
              to={path}
              aria-current={isActive ? 'page' : undefined}
              className={`relative flex flex-col items-center gap-1 rounded-sm px-2 py-2 text-[11px] font-medium transition-colors max-[360px]:text-[10px] ${
                isActive ? 'text-white' : 'text-fog-500'
              }`}
            >
              <div className="relative">
                <Icon size={19} />
                {item.isLive && (
                  <span className="absolute -right-1 -top-1 h-2.5 w-2.5 rounded-full bg-crimson-500">
                    <span className="live-dot absolute inset-0 rounded-full bg-crimson-500" />
                  </span>
                )}
              </div>
              {/* One line: a taller bar would cover the music mini player above it. */}
              <span className="whitespace-nowrap">{t(item.labelKey)}</span>
            </Link>
          )
        })}
      </div>
    </nav>
  )
}
