import http from './http'
import { unwrapData } from './helpers'
import type { Category } from '@/types'

export async function fetchCategories() {
  const payload = await http.get<Category[]>('/categories')
  return unwrapData(payload)
}
