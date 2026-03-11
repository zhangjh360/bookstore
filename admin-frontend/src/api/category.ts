import http from './http'
import { unwrapData } from './helpers'
import type { Category } from '@/types'

export interface CategoryPayload {
  name: string
  slug: string
  parent_id?: number | null
  sort?: number
}

export async function fetchCategories() {
  const payload = await http.get<Category[]>('/admin/categories')
  return unwrapData(payload)
}

export function createCategory(payload: CategoryPayload) {
  return http.post<Category>('/admin/categories', payload)
}

export function updateCategory(id: number, payload: CategoryPayload) {
  return http.put<{ message: string }>(`/admin/categories/${id}`, payload)
}

export function deleteCategory(id: number) {
  return http.delete<{ message: string }>(`/admin/categories/${id}`)
}
