/* eslint-disable react-refresh/only-export-components */
import { useState, useEffect, useCallback } from 'react'

interface AlphaIndexProps {
  activeLetters: Set<string>
  onSelect: (letter: string) => void
  currentLetter: string
}

const ALPHABET = '#ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')

export function AlphaIndex({ activeLetters, onSelect, currentLetter }: AlphaIndexProps) {
  return (
    // Sits between the header and the bottom bars (tab bar + music mini player on
    // phones, the music bar on desktop); letters shrink to fit short screens.
    <nav className="fixed right-2 top-16 bottom-[calc(max(env(safe-area-inset-bottom),0.75rem)+8rem)] z-30 flex flex-col items-center justify-center gap-px lg:top-20 lg:bottom-24">
      {ALPHABET.map((letter) => {
        const isActive = activeLetters.has(letter)
        return (
          <button
            key={letter}
            onClick={() => isActive && onSelect(letter)}
            className={`flex max-h-4 min-h-0 w-5 flex-1 items-center justify-center text-[11px] leading-none transition-all rounded-sm ${
              currentLetter === letter
                ? 'bg-[#e50914] text-white font-bold scale-125'
                : isActive
                  ? 'text-white hover:text-[#e50914] cursor-pointer'
                  : 'text-gray-600/50 cursor-default'
            }`}
          >
            {letter}
          </button>
        )
      })}
    </nav>
  )
}

function getLetterForTitle(title: string): string {
  const first = title.charAt(0).toUpperCase()
  return /[A-Z]/.test(first) ? first : '#'
}

/**
 * Hook for alpha index scroll tracking.
 * Each card wrapper should have data-alpha-letter on the FIRST item of each letter group.
 */
export function useAlphaScroll(items: { sort_title?: string; title: string }[] | undefined) {
  const [currentLetter, setCurrentLetter] = useState('')

  const handleScroll = useCallback(() => {
    const markers = document.querySelectorAll<HTMLElement>('[data-alpha-letter]')
    let current = ''
    for (const el of markers) {
      if (el.getBoundingClientRect().top <= 200) {
        current = el.dataset.alphaLetter || ''
      } else {
        break
      }
    }
    if (current) setCurrentLetter(current)
  }, [])

  // itemCount is the dependency that matters: the markers this hook reads live
  // in the rendered list, which arrives asynchronously and grows as more pages
  // load. Without it the scan runs once against an empty DOM and the highlighted
  // letter stays blank until the user scrolls.
  const itemCount = items?.length ?? 0

  useEffect(() => {
    window.addEventListener('scroll', handleScroll, { passive: true })
    requestAnimationFrame(handleScroll)
    return () => window.removeEventListener('scroll', handleScroll)
  }, [handleScroll, itemCount])

  return { currentLetter, getLetterForTitle }
}
