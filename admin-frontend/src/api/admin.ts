import http from './http'
import { unwrapPaged } from './helpers'
import type { AuditLog, PaginatedEnvelope, User } from '@/types'

export async function fetchUsers(params: { page: number; page_size: number }) {
  const payload = await http.get<PaginatedEnvelope<User[]>>('/admin/users', {
    params,
    silentError: true
  })
  return unwrapPaged(payload)
}

export async function fetchAuditLogs(params: { page: number; page_size: number }) {
  const payload = await http.get<PaginatedEnvelope<AuditLog[]>>('/admin/audit-logs', { params })
  return unwrapPaged(payload)
}
