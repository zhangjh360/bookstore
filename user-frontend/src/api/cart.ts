import http from './http'
import { unwrapData } from './helpers'
import type { CartItem } from '@/types'

export async function fetchCart() {
  const payload = await http.get<CartItem[]>('/cart')
  return unwrapData(payload)
}

export function addToCart(payload: { book_id: number; quantity: number }) {
  return http.post<{ message: string }>('/cart', payload)
}

export function updateCartItem(id: number, payload: { quantity: number }) {
  return http.put<{ message: string }>(`/cart/${id}`, payload)
}

export function removeCartItem(id: number) {
  return http.delete<{ message: string }>(`/cart/${id}`)
}
