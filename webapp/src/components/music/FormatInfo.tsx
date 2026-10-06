import { LuChevronDown } from 'react-icons/lu'
import { QualityBadge } from './ui'
import { useTranslation } from '@/hooks/useTranslation'
import { useAudioOutput } from '@/lib/desktop/audioOutput'
import { audioFormat, codecName, formatDb, isHiRes, isLossless, kHz } from '@/lib/music/format'
import { isTauri } from '@/platform'
import { eqFilters, useAudioSettings } from '@/stores/audioSettings'
import { useMusicStore } from '@/stores/music'
import type { MusicTrack } from '@/types/music'

// FormatButton shows what is playing ("FLAC · 24-bit / 96 kHz", with a
// Hi-Res or Lossless badge); it opens the sound settings.
export function FormatButton({
  track,
  onClick,
  chevron = false,
  className = '',
}: {
  track: MusicTrack
  onClick: () => void
  chevron?: boolean
  className?: string
}) {
  const { t } = useTranslation('music')
  const quality = isHiRes(track) ? 'hires' : isLossless(track) ? 'lossless' : ''
  return (
    <button
      onClick={onClick}
      title={t('player.audio')}
      className={`inline-flex h-[30px] max-w-full items-center gap-2 whitespace-nowrap rounded-full px-2.5 text-[13px] transition-colors hover:bg-white/7 hover:text-white ${className}`}
    >
      <QualityBadge quality={quality} />
      <span className="truncate">{audioFormat(track)}</span>
      {chevron && <LuChevronDown size={16} className="shrink-0" />}
    </button>
  )
}

// SignalPath tells how the current track reaches the ears: the file, how it
// is streamed, what changes the sound, and where it comes out.
export function SignalPath({ track }: { track: MusicTrack }) {
  const { t } = useTranslation('music')
  const converted = useMusicStore((s) => s.converted)
  const downloaded = useMusicStore((s) => s.downloaded)
  const output = useAudioOutput((s) => s.name)
  const gain = useMusicStore((s) => s.gain)
  const settings = useAudioSettings()

  const channels =
    track.channels === 1
      ? t('signal.mono')
      : track.channels === 2
        ? t('signal.stereo')
        : track.channels > 2
          ? t('signal.channels', { count: track.channels })
          : ''
  const source = [
    codecName(track),
    track.bit_depth > 0 && !track.codec.startsWith('dsd_') ? `${track.bit_depth}-bit` : '',
    track.sample_rate > 0 ? kHz(track.sample_rate) : '',
    channels,
    track.bitrate > 0 ? `${Math.round(track.bitrate / 1000)} kbps` : '',
  ]
    .filter(Boolean)
    .join(' · ')
  const pct = Math.round(Math.abs(settings.balance) * 100)
  const processing = [
    gain &&
      t('signal.replayGain', {
        gain: formatDb(gain.db),
        source: t(`audio.replayGain.${gain.source}`),
      }),
    settings.eq &&
      eqFilters(settings).filters.length > 0 &&
      t('signal.eq', {
        name: settings.eqMode === 'headphone' ? settings.headphone?.name : t('audio.eq.bands'),
      }),
    settings.crossfeed !== 'off' &&
      t('signal.crossfeed', { level: t(`audio.crossfeed.${settings.crossfeed}`) }),
    settings.mono && t('audio.channels.mono'),
    pct > 0 &&
      t('signal.balance', {
        value: t(settings.balance < 0 ? 'audio.channels.left' : 'audio.channels.right', { pct }),
      }),
  ].filter(Boolean)
  const rows = [
    [t('signal.source'), source],
    [
      t('signal.stream'),
      downloaded
        ? t('signal.downloaded')
        : converted
          ? t('signal.converted')
          : t('signal.original'),
    ],
    [t('signal.processing'), processing.join(', ') || t('signal.none')],
    [t('signal.output'), isTauri() ? (output ?? t('signal.system')) : t('signal.browser')],
  ]

  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-3.5 gap-y-1.5 text-[13px]">
      {rows.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-fog-600">{label}</dt>
          <dd className="text-white">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
