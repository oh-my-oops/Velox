import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import type { AudioEffects, CrossfeedLevel } from '@/lib/music/effects'
import { bandFilters, EQ_BANDS, headroom } from '@/lib/music/eq'
import type { EqFilter, HeadphoneProfile } from '@/types/music'

export type ReplayGainMode = 'off' | 'track' | 'album' | 'auto'
export type EqMode = 'bands' | 'headphone'

// The AutoEq profile of the headphones in use.
export interface HeadphoneEq extends HeadphoneProfile {
  source: string
  path: string
}

// Sound settings of this device. They depend on the headphones or speakers
// it plays through, so they aren't synced through the server.
interface AudioSettings {
  replayGain: ReplayGainMode
  preamp: number // dB, added to ReplayGain
  preventClipping: boolean // never raise a track past its peak
  crossfade: number // seconds a track fades into the next; 0 = off
  eq: boolean
  eqMode: EqMode
  eqBands: number[] // dB, one per EQ_BANDS
  headphone: HeadphoneEq | null
  crossfeed: CrossfeedLevel
  balance: number // -1 (left only) to 1 (right only)
  mono: boolean
  setReplayGain: (mode: ReplayGainMode) => void
  setPreamp: (db: number) => void
  setPreventClipping: (on: boolean) => void
  setCrossfade: (seconds: number) => void
  setEq: (on: boolean) => void
  setEqMode: (mode: EqMode) => void
  setEqBand: (index: number, db: number) => void
  resetEqBands: () => void
  setHeadphone: (headphone: HeadphoneEq) => void
  setCrossfeed: (level: CrossfeedLevel) => void
  setBalance: (balance: number) => void
  setMono: (on: boolean) => void
}

const FLAT = EQ_BANDS.map(() => 0)

export const useAudioSettings = create<AudioSettings>()(
  persist(
    (set) => ({
      replayGain: 'off',
      preamp: 0,
      preventClipping: true,
      crossfade: 0,
      eq: false,
      eqMode: 'bands',
      eqBands: FLAT,
      headphone: null,
      crossfeed: 'off',
      balance: 0,
      mono: false,
      setReplayGain: (replayGain) => set({ replayGain }),
      setPreamp: (preamp) => set({ preamp }),
      setPreventClipping: (preventClipping) => set({ preventClipping }),
      setCrossfade: (crossfade) => set({ crossfade }),
      setEq: (eq) => set({ eq }),
      setEqMode: (eqMode) => set({ eqMode }),
      setEqBand: (index, db) =>
        set((s) => ({ eqBands: s.eqBands.map((g, i) => (i === index ? db : g)) })),
      resetEqBands: () => set({ eqBands: FLAT }),
      setHeadphone: (headphone) => set({ headphone }),
      setCrossfeed: (crossfeed) => set({ crossfeed }),
      setBalance: (balance) => set({ balance }),
      setMono: (mono) => set({ mono }),
    }),
    { name: 'velox-audio', storage: createJSONStorage(() => localStorage) },
  ),
)

// eqFilters is what the equalizer plays, with the preamp (dB) that keeps its
// boosts from clipping: the bands, or the headphone profile.
export function eqFilters(s: AudioSettings): { preamp: number; filters: EqFilter[] } {
  if (s.eqMode === 'headphone') {
    return s.headphone ?? { preamp: 0, filters: [] }
  }
  if (s.eqBands.every((g) => g === 0)) return { preamp: 0, filters: [] }
  const filters = bandFilters(s.eqBands)
  return { preamp: headroom(filters), filters }
}

// audioEffects is the sound processing the settings ask for.
export function audioEffects(s: AudioSettings): AudioEffects {
  const eq = s.eq ? eqFilters(s) : { preamp: 0, filters: [] }
  return {
    preamp: eq.preamp,
    filters: eq.filters,
    crossfeed: s.crossfeed,
    mono: s.mono,
    balance: s.balance,
  }
}
