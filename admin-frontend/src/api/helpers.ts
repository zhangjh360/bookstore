import type { ApiEnvelope, PaginatedEnvelope, Pagination } from '@/types'

export function unwrapData<T>(payload: T | ApiEnvelope<T>): T {
  if (payload && typeof payload === 'object' && 'data' in payload) {
    return (payload as ApiEnvelope<T>).data
  }
  return payload as T
}

export function unwrapPaged<T>(payload: PaginatedEnvelope<T>): { data: T; pagination: Pagination } {
  if (payload && typeof payload === 'object' && 'data' in payload && 'pagination' in payload) {
    return {
      data: payload.data,
      pagination: payload.pagination
    }
  }
  return {
    data: ([] as unknown) as T,
    pagination: { page: 1, page_size: 20, total: 0, total_page: 1 }
  }
}
