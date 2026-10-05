/**
 * @velox/shared — API client exports
 */

export {
  api,
  ApiError,
  setTokenCallbacks,
  setSessionExpiredCallback,
  getDirectStreamUrl,
  getHlsMasterUrl,
  getLiveStreamUrl,
  refreshAccessToken,
  nextPageOffset,
} from './client'

export type { Page } from './client'
export type { ApiErrorResponse, ApiResponse, Pagination } from '../types/index'
