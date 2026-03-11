import http from './http'
import { unwrapPaged } from './helpers'
import type { Book, PaginatedEnvelope } from '@/types'

export interface BookQuery {
  page: number
  page_size: number
  keyword?: string
  category_id?: number
  sort_by?: string
}

export async function fetchBooks(params: BookQuery) {
  const payload = await http.get<PaginatedEnvelope<Book[]>>('/books', { params })
  return unwrapPaged(payload)
}

export function fetchBookDetail(id: number) {
  return http.get<Book>(`/books/${id}`)
}
