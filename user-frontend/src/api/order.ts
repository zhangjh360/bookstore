import http from './http'
import { unwrapPaged } from './helpers'
import type { Order, PaginatedEnvelope } from '@/types'

export async function fetchOrders(params: { page: number; page_size: number; status?: string }) {
  const payload = await http.get<PaginatedEnvelope<Order[]>>('/orders', { params })
  return unwrapPaged(payload)
}

export function fetchOrderDetail(id: number) {
  return http.get<Order>(`/orders/${id}`)
}

export function createOrder(payload: { address_id: number; remark?: string }) {
  return http.post<Order>('/orders', payload)
}

export function payOrder(id: number, payload?: { payment_method?: string }) {
  return http.post<{ message: string }>(`/orders/${id}/pay`, payload)
}
