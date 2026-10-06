import { Segmented } from '@/components/ui/Segmented'
import { Toggle } from '@/components/ui/Toggle'
import { useTranslation } from '@/hooks/useTranslation'
import { EQ_BANDS, MAX_BAND_DB } from '@/lib/music/eq'
import { formatDb } from '@/lib/music/format'
import { eqFilters, useAudioSettings, type EqMode } from '@/stores/audioSettings'
import { EqCurve } from './EqCurve'
import { HeadphonePicker } from './HeadphonePicker'
import { soundCard, soundHint, soundTitle } from './ui'

const bandLabel = (freq: number) => (freq >= 1000 ? `${freq / 1000}k` : String(freq))

// Equalizer is the EQ section of the sound panel: 10 bands set by hand, or
// the AutoEq profile of a headphone model.
export function Equalizer() {
  const { t } = useTranslation('music')
  const s = useAudioSettings()
  const eq = eqFilters(s)

  return (
    <section className={soundCard}>
      <div className="flex items-center justify-between gap-3">
        <h3 className={soundTitle}>{t('audio.eq.title')}</h3>
        <Toggle enabled={s.eq} onChange={s.setEq} />
      </div>
      <p className={soundHint}>{t('audio.eq.hint')}</p>
      <div className={`mt-3 space-y-3 ${s.eq ? '' : 'pointer-events-none opacity-40'}`}>
        <div className="flex items-center justify-between gap-3">
          <Segmented<EqMode>
            options={[
              { value: 'bands', label: t('audio.eq.bands') },
              { value: 'headphone', label: t('audio.eq.headphone') },
            ]}
            value={s.eqMode}
            onChange={s.setEqMode}
          />
          {eq.preamp < 0 && (
            <span className="text-xs tabular-nums text-fog-600">
              {t('audio.eq.preamp', { gain: formatDb(eq.preamp) })}
            </span>
          )}
        </div>
        <EqCurve filters={eq.filters} />
        {s.eqMode === 'bands' ? (
          <div className="space-y-2">
            <div className="flex justify-between gap-1">
              {EQ_BANDS.map((freq, i) => (
                <div key={freq} className="flex flex-1 flex-col items-center gap-1">
                  <span className="text-[10px] tabular-nums text-fog-700">
                    {s.eqBands[i] > 0 ? '+' : ''}
                    {s.eqBands[i]}
                  </span>
                  <div className="relative h-28 w-6">
                    <input
                      type="range"
                      min={-MAX_BAND_DB}
                      max={MAX_BAND_DB}
                      step={0.5}
                      value={s.eqBands[i]}
                      onChange={(e) => s.setEqBand(i, Number(e.target.value))}
                      aria-label={t('audio.eq.band', { freq: bandLabel(freq) })}
                      className="absolute left-1/2 top-1/2 h-1 w-28 -translate-x-1/2 -translate-y-1/2 -rotate-90 cursor-pointer accent-crimson-500"
                    />
                  </div>
                  <span className="text-[10px] text-fog-600">{bandLabel(freq)}</span>
                </div>
              ))}
            </div>
            <button
              onClick={s.resetEqBands}
              className="rounded-full bg-white/10 px-3 py-1 text-xs font-medium text-white hover:bg-white/20"
            >
              {t('audio.eq.reset')}
            </button>
          </div>
        ) : (
          <HeadphonePicker />
        )}
      </div>
    </section>
  )
}
