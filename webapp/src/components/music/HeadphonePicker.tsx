import { useEffect, useState } from 'react'
import { LuSearch } from 'react-icons/lu'
import { useFetchHeadphoneProfile, useHeadphones } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'
import { useAudioSettings } from '@/stores/audioSettings'
import type { Headphone } from '@/types/music'

// HeadphonePicker finds a headphone model and loads its AutoEq profile.
export function HeadphonePicker() {
  const { t } = useTranslation('music')
  const headphone = useAudioSettings((s) => s.headphone)
  const setHeadphone = useAudioSettings((s) => s.setHeadphone)
  const fetchProfile = useFetchHeadphoneProfile()
  const [searching, setSearching] = useState(!headphone)
  const [query, setQuery] = useState('')
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState<string | null>(null) // path
  const [failed, setFailed] = useState<string | null>(null)
  const results = useHeadphones(search)

  // Searches once typing pauses.
  useEffect(() => {
    const timer = setTimeout(() => setSearch(query.trim()), 300)
    return () => clearTimeout(timer)
  }, [query])

  const choose = async (h: Headphone) => {
    setLoading(h.path)
    setFailed(null)
    try {
      const profile = await fetchProfile(h.path)
      setHeadphone({ ...profile, source: h.source, path: h.path })
      setSearching(false)
    } catch (err) {
      setFailed(errorText(err))
    } finally {
      setLoading(null)
    }
  }

  if (headphone && !searching) {
    return (
      <div className="flex items-center justify-between gap-3 rounded-lg bg-white/5 p-3">
        <div className="min-w-0">
          <p className="truncate font-medium text-white">{headphone.name}</p>
          <p className="truncate text-xs text-fog-600">
            {t('audio.eq.measuredBy', { source: headphone.source })}
          </p>
        </div>
        <button
          onClick={() => setSearching(true)}
          className="shrink-0 rounded-full bg-white/10 px-3 py-1 text-xs font-medium text-white hover:bg-white/20"
        >
          {t('audio.eq.change')}
        </button>
      </div>
    )
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2">
        <div className="relative flex-1">
          <LuSearch
            size={14}
            className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fog-500"
          />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('audio.eq.search')}
            autoFocus={!!headphone}
            className="w-full rounded-full bg-ink-200 py-1.5 pl-8 pr-3 text-sm text-white outline-none ring-1 ring-white/10 placeholder:text-fog-500 focus:ring-white/30"
          />
        </div>
        {headphone && (
          <button
            onClick={() => setSearching(false)}
            className="shrink-0 text-xs text-fog-600 hover:text-white"
          >
            {t('audio.eq.cancel')}
          </button>
        )}
      </div>
      {!search && <p className="text-fog-600">{t('audio.eq.choose')}</p>}
      {search && results.isFetching && <p className="text-fog-600">{t('audio.eq.searching')}</p>}
      {results.isError && <p className="text-crimson-500">{errorText(results.error)}</p>}
      {failed && <p className="text-crimson-500">{failed}</p>}
      {search && results.isSuccess && results.data.length === 0 && (
        <p className="text-fog-600">{t('audio.eq.noResults')}</p>
      )}
      {search && !!results.data?.length && (
        <ul className="max-h-60 overflow-y-auto rounded-lg bg-white/5 py-1">
          {results.data.map((h) => (
            <li key={h.path}>
              <button
                onClick={() => choose(h)}
                disabled={loading !== null}
                className={`flex w-full items-center justify-between gap-3 px-3 py-1.5 text-left hover:bg-white/10 disabled:cursor-wait ${
                  loading === h.path ? 'bg-white/10' : ''
                }`}
              >
                <span className="truncate text-fog-800">{h.name}</span>
                <span className="shrink-0 text-xs text-fog-600">
                  {h.rig ? `${h.source} · ${h.rig}` : h.source}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
