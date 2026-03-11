import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { User } from '@/types'
import { getMe, login } from '@/api/auth'

const TOKEN_KEY = 'bookstore_admin_token'
const USER_KEY = 'bookstore_admin_user'

export const useAuthStore = defineStore('admin-auth', () => {
  const token = ref<string>('')
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => Boolean(token.value))
  const isSuperAdmin = computed(() => user.value?.role === 'super_admin')

  function restore() {
    token.value = localStorage.getItem(TOKEN_KEY) ?? ''
    const rawUser = localStorage.getItem(USER_KEY)
    if (rawUser) {
      try {
        user.value = JSON.parse(rawUser) as User
      } catch {
        user.value = null
      }
    }
  }

  function persistAuth(authToken: string, authUser: User) {
    token.value = authToken
    user.value = authUser
    localStorage.setItem(TOKEN_KEY, authToken)
    localStorage.setItem(USER_KEY, JSON.stringify(authUser))
  }

  function clearAuth() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  async function loginWithPassword(payload: { username: string; password: string }) {
    const response = await login(payload)
    persistAuth(response.token, response.user)
  }

  async function refreshMe() {
    if (!token.value) return
    const me = await getMe()
    user.value = me
    localStorage.setItem(USER_KEY, JSON.stringify(me))
  }

  return {
    token,
    user,
    isLoggedIn,
    isSuperAdmin,
    restore,
    persistAuth,
    clearAuth,
    loginWithPassword,
    refreshMe
  }
})
