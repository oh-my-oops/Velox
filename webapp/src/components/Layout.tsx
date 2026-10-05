import type { ReactNode } from 'react'
import { MobileTabBar } from './MobileTabBar'
import { Navbar } from './Navbar'
import { MusicPlayer } from './music/MusicPlayer'
import { useMusicStore } from '@/stores/music'

interface LayoutProps {
  children: ReactNode
  fullWidth?: boolean
}

export function Layout({ children, fullWidth = false }: LayoutProps) {
  // Room at the bottom for the music player bar.
  const hasPlayer = useMusicStore((s) => s.index >= 0)

  return (
    <div className="min-h-screen bg-ink-0">
      <Navbar />
      <MobileTabBar />
      <MusicPlayer />

      <main className={`min-h-screen ${fullWidth ? 'pt-0' : 'pt-[72px]'}`}>
        <div
          className={
            fullWidth
              ? ''
              : `mx-auto max-w-[1600px] px-4 sm:px-6 lg:px-10 ${hasPlayer ? 'pb-44 lg:pb-28' : 'pb-28 lg:pb-10'}`
          }
        >
          {children}
        </div>
      </main>
    </div>
  )
}
