import http from './http'
import { unwrapPaged } from './helpers'
import type { Book, PaginatedEnvelope, Pagination } from '@/types'

export interface BookListParams {
  page: number
  page_size: number
  keyword?: string
  category_id?: number
}

export interface BookPayload {
  title: string
  author: string
  isbn: string
  publisher?: string
  publish_date?: string
  pages?: number
  price: number
  stock: number
  description?: string
  cover?: string
  category_ids?: number[]
}

export async function fetchBooks(params: BookListParams) {
  const payload = await http.get<PaginatedEnvelope<Book[]>>('/admin/books', { params })
  return unwrapPaged(payload)
}

export function createBook(payload: BookPayload) {
  return http.post<Book>('/admin/books', payload)
}

export function updateBook(id: number, payload: BookPayload) {
  return http.put<{ message: string }>(`/admin/books/${id}`, payload)
}

export function deleteBook(id: number) {
  return http.delete<{ message: string }>(`/admin/books/${id}`)
}

export async function fetchPublicBooks(params: BookListParams): Promise<{ data: Book[]; pagination: Pagination }> {
  const payload = await http.get<PaginatedEnvelope<Book[]>>('/books', { params })
  return unwrapPaged(payload)
}
