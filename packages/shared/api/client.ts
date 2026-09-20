/**
 * Platform-agnostic API client
 *
 * Uses getPlatform() to get API base URL and device name.
 * Token callbacks are injected by the auth store.
 */

import type { ApiErrorResponse, ApiResponse } from '../types/index'
import { getPlatform } from '../platform'

// Token refresh state — module-level singleton
let isRefreshing = false
let refreshSubscribers: Array<{
  resolve: (token: string) => void
  reject: (error: Error) => void
}> = []

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

// Token callbacks — injected by auth store
let getAccessToken: () => string | null = () => null
let getRefreshToken: () => string | null = () => null
let setTokensCallback: (
  accessToken: string,
  refreshToken: string,
  expiresIn: number,
) => void = () => {}
let onSessionExpiredCallback: () => void = () => {}

export function setTokenCallbacks(
  getAccess: () => string | null,
  getRefresh: () => string | null,
  setTokens: (accessToken: string, refreshToken: string, expiresIn: number) => void,
) {
  getAccessToken = getAccess
  getRefreshToken = getRefresh
  setTokensCallback = setTokens
}

export function setSessionExpiredCallback(callback: () => void) {
  onSessionExpiredCallback = callback
}

function onTokenRefreshed(newToken: string) {
  refreshSubscribers.forEach(({ resolve }) => resolve(newToken))
  refreshSubscribers = []
}

function onTokenRefreshFailed(error: Error) {
  refreshSubscribers.forEach(({ reject }) => reject(error))
  refreshSubscribers = []
}

export async function refreshAccessToken(): Promise<string | null> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) return null

  try {
    const platform = getPlatform()
    const response = await fetch(`${platform.getApiBaseUrl()}/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })

    if (!response.ok) return null

    const body = await response.json()
    const data = body.data // unwrap {"data": ...} envelope
    setTokensCallback(data.access_token, data.refresh_token, data.expires_in)
    return data.access_token
  } catch {
    return null
  }
}

async function fetchWithAuth<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const platform = getPlatform()
  const url = `${platform.getApiBaseUrl()}${endpoint}`
  const token = getAccessToken()

  const headers: Record<string, string> = {
    ...((options.headers as Record<string, string>) || {}),
  }

  // Only set Content-Type for non-FormData bodies
  if (!(options.body instanceof FormData)) {
    headers['Content-Type'] = headers['Content-Type'] || 'application/json'
  }

  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  // Add device name header if available
  const deviceName = platform.getDeviceName()
  if (deviceName) {
    headers['X-Device-Name'] = deviceName
  }

  const response = await fetch(url, {
    ...options,
    headers,
  })

  // Handle 401 Unauthorized - try to refresh token
  // Skip auto-refresh for auth endpoints that return 401 for business logic
  const isAuthEndpoint = endpoint.startsWith('/auth/change-password')
  if (response.status === 401 && token && !isAuthEndpoint) {
    if (!isRefreshing) {
      isRefreshing = true
      const newToken = await refreshAccessToken()
      isRefreshing = false

      if (newToken) {
        onTokenRefreshed(newToken)
        // Retry the original request with new token
        return fetchWithAuth(endpoint, options)
      }

      // Refresh failed - notify all queued requests and clear auth
      const sessionError = new ApiError('Session expired', 401)
      onTokenRefreshFailed(sessionError)
      onSessionExpiredCallback()
      throw sessionError
    }

    // Another request is already refreshing — queue this one
    return new Promise((resolve, reject) => {
      refreshSubscribers.push({
        resolve: (newToken) => {
          const retryHeaders: Record<string, string> = {
            ...((options.headers as Record<string, string>) || {}),
            Authorization: `Bearer ${newToken}`,
          }
          if (!(options.body instanceof FormData)) {
            retryHeaders['Content-Type'] = retryHeaders['Content-Type'] || 'application/json'
          }
          fetch(url, { ...options, headers: retryHeaders })
            .then(async (res) => {
              if (res.status === 204) {
                resolve(undefined as T)
                return
              }
              const data = await res.json().catch(() => ({}))
              if (!res.ok) {
                reject(
                  new ApiError(
                    (data as ApiErrorResponse).error || `HTTP ${res.status}`,
                    res.status,
                  ),
                )
              } else {
                resolve((data as ApiResponse<T>).data)
              }
            })
            .catch(reject)
        },
        reject,
      })
    })
  }

  // Handle 204 No Content
  if (response.status === 204) {
    return undefined as T
  }

  const data = await response.json().catch(() => ({}))

  if (!response.ok) {
    const errorMessage = (data as ApiErrorResponse).error || `HTTP ${response.status}`
    throw new ApiError(errorMessage, response.status)
  }

  return (data as ApiResponse<T>).data
}

// HTTP Methods
export const api = {
  get: <T>(endpoint: string) => fetchWithAuth<T>(endpoint, { method: 'GET' }),

  // body is optional: several endpoints are pure triggers (auto-download,
  // refresh, probe) that take no payload.
  post: <T>(endpoint: string, body?: unknown) =>
    fetchWithAuth<T>(endpoint, {
      method: 'POST',
      body: body === undefined ? undefined : JSON.stringify(body),
    }),

  patch: <T>(endpoint: string, body: unknown) =>
    fetchWithAuth<T>(endpoint, {
      method: 'PATCH',
      body: JSON.stringify(body),
    }),

  put: <T>(endpoint: string, body: unknown) =>
    fetchWithAuth<T>(endpoint, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),

  // Defaults to void, but some delete endpoints return a summary payload
  // (how many items were removed, for instance).
  delete: <T = void>(endpoint: string) => fetchWithAuth<T>(endpoint, { method: 'DELETE' }),

  uploadFormData: <T>(endpoint: string, formData: FormData): Promise<T> =>
    fetchWithAuth<T>(endpoint, { method: 'POST', body: formData }),
}

// Stream URL helpers (for video streaming)
export function getDirectStreamUrl(mediaId: number, token?: string): string {
  const base = `${getPlatform().getApiBaseUrl()}/stream/${mediaId}`
  if (token) {
    return `${base}?token=${encodeURIComponent(token)}`
  }
  return base
}

export function getHlsMasterUrl(mediaId: number, token?: string): string {
  const base = `${getPlatform().getApiBaseUrl()}/stream/${mediaId}/hls/master.m3u8`
  if (token) {
    return `${base}?token=${encodeURIComponent(token)}`
  }
  return base
}

// Live TV stream entry URL. Including the token lets the backend record
// "recently watched" — without it the channel still plays but stays untracked.
export function getLiveStreamUrl(channelId: number, token?: string): string {
  const base = `${getPlatform().getApiBaseUrl()}/livetv/stream/${channelId}`
  if (token) {
    return `${base}?token=${encodeURIComponent(token)}`
  }
  return base
}
