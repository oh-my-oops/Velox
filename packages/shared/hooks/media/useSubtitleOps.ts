/**
 * Subtitle search & download hooks
 */

import { useQuery, useMutation } from '@tanstack/react-query'
import { api } from '../../api'
import type { SubtitleSearchResult, SubtitleDownloadRequest } from '../../types'

// Subtitle Search API Functions (external providers)
const subtitleSearchApi = {
  search: (mediaId: number, lang: string, query: string) => {
    const params = new URLSearchParams({ lang })
    if (query) params.set('q', query)
    return api.get<SubtitleSearchResult[]>(`/media/${mediaId}/subtitles/search?${params}`)
  },
  download: (mediaId: number, body: SubtitleDownloadRequest) =>
    api.post<unknown>(`/media/${mediaId}/subtitles/download`, body),
}

export const subtitleSearchKeys = {
  all: ['subtitleSearch'] as const,
  search: (mediaId: number, lang: string, query: string) =>
    [...subtitleSearchKeys.all, mediaId, lang, query] as const,
}

/**
 * An empty `query` asks the backend to derive one from the media's metadata;
 * a non-empty one overrides it along with the imdb/tmdb/season filters.
 */
export function useSubtitleSearch(mediaId: number, lang: string, query = '', enabled = true) {
  return useQuery({
    queryKey: subtitleSearchKeys.search(mediaId, lang, query),
    queryFn: () => subtitleSearchApi.search(mediaId, lang, query),
    staleTime: 2 * 60 * 1000,
    enabled: enabled && mediaId > 0 && lang !== '',
  })
}

export function useDownloadSubtitle(mediaId: number) {
  return useMutation({
    mutationFn: (body: SubtitleDownloadRequest) => subtitleSearchApi.download(mediaId, body),
    // NOTE: Do NOT invalidate streamingKeys here — it causes the video to reload.
    // The caller handles refresh.
  })
}

export function useAutoDownloadSubtitle(mediaId: number) {
  return useMutation({
    mutationFn: () => api.post<unknown>(`/media/${mediaId}/subtitles/auto-download`),
  })
}

export interface SubtitleUploadInput {
  file: File
  language: string
  title?: string
  /** Publishes the upload to every user. Omitted means private to the uploader. */
  isShared?: boolean
}

/**
 * Uploads a user-supplied .srt/.vtt file. The result is private to the uploading
 * user unless `isShared` is set, in which case everyone sees it.
 */
export function useUploadSubtitle(mediaId: number) {
  return useMutation({
    mutationFn: ({ file, language, title, isShared }: SubtitleUploadInput) => {
      const form = new FormData()
      form.append('file', file)
      form.append('language', language)
      if (title) form.append('title', title)
      if (isShared) form.append('is_shared', 'true')
      return api.uploadFormData<unknown>(`/media/${mediaId}/subtitles/upload`, form)
    },
    // NOTE: Do NOT invalidate streamingKeys here — it causes the video to reload.
    // The caller refreshes the track list itself, matching useDownloadSubtitle.
  })
}

export function useDeleteSubtitle() {
  return useMutation({
    mutationFn: (subtitleId: number) => api.delete(`/subtitles/${subtitleId}`),
  })
}

export function useTranslateSubtitle() {
  return useMutation({
    mutationFn: ({ subtitleId, targetLanguage }: { subtitleId: number; targetLanguage: string }) =>
      api.post<unknown>(`/subtitles/${subtitleId}/translate`, { target_language: targetLanguage }),
    // NOTE: Do NOT invalidate streamingKeys here — it causes the video to reload.
  })
}
