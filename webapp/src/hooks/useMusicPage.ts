import { createContext, use, useEffect, useState } from 'react'

// The music pages scroll inside the middle panel of the music workspace, and
// tint it with the colour of what they show.
interface MusicPage {
  scroller: HTMLElement | null
  setPageColor: (color: string | null) => void
}

export const MusicPageContext = createContext<MusicPage>({
  scroller: null,
  setPageColor: () => {},
})

// usePageColor tints the page; null keeps the colour of what is playing.
export function usePageColor(color: string | null) {
  const { setPageColor } = use(MusicPageContext)
  useEffect(() => {
    setPageColor(color)
    return () => setPageColor(null)
  }, [color, setPageColor])
}

// useScrolledPast tells whether the page has scrolled further than px.
export function useScrolledPast(px: number) {
  const { scroller } = use(MusicPageContext)
  const [past, setPast] = useState(false)
  useEffect(() => {
    if (!scroller) return
    const check = () => setPast(scroller.scrollTop > px)
    queueMicrotask(check)
    scroller.addEventListener('scroll', check, { passive: true })
    return () => scroller.removeEventListener('scroll', check)
  }, [scroller, px])
  return past
}
