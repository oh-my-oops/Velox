import { Suspense, useEffect, useRef, useState } from 'react'
import { Outlet, useLocation } from 'react-router'
import { LibraryPanel } from './LibraryPanel'
import { SidePanel } from './SidePanel'
import { Spinner } from '@/pages/music/components/shared'
import { MusicPageContext } from '@/hooks/useMusicPage'
import { coverColor } from '@/lib/music/color'
import { useMusicStore } from '@/stores/music'

// MusicWorkspace lays out the music pages like a desktop music app: the
// library on the left, the page in the middle, what is playing on the right,
// above the player bar. Below 1024px only the page is left, between the
// navbar and the tab bar.
export function MusicWorkspace() {
  const location = useLocation()
  const cover = useMusicStore((s) => s.queue[s.index]?.track.cover)
  const hasTrack = useMusicStore((s) => s.index >= 0)
  const side = useMusicStore((s) => s.side)
  const [scroller, setScroller] = useState<HTMLElement | null>(null)
  // The page's own colour (an album's cover); else that of what is playing.
  const [pageColor, setPageColor] = useState<string | null>(null)
  const positions = useRef(new Map<string, number>())

  // The workspace fills the window: the document itself must not scroll.
  useEffect(() => {
    const root = document.documentElement
    const overflow = root.style.overflow
    root.style.overflow = 'hidden'
    return () => {
      root.style.overflow = overflow
    }
  }, [])

  // A page opens at the top; going back returns to where it was left.
  useEffect(() => {
    if (!scroller) return
    const key = location.key
    scroller.scrollTo({ top: positions.current.get(key) ?? 0 })
    const save = () => positions.current.set(key, scroller.scrollTop)
    scroller.addEventListener('scroll', save, { passive: true })
    return () => scroller.removeEventListener('scroll', save)
  }, [scroller, location.key])

  const showSide = side !== null && hasTrack
  const columns = showSide
    ? 'lg:grid-cols-[72px_minmax(0,1fr)_300px] xl:grid-cols-[300px_minmax(0,1fr)_320px]'
    : 'lg:grid-cols-[72px_minmax(0,1fr)] xl:grid-cols-[300px_minmax(0,1fr)]'

  return (
    <div
      className={`fixed inset-x-0 bottom-0 top-[72px] grid grid-cols-1 lg:gap-2 lg:px-2 lg:pb-2 ${columns} ${
        hasTrack ? 'lg:bottom-20' : ''
      }`}
    >
      <LibraryPanel />
      <MusicPageContext value={{ scroller, setPageColor }}>
        <div
          ref={setScroller}
          style={{ '--page-c': pageColor ?? coverColor(cover) } as React.CSSProperties}
          className="music-main @container/main relative isolate min-h-0 overflow-y-auto overscroll-contain bg-[#121212] [scrollbar-color:var(--color-ink-400)_transparent] [scrollbar-width:thin] lg:rounded-lg"
        >
          <div aria-hidden className="music-page-tint absolute inset-x-0 top-0 -z-10 h-[340px]" />
          {/* Room for the tab bar and the mini player floating over the page. */}
          <div
            className={`lg:pb-8 ${hasTrack ? 'pb-[calc(4.75rem+88px)]' : 'pb-[calc(4.75rem+32px)]'}`}
          >
            <Suspense fallback={<Spinner />}>
              <Outlet />
            </Suspense>
          </div>
        </div>
      </MusicPageContext>
      {showSide && <SidePanel />}
    </div>
  )
}
