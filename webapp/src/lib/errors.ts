import i18next from 'i18next'
import { ApiError } from '@/lib/fetch'

/**
 * The text to show for a failed request, in the app's language: the
 * translation of the server's error code (locales/<lang>/errors.json, keyed
 * MODULE.NNNNN), else the server's own message, else fallback.
 */
export function errorText(err: unknown, fallback = i18next.t('errors:generic')): string {
  if (err instanceof ApiError) {
    if (err.code) {
      const key = `errors:${err.code.replace(':', '.')}`
      if (i18next.exists(key)) return i18next.t(key)
    }
    if (err.message) return err.message
  }
  return fallback
}
