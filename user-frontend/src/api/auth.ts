import http from './http'
import type { AuthPayload, User } from '@/types'

export function login(payload: { username: string; password: string }) {
  return http.post<AuthPayload>('/auth/login', payload)
}

export function register(payload: { username: string; email: string; password: string; phone?: string }) {
  return http.post<AuthPayload>('/auth/register', payload)
}

export function getMe() {
  return http.get<User>('/auth/me', { silentError: true })
}
