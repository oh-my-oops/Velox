import { create } from 'zustand'
import * as audio from '@/lib/music/audio'
import { useMusicStore } from '@/stores/music'

// A timed stop fades the music out over its last seconds.
const FADE_MS = 10_000
const FADE_STEP_MS = 200

interface SleepTimerState {
  endsAt: number | null // when the music pauses; null when no timed stop is set
  start: (minutes: number) => void
  cancel: () => void
}

let timer: ReturnType<typeof setTimeout> | undefined
let fading: ReturnType<typeof setInterval> | undefined

// useSleepTimer pauses the music after a number of minutes. Stopping at the
// end of the current track is the music store's stopAfterTrack.
export const useSleepTimer = create<SleepTimerState>()((set) => ({
  endsAt: null,
  start: (minutes) => {
    clear()
    useMusicStore.getState().setStopAfterTrack(false)
    const endsAt = Date.now() + minutes * 60_000
    set({ endsAt })
    timer = setTimeout(fadeOut, endsAt - FADE_MS - Date.now())
  },
  cancel: () => {
    clear()
    set({ endsAt: null })
  },
}))

function clear() {
  clearTimeout(timer)
  if (fading !== undefined) {
    clearInterval(fading)
    fading = undefined
    restoreVolume()
  }
}

function restoreVolume() {
  const { volume, muted } = useMusicStore.getState()
  audio.setVolume(volume, muted)
}

function fadeOut() {
  const start = Date.now()
  fading = setInterval(() => {
    const left = 1 - (Date.now() - start) / FADE_MS
    const { volume, muted } = useMusicStore.getState()
    if (left > 0) {
      audio.setVolume(volume * left, muted)
      return
    }
    clearInterval(fading)
    fading = undefined
    audio.pause()
    restoreVolume()
    useSleepTimer.setState({ endsAt: null })
  }, FADE_STEP_MS)
}

// A signed-out session (the music store's reset) leaves no timer behind.
useMusicStore.subscribe((state, prev) => {
  if (prev.index >= 0 && state.index < 0) useSleepTimer.getState().cancel()
})
