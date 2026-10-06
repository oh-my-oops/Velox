import type { EqFilter } from '@/types/music'

// The bands of the graphic equalizer (Hz), an octave apart.
export const EQ_BANDS = [31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000]
export const MAX_BAND_DB = 12
// About an octave wide, so neighbouring bands blend into a smooth curve.
const BAND_Q = 1.41

// Where the response curve is drawn and its peak looked for: 20 Hz–20 kHz,
// evenly on a log scale.
export const CURVE_FREQS = Array.from({ length: 121 }, (_, i) => 20 * 1000 ** (i / 120))

export function bandFilters(gains: number[]): EqFilter[] {
  return EQ_BANDS.map((freq, i) => ({ type: 'peaking', freq, gain: gains[i] ?? 0, q: BAND_Q }))
}

interface Biquad {
  b0: number
  b1: number
  b2: number
  a0: number
  a1: number
  a2: number
}

// biquad is a filter's coefficients by Robert Bristow-Johnson's Audio EQ
// Cookbook, which Web Audio's BiquadFilterNode and the Android app follow.
function biquad({ type, freq, gain, q }: EqFilter, sampleRate: number): Biquad {
  const a = 10 ** (gain / 40)
  const w0 = (2 * Math.PI * freq) / sampleRate
  const cos = Math.cos(w0)
  const alpha = Math.sin(w0) / (2 * q)
  if (type === 'peaking') {
    return {
      b0: 1 + alpha * a,
      b1: -2 * cos,
      b2: 1 - alpha * a,
      a0: 1 + alpha / a,
      a1: -2 * cos,
      a2: 1 - alpha / a,
    }
  }
  const s = 2 * Math.sqrt(a) * alpha
  if (type === 'lowshelf') {
    return {
      b0: a * (a + 1 - (a - 1) * cos + s),
      b1: 2 * a * (a - 1 - (a + 1) * cos),
      b2: a * (a + 1 - (a - 1) * cos - s),
      a0: a + 1 + (a - 1) * cos + s,
      a1: -2 * (a - 1 + (a + 1) * cos),
      a2: a + 1 + (a - 1) * cos - s,
    }
  }
  return {
    b0: a * (a + 1 + (a - 1) * cos + s),
    b1: -2 * a * (a - 1 + (a + 1) * cos),
    b2: a * (a + 1 + (a - 1) * cos - s),
    a0: a + 1 - (a - 1) * cos + s,
    a1: 2 * (a - 1 - (a + 1) * cos),
    a2: a + 1 - (a - 1) * cos - s,
  }
}

// response is the gain (dB) of the filters together at each of freqs.
export function response(filters: EqFilter[], freqs: number[], sampleRate = 48000): number[] {
  const coefficients = filters.map((f) => biquad(f, sampleRate))
  return freqs.map((freq) => {
    const w = (2 * Math.PI * freq) / sampleRate
    const [c1, s1, c2, s2] = [Math.cos(w), Math.sin(w), Math.cos(2 * w), Math.sin(2 * w)]
    let db = 0
    for (const c of coefficients) {
      const nr = c.b0 + c.b1 * c1 + c.b2 * c2
      const ni = c.b1 * s1 + c.b2 * s2
      const dr = c.a0 + c.a1 * c1 + c.a2 * c2
      const di = c.a1 * s1 + c.a2 * s2
      db += 10 * Math.log10((nr * nr + ni * ni) / (dr * dr + di * di))
    }
    return db
  })
}

// headroom is the preamp (dB) that keeps the biggest boost of the filters
// from clipping.
export function headroom(filters: EqFilter[]): number {
  const peak = Math.max(...response(filters, CURVE_FREQS))
  return peak > 0 ? -peak : 0
}
