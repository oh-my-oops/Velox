import { useRef, useState } from 'react'
import { LuX, LuUpload, LuLoaderCircle, LuFileText } from 'react-icons/lu'
import { useUploadSubtitle } from '@/hooks/stores/useMedia'
import { Select } from '@/components/ui/Select'
import { useToast } from '@/components/Toast'
import { ApiError } from '@/lib/fetch'
import { LANG_NAMES, normalizeLanguageCode } from '@/lib/languages'

// Must match the backend whitelist in service.allowedSubtitleExtensions.
const ACCEPTED_EXTENSIONS = ['.srt', '.vtt']
const MAX_UPLOAD_BYTES = 2 * 1024 * 1024

// LANG_NAMES holds both 2- and 3-letter codes for the same language; the upload
// form sends the 2-letter form, so keep only those and sort for the dropdown.
// Spelled out in full because Tailwind only picks up class names it can find
// literally in the source — an interpolated `${position}` would not be emitted.
const OVERLAY_CLASSES = {
  absolute:
    'pointer-events-auto absolute inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm',
  fixed:
    'pointer-events-auto fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm',
} as const

const LANGUAGE_OPTIONS = Object.entries(LANG_NAMES)
  .filter(([code]) => code.length === 2)
  .map(([code, name]) => ({ code, name }))
  .sort((a, b) => a.name.localeCompare(b.name))

interface SubtitleUploadModalProps {
  mediaId: number
  defaultLang?: string | null
  onClose: () => void
  onSubtitleUploaded: () => void
  /**
   * 'absolute' fills the nearest positioned ancestor, which is what the player
   * overlay needs so the modal stays inside the fullscreened element.
   * 'fixed' covers the viewport, for use on a normal scrolling page.
   */
  position?: 'absolute' | 'fixed'
}

export function SubtitleUploadModal({
  mediaId,
  defaultLang,
  onClose,
  onSubtitleUploaded,
  position = 'absolute',
}: SubtitleUploadModalProps) {
  const [file, setFile] = useState<File | null>(null)
  const [lang, setLang] = useState(() => toTwoLetterCode(defaultLang))
  const [title, setTitle] = useState('')
  const [isShared, setIsShared] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [isDragging, setIsDragging] = useState(false)

  const inputRef = useRef<HTMLInputElement>(null)
  const uploadMutation = useUploadSubtitle(mediaId)
  const { error: showToastError, success: showToastSuccess } = useToast()

  function selectFile(candidate: File | undefined) {
    if (!candidate) return

    const validationError = validateFile(candidate)
    if (validationError) {
      setError(validationError)
      setFile(null)
      return
    }
    setError(null)
    setFile(candidate)
  }

  function handleSubmit() {
    if (!file) return

    uploadMutation.mutate(
      { file, language: lang, title: title.trim() || undefined, isShared },
      {
        onSuccess: () => {
          showToastSuccess('Subtitle uploaded')
          onSubtitleUploaded()
        },
        onError: (err) => {
          // The backend returns a specific, user-facing reason for every
          // validation failure, so surface it verbatim.
          const message = err instanceof ApiError ? err.message : 'Subtitle upload failed'
          setError(message)
          showToastError('Upload failed', message)
        },
      },
    )
  }

  return (
    <div className={OVERLAY_CLASSES[position]}>
      <div className="flex max-h-[80vh] w-[480px] flex-col overflow-hidden rounded-xl bg-[#1a1a1a] shadow-2xl ring-1 ring-white/10">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-white/10 px-5 py-3.5">
          <div className="flex items-center gap-2.5">
            <LuUpload size={18} className="text-white/50" />
            <span className="text-sm font-semibold text-white">Upload Subtitle</span>
          </div>
          <button
            onClick={onClose}
            className="rounded-lg p-1.5 text-white/40 transition-colors hover:bg-white/10 hover:text-white"
          >
            <LuX size={18} />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto px-5 py-4">
          {/* Drop zone */}
          <button
            type="button"
            onClick={() => inputRef.current?.click()}
            onDragOver={(e) => {
              e.preventDefault()
              setIsDragging(true)
            }}
            onDragLeave={() => setIsDragging(false)}
            onDrop={(e) => {
              e.preventDefault()
              setIsDragging(false)
              selectFile(e.dataTransfer.files[0])
            }}
            className={`flex w-full flex-col items-center gap-2 rounded-lg border-2 border-dashed px-4 py-8 transition-colors ${
              isDragging
                ? 'border-white/40 bg-white/8'
                : 'border-white/15 hover:border-white/25 hover:bg-white/5'
            }`}
          >
            {file ? (
              <>
                <LuFileText size={24} className="text-white/60" />
                <span className="text-sm font-medium text-white">{file.name}</span>
                <span className="text-xs text-white/40">{formatBytes(file.size)}</span>
              </>
            ) : (
              <>
                <LuUpload size={24} className="text-white/30" />
                <span className="text-sm text-white/60">
                  Drop a subtitle file or click to browse
                </span>
                <span className="text-xs text-white/40">.srt or .vtt, up to 2MB</span>
              </>
            )}
          </button>
          <input
            ref={inputRef}
            type="file"
            accept={ACCEPTED_EXTENSIONS.join(',')}
            className="hidden"
            onChange={(e) => selectFile(e.target.files?.[0])}
          />

          {/* Language */}
          <div className="flex items-center gap-3">
            <label className="w-20 shrink-0 text-xs font-medium text-white/50">Language</label>
            <Select
              value={lang}
              onChange={(e) => setLang(e.target.value)}
              className="flex-1 bg-white/8 outline-none ring-1 ring-white/10 focus:ring-white/30"
            >
              {LANGUAGE_OPTIONS.map((l) => (
                <option key={l.code} value={l.code} className="bg-[#1a1a1a] text-white">
                  {l.name}
                </option>
              ))}
            </Select>
          </div>

          {/* Optional label */}
          <div className="flex items-center gap-3">
            <label className="w-20 shrink-0 text-xs font-medium text-white/50">Label</label>
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Optional"
              className="flex-1 rounded-lg bg-white/8 px-3 py-2 text-sm text-white outline-none ring-1 ring-white/10 placeholder:text-white/30 focus:ring-white/30"
            />
          </div>

          {/* Sharing is opt-in on purpose: an upload nobody vetted should not
              reach other people unless its owner says so. */}
          <label className="flex cursor-pointer items-start gap-2.5">
            <input
              type="checkbox"
              checked={isShared}
              onChange={(e) => setIsShared(e.target.checked)}
              className="mt-0.5 size-4 shrink-0 accent-white"
            />
            <span className="text-xs text-white/60">
              Share with everyone
              <span className="mt-0.5 block text-white/40">
                {isShared
                  ? 'Every user on this server will see this subtitle.'
                  : 'Leave unticked and only you can see it.'}
              </span>
            </span>
          </label>

          {error && (
            <div className="rounded-lg border border-red-500/20 bg-red-500/10 px-3 py-2.5 text-sm text-red-300">
              {error}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="flex justify-end gap-2 border-t border-white/10 px-5 py-3">
          <button
            onClick={onClose}
            className="rounded-lg px-4 py-2 text-sm text-white/60 transition-colors hover:bg-white/8 hover:text-white"
          >
            Cancel
          </button>
          <button
            onClick={handleSubmit}
            disabled={!file || uploadMutation.isPending}
            className="flex items-center gap-2 rounded-lg bg-white px-4 py-2 text-sm font-medium text-black transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {uploadMutation.isPending && <LuLoaderCircle size={15} className="animate-spin" />}
            Upload
          </button>
        </div>
      </div>
    </div>
  )
}

// ── Private helpers ──────────────────────────────────────────────────────────

/**
 * Rejects obviously wrong files in the browser so the user gets an answer
 * without a round-trip. The backend repeats every one of these checks.
 */
function validateFile(file: File): string | null {
  const ext = file.name.slice(file.name.lastIndexOf('.')).toLowerCase()
  if (!ACCEPTED_EXTENSIONS.includes(ext)) {
    return 'Only .srt and .vtt files are supported'
  }
  if (file.size > MAX_UPLOAD_BYTES) {
    return 'File is too large (max 2MB)'
  }
  if (file.size === 0) {
    return 'File is empty'
  }
  return null
}

/** The upload form sends 2-letter codes; playback tracks may carry 3-letter ones. */
function toTwoLetterCode(language: string | null | undefined): string {
  if (!language) return 'en'
  const normalized = normalizeLanguageCode(language)
  const match = LANGUAGE_OPTIONS.find(({ code }) => normalizeLanguageCode(code) === normalized)
  return match?.code ?? 'en'
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
