// Generic API responses & filesystem browser

export interface ApiResponse<T> {
  data: T
  statusCode: number
  /** Only on a list cut into pages. */
  pagination?: Pagination
}

export interface Pagination {
  page: number
  pageSize: number
  totalPages: number
  total: number
}

export interface ApiErrorResponse {
  error: string
  /** MODULE:NNNNN, e.g. "AUTH:10001". Older servers send only `error`. */
  errorCode?: string
  statusCode?: number
  errorTrace?: { field: string; message: string }[]
}

export interface FsDirEntry {
  name: string
  path: string
}

export interface FsBrowseResponse {
  current: string
  parent?: string
  dirs: FsDirEntry[]
}

export interface ImageResource {
  url: string
  srcset: Record<string, string>
  type: 'poster' | 'backdrop' | 'still' | 'logo' | 'cover'
  aspect: string
  width?: number
  height?: number
  blurhash?: string | null
}
