import { useTranslation } from '@/hooks/useTranslation'
import { CURVE_FREQS, response } from '@/lib/music/eq'
import type { EqFilter } from '@/types/music'

const WIDTH = 300
const HEIGHT = 100
const RANGE_DB = 15 // the curve shows ±15 dB
const GRID_DB = [-12, -6, 0, 6, 12]
const GRID_FREQS: [number, string][] = [
  [100, '100'],
  [1000, '1k'],
  [10000, '10k'],
]

// 20 Hz–20 kHz is three decades.
const x = (freq: number) => (Math.log10(freq / 20) / 3) * WIDTH
const y = (db: number) =>
  HEIGHT / 2 - (Math.max(-RANGE_DB, Math.min(RANGE_DB, db)) / RANGE_DB) * (HEIGHT / 2)

// EqCurve draws how the equalizer changes the sound across frequencies.
export function EqCurve({ filters }: { filters: EqFilter[] }) {
  const { t } = useTranslation('music')
  const gains = response(filters, CURVE_FREQS)
  const path = CURVE_FREQS.map(
    (f, i) => `${i ? 'L' : 'M'}${x(f).toFixed(1)},${y(gains[i]).toFixed(1)}`,
  ).join('')

  return (
    <div>
      <svg
        viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={t('audio.eq.curve')}
        className="h-24 w-full rounded-lg bg-white/5"
      >
        {GRID_DB.map((db) => (
          <line
            key={db}
            x1={0}
            x2={WIDTH}
            y1={y(db)}
            y2={y(db)}
            vectorEffect="non-scaling-stroke"
            className={db === 0 ? 'stroke-white/25' : 'stroke-white/10'}
          />
        ))}
        {GRID_FREQS.map(([f]) => (
          <line
            key={f}
            x1={x(f)}
            x2={x(f)}
            y1={0}
            y2={HEIGHT}
            vectorEffect="non-scaling-stroke"
            className="stroke-white/10"
          />
        ))}
        <path
          d={path}
          fill="none"
          strokeWidth={2}
          vectorEffect="non-scaling-stroke"
          className="stroke-crimson-500"
        />
      </svg>
      <div className="relative h-4 text-[10px] text-fog-600">
        {GRID_FREQS.map(([f, label]) => (
          <span
            key={f}
            className="absolute top-0.5 -translate-x-1/2"
            style={{ left: `${(x(f) / WIDTH) * 100}%` }}
          >
            {label}
          </span>
        ))}
      </div>
    </div>
  )
}
