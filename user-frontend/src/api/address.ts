import http from './http'
import { unwrapData } from './helpers'
import type { Address } from '@/types'

const BASE_PATH = '/addresses'

function normalizeAddressList(payload: unknown): Address[] {
  if (payload && typeof payload === 'object' && 'data' in payload) {
    return ((payload as { data: Address[] }).data ?? []) as Address[]
  }
  return (Array.isArray(payload) ? payload : []) as Address[]
}

export async function fetchAddresses() {
  const payload = await http.get<Address[]>(BASE_PATH, { silentError: true })
  return normalizeAddressList(payload)
}

export async function createAddress(payload: Omit<Address, 'id'>) {
  const response = await http.post<Address>(BASE_PATH, payload, { silentError: true })
  return unwrapData(response)
}

export async function updateAddress(id: number, payload: Omit<Address, 'id'>) {
  const response = await http.put<Address>(`${BASE_PATH}/${id}`, payload, { silentError: true })
  return unwrapData(response)
}

export async function deleteAddress(id: number) {
  return http.delete<{ message: string }>(`${BASE_PATH}/${id}`, { silentError: true })
}
