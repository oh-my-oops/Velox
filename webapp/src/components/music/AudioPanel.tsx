import { Segmented } from '@/components/ui/Segmented'
import { Toggle } from '@/components/ui/Toggle'
import { useTranslation } from '@/hooks/useTranslation'
import type { CrossfeedLevel } from '@/lib/music/effects'
import { useAudioOutput } from '@/lib/desktop/audioOutput'
import { formatDb } from '@/lib/music/format'
import { useAudioSettings, type ReplayGainMode } from '@/stores/audioSettings'
import { useMusicStore } from '@/stores/music'
import type { MusicTrack } from '@/types/music'
import { Equalizer } from './Equalizer'
import { SignalPath } from './FormatInfo'
import { soundCard, soundHint, soundTitle } from './ui'

const MODES: ReplayGainMode[] = ['off', 'track', 'album', 'auto']
const CROSSFEED: CrossfeedLevel[] = ['off', 'light', 'medium', 'strong']
const line = 'mt-3 flex items-center justify-between gap-3'

function Slider({
  value,
  min,
  max,
  step,
  onChange,
  disabled,
  onDoubleClick,
}: {
  value: number
  min: number
  max: number
  step: number
  onChange: (value: number) => void
  disabled?: boolean
  onDoubleClick?: () => void
}) {
  return (
    <input
      type="range"
      min={min}
      max={max}
      step={step}
      value={value}
      disabled={disabled}
      onChange={(e) => onChange(Number(e.target.value))}
      onDoubleClick={onDoubleClick}
      style={{ '--fill': `${((value - min) / (max - min)) * 100}%` } as React.CSSProperties}
      className="music-range thumb w-0 flex-1"
    />
  )
}

// AudioPanel holds the sound settings of this device, and the signal path of
// the track playing.
export function AudioPanel({ track }: { track: MusicTrack }) {
  const { t } = useTranslation('music')
  const s = useAudioSettings()
  const gain = useMusicStore((st) => st.gain)
  const output = useAudioOutput((st) => st.name)
  const on = s.replayGain !== 'off'
  const pct = Math.round(Math.abs(s.balance) * 100)
  const balance =
    pct === 0
      ? t('audio.channels.center')
      : t(s.balance < 0 ? 'audio.channels.left' : 'audio.channels.right', { pct })

  return (
    <div className="h-full space-y-3.5 overflow-y-auto p-5 text-[13px] text-white [scrollbar-width:none]">
      <section className={soundCard}>
        <h3 className={soundTitle}>{t('audio.replayGain.title')}</h3>
        <p className={soundHint}>{t('audio.replayGain.hint')}</p>
        <div className="mt-3">
          <Segmented<ReplayGainMode>
            options={MODES.map((m) => ({ value: m, label: t(`audio.replayGain.${m}`) }))}
            value={s.replayGain}
            onChange={s.setReplayGain}
          />
        </div>
        {s.replayGain === 'auto' && (
          <p className={`${soundHint} mt-2`}>{t('audio.replayGain.autoHint')}</p>
        )}
        {on && (
          <p className={`${line} text-fog-600`}>
            {gain
              ? t('audio.replayGain.current', {
                  gain: formatDb(gain.db),
                  source: t(`audio.replayGain.${gain.source}`),
                })
              : t('audio.replayGain.noData')}
          </p>
        )}
        <label className={`${line} ${on ? '' : 'opacity-40'}`}>
          <span className="shrink-0">{t('audio.replayGain.preamp')}</span>
          <Slider
            value={s.preamp}
            min={-15}
            max={15}
            step={0.5}
            disabled={!on}
            onChange={s.setPreamp}
          />
          <span className="w-16 text-right tabular-nums">{formatDb(s.preamp)}</span>
        </label>
        <div className={`${line} ${on ? '' : 'opacity-40'}`}>
          <span>{t('audio.replayGain.preventClipping')}</span>
          <Toggle enabled={s.preventClipping} onChange={s.setPreventClipping} disabled={!on} />
        </div>
      </section>

      <section className={soundCard}>
        <h3 className={soundTitle}>{t('audio.crossfade.title')}</h3>
        <p className={soundHint}>{t('audio.crossfade.hint')}</p>
        <label className={line}>
          <span className="shrink-0">{t('audio.crossfade.length')}</span>
          <Slider value={s.crossfade} min={0} max={12} step={1} onChange={s.setCrossfade} />
          <span className="w-16 text-right tabular-nums">
            {s.crossfade
              ? t('audio.crossfade.seconds', { count: s.crossfade })
              : t('audio.crossfade.off')}
          </span>
        </label>
      </section>

      {/* The desktop app keeps the sections below for each output. */}
      {output && <p className={`${soundHint} px-1`}>{t('audio.labFor', { name: output })}</p>}
      <Equalizer />

      <section className={soundCard}>
        <h3 className={soundTitle}>{t('audio.crossfeed.title')}</h3>
        <p className={soundHint}>{t('audio.crossfeed.hint')}</p>
        <div className="mt-3">
          <Segmented<CrossfeedLevel>
            options={CROSSFEED.map((l) => ({ value: l, label: t(`audio.crossfeed.${l}`) }))}
            value={s.crossfeed}
            onChange={s.setCrossfeed}
          />
        </div>
      </section>

      <section className={soundCard}>
        <h3 className={soundTitle}>{t('audio.channels.title')}</h3>
        <label className="block">
          <span className={line}>
            <span>{t('audio.channels.balance')}</span>
            <span className="tabular-nums">{balance}</span>
          </span>
          <span className="mt-2 flex items-center gap-3">
            <span className="text-xs text-fog-600">L</span>
            <Slider
              value={s.balance}
              min={-1}
              max={1}
              step={0.05}
              onChange={s.setBalance}
              onDoubleClick={() => s.setBalance(0)}
            />
            <span className="text-xs text-fog-600">R</span>
          </span>
        </label>
        <div className={line}>
          <span>{t('audio.channels.mono')}</span>
          <Toggle enabled={s.mono} onChange={s.setMono} />
        </div>
        <p className={`${soundHint} mt-2`}>{t('audio.channels.monoHint')}</p>
      </section>

      <section className={soundCard}>
        <h3 className={`${soundTitle} mb-3`}>{t('signal.title')}</h3>
        <SignalPath track={track} />
      </section>
    </div>
  )
}
