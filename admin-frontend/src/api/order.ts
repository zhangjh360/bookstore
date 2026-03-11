import http from './http'
import { unwrapPaged } from './helpers'
import type { Order, PaginatedEnvelope } from '@/types'

export interface OrderQuery {
  page: number
  page_size: number
  status?: string
}

export async function fetchAdminOrders(params: OrderQuery) {
  const payload = await http.get<PaginatedEnvelope<Order[]>>('/admin/orders', { params })
  return unwrapPaged(payload)
}

export function shipOrder(id: number) {
  return http.put<{ message: string }>(`/admin/orders/${id}/ship`)
}

export function cancelOrder(id: number) {
  return http.put<{ message: string }>(`/admin/orders/${id}/cancel`)
}
