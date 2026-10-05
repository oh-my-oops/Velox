import { useState, useEffect } from 'react'
import { LuX, LuDownload, LuCheck, LuLoaderCircle, LuSearch } from 'react-icons/lu'
import { useSubtitleSearch, useDownloadSubtitle } from '@/hooks/stores/useMedia'
import { Select } from '@/components/ui/Select'
import { useToast } from '@/components/Toast'
import { ApiError } from '@/lib/fetch'
import type { SubtitleSearchResult } from '@/types/api'

const LANGUAGES = [
  { code: 'en', name: 'English' },
  { code: 'vi', name: 'Vietnamese' },
  { code: 'fr', name: 'French' },
  { code: 'de', name: 'German' },
  { code: 'es', name: 'Spanish' },
  { code: 'pt', name: 'Portuguese' },
  { code: 'it', name: 'Italian' },
  { code: 'ja', name: 'Japanese' },
  { code: 'ko', name: 'Korean' },
  { code: 'zh', name: 'Chinese' },
  { code: 'nl', name: 'Dutch' },
  { code: 'pl', name: 'Polish' },
  { code: 'ru', name: 'Russian' },
  { code: 'ar', name: 'Arabic' },
  { code: 'tr', name: 'Turkish' },
  { code: 'sv', name: 'Swedish' },
  { code: 'th', name: 'Thai' },
  { code: 'id', name: 'Indonesian' },
]

// Map ISO 639-2 (3-letter) codes to ISO 639-1 (2-letter) for provider APIs
const ISO_639_2_TO_1: Record<string, string> = {
  eng: 'en',
  vie: 'vi',
  fra: 'fr',
  fre: 'fr',
  deu: 'de',
  ger: 'de',
  spa: 'es',
  por: 'pt',
  ita: 'it',
  jpn: 'ja',
  kor: 'ko',
  zho: 'zh',
  chi: 'zh',
  nld: 'nl',
  dut: 'nl',
  pol: 'pl',
  rus: 'ru',
  ara: 'ar',
  tur: 'tr',
  swe: 'sv',
  tha: 'th',
  ind: 'id',
}

function normalizeLangCode(code: string | null | undefined): string {
  if (!code) return 'en'
  const lower = code.toLowerCase()
  return ISO_639_2_TO_1[lower] ?? lower
}

// Spelled out in full because Tailwind only picks up class names it can find
// literally in the source — an interpolated `${position}` would not be emitted.
const OVERLAY_CLASSES = {
  absolute:
    'pointer-events-auto absolute inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm',
  fixed:
    'pointer-events-auto fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm',
} as const

interface SubtitleSearchModalProps {
  mediaId: number
  defaultLang?: string | null
  onClose: () => void
  onSubtitleDownloaded: () => void
  /**
   * 'absolute' fills the nearest positioned ancestor, which is what the player
   * overlay needs so the modal stays inside the fullscreened element.
   * 'fixed' covers the viewport, for use on a normal scrolling page.
   */
  position?: 'absolute' | 'fixed'
}

function subtitleFormatPriority(format: string): number {
  switch (format.trim().toLowerCase()) {
    case 'srt':
    case 'subrip':
    case 'vtt':
    case 'webvtt':
    case 'ass':
    case 'ssa':
      return 0
    case 'pgs':
    case 'sup':
      return 1
    default:
      return 2
  }
}

export function SubtitleSearchModal({
  mediaId,
  defaultLang,
  onClose,
  onSubtitleDownloaded,
  position = 'absolute',
}: SubtitleSearchModalProps) {
  const [lang, setLang] = useState(normalizeLangCode(defaultLang))
  const [downloaded, setDownloaded] = useState<Set<string>>(new Set())
  const [downloadError, setDownloadError] = useState<string | null>(null)
  const { error: showToastError } = useToast()

  // `queryInput` is what the user is typing; `query` is what was submitted and
  // feeds the request key, so results don't refetch on every keystroke.
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')

  const { data: results, isLoading, refetch } = useSubtitleSearch(mediaId, lang, query)
  const downloadMutation = useDownloadSubtitle(mediaId)

  // Re-search when language changes
  useEffect(() => {
    queueMicrotask(() => setDownloadError(null))
    refetch()
  }, [lang, refetch])

  function handleDownload(result: SubtitleSearchResult) {
    const key = `${result.provider}:${result.external_id}`
    setDownloadError(null)
    downloadMutation.mutate(
      {
        provider: result.provider,
        external_id: result.external_id,
        language: result.language || lang,
      },
      {
        onSuccess: () => {
          setDownloaded((prev) => new Set(prev).add(key))
          onSubtitleDownloaded()
        },
        onError: (error) => {
          const message = error instanceof ApiError ? error.message : 'Subtitle download failed'
          const fullMessage = `${providerLabel(result.provider)}: ${message}`
          setDownloadError(fullMessage)
          showToastError(fullMessage)
        },
      },
    )
  }

  const downloadingKey = downloadMutation.isPending
    ? `${downloadMutation.variables?.provider}:${downloadMutation.variables?.external_id}`
    : null
  const sortedResults = [...(results ?? [])].sort((a, b) => {
    const fmt = subtitleFormatPriority(a.format) - subtitleFormatPriority(b.format)
    if (fmt !== 0) return fmt
    return (b.downloads || 0) - (a.downloads || 0)
  })

  return (
    <div className={OVERLAY_CLASSES[position]}>
      <div className="w-[480px] max-h-[80vh] rounded-xl bg-[#1a1a1a] shadow-2xl ring-1 ring-white/10 overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-white/10 px-5 py-3.5">
          <div className="flex items-center gap-2.5">
            <LuSearch size={18} className="text-white/50" />
            <span className="text-sm font-semibold text-white">Search Subtitles</span>
          </div>
          <button
            onClick={onClose}
            className="rounded-lg p-1.5 text-white/40 transition-colors hover:bg-white/10 hover:text-white"
          >
            <LuX size={18} />
          </button>
        </div>

        {/* Language selector */}
        <div className="flex items-center gap-3 border-b border-white/10 px-5 py-3">
          <label className="text-xs font-medium text-white/50">Language</label>
          <Select
            value={lang}
            onChange={(e) => setLang(e.target.value)}
            className="bg-white/8 outline-none ring-1 ring-white/10 focus:ring-white/30"
          >
            {LANGUAGES.map((l) => (
              <option key={l.code} value={l.code} className="bg-[#1a1a1a] text-white">
                {l.name}
              </option>
            ))}
          </Select>
        </div>

        {/* Free-text query — empty means "match on the video's file name" */}
        <form
          className="flex items-center gap-2 border-b border-white/10 px-5 py-3"
          onSubmit={(e) => {
            e.preventDefault()
            setDownloadError(null)
            const next = queryInput.trim()
            // Re-submitting the same text leaves the request key untouched, so
            // nothing would refetch within staleTime — force it by hand.
            if (next === query) refetch()
            else setQuery(next)
          }}
        >
          <input
            type="text"
            value={queryInput}
            onChange={(e) => setQueryInput(e.target.value)}
            placeholder="Search by title — leave empty to match the file name"
            className="min-w-0 flex-1 rounded-lg bg-white/8 px-3 py-2 text-sm text-white outline-none ring-1 ring-white/10 placeholder:text-white/30 focus:ring-white/30"
          />
          <button
            type="submit"
            disabled={isLoading}
            className="shrink-0 rounded-lg bg-white/10 px-3 py-2 text-sm font-medium text-white transition-colors hover:bg-white/20 disabled:opacity-40"
          >
            <LuSearch size={16} />
          </button>
        </form>

        {downloadError && (
          <div className="border-b border-red-500/20 bg-red-500/10 px-5 py-3 text-sm text-red-300">
            {downloadError}
          </div>
        )}

        {/* Results */}
        <div className="flex-1 overflow-y-auto">
          {isLoading && (
            <div className="flex items-center justify-center py-12">
              <LuLoaderCircle size={24} className="animate-spin text-white/30" />
            </div>
          )}

          {!isLoading && results?.length === 0 && (
            <div className="py-12 text-center text-sm text-white/40">
              {query
                ? `No subtitles found for “${query}” in this language.`
                : 'No subtitles found for this language.'}
            </div>
          )}

          {!isLoading &&
            sortedResults.length > 0 &&
            sortedResults.map((result) => {
              const key = `${result.provider}:${result.external_id}`
              const isDownloaded = downloaded.has(key)
              const isDownloading = downloadingKey === key

              return (
                <ResultRow
                  key={key}
                  result={result}
                  isDownloaded={isDownloaded}
                  isDownloading={isDownloading}
                  onDownload={() => handleDownload(result)}
                />
              )
            })}
        </div>

        {/* Footer */}
        <div className="border-t border-white/10 px-5 py-2.5">
          <p className="text-[10px] text-white/30">
            {results?.length ?? 0} results from Subdl, Podnapisi & BSPlayer
          </p>
        </div>
      </div>
    </div>
  )
}

function providerLabel(provider: string): string {
  switch (provider) {
    case 'opensubtitles':
      return 'OpenSubtitles'
    case 'subdl':
      return 'Subdl'
    case 'podnapisi':
      return 'Podnapisi'
    case 'bsplayer':
      return 'BSPlayer'
    case 'subscene':
      return 'Subscene'
    default:
      return provider
  }
}

function ResultRow({
  result,
  isDownloaded,
  isDownloading,
  onDownload,
}: {
  result: SubtitleSearchResult
  isDownloaded: boolean
  isDownloading: boolean
  onDownload: () => void
}) {
  const providerStyles: Record<string, { color: string; label: string }> = {
    opensubtitles: { color: 'bg-green-500/15 text-green-400', label: 'OpenSub' },
    subdl: { color: 'bg-amber-500/15 text-amber-400', label: 'Subdl' },
    podnapisi: { color: 'bg-blue-500/15 text-blue-400', label: 'Podnapisi' },
    bsplayer: { color: 'bg-purple-500/15 text-purple-400', label: 'BSPlayer' },
    subscene: { color: 'bg-cyan-500/15 text-cyan-400', label: 'Subscene' },
  }
  const { color: providerColor, label: providerLabel } = providerStyles[result.provider] ?? {
    color: 'bg-white/10 text-white/60',
    label: result.provider,
  }

  return (
    <div className="flex items-start gap-3 border-b border-white/5 px-5 py-3 transition-colors hover:bg-white/5">
      <div className="flex-1 min-w-0">
        <p className="truncate text-sm text-white/80" title={result.title}>
          {result.title || 'Untitled'}
        </p>
        <div className="mt-1 flex flex-wrap items-center gap-2">
          <span className={`rounded px-1.5 py-0.5 text-[10px] font-medium ${providerColor}`}>
            {providerLabel}
          </span>
          {result.format && (
            <span className="text-[10px] uppercase text-white/30">{result.format}</span>
          )}
          {result.downloads > 0 && (
            <span className="text-[10px] text-white/30">
              {result.downloads > 1000
                ? `${(result.downloads / 1000).toFixed(0)}k`
                : result.downloads}{' '}
              DL
            </span>
          )}
          {result.hearing_impaired && (
            <span className="rounded bg-yellow-500/15 px-1.5 py-0.5 text-[10px] text-yellow-400">
              CC
            </span>
          )}
          {result.forced && (
            <span className="rounded bg-purple-500/15 px-1.5 py-0.5 text-[10px] text-purple-400">
              Forced
            </span>
          )}
          {result.ai_translated && (
            <span className="rounded bg-orange-500/15 px-1.5 py-0.5 text-[10px] text-orange-400">
              AI
            </span>
          )}
        </div>
      </div>

      <button
        onClick={onDownload}
        disabled={isDownloaded || isDownloading}
        className="shrink-0 rounded-lg p-2 text-white/40 transition-colors hover:bg-white/10 hover:text-white disabled:opacity-50 disabled:hover:bg-transparent"
      >
        {isDownloaded ? (
          <LuCheck size={16} className="text-green-400" />
        ) : isDownloading ? (
          <LuLoaderCircle size={16} className="animate-spin" />
        ) : (
          <LuDownload size={16} />
        )}
      </button>
    </div>
  )
}
