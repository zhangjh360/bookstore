import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getMe, login, register } from '@/api/auth'
import type { User } from '@/types'

const TOKEN_KEY = 'bookstore_user_token'
const USER_KEY = 'bookstore_user_info'

export const useUserAuthStore = defineStore('user-auth', () => {
  const token = ref('')
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => Boolean(token.value))

  function restore() {
    token.value = localStorage.getItem(TOKEN_KEY) ?? ''
    const raw = localStorage.getItem(USER_KEY)
    if (raw) {
      try {
        user.value = JSON.parse(raw) as User
      } catch {
        user.value = null
      }
    }
  }

  function persist(tokenValue: string, userValue: User) {
    token.value = tokenValue
    user.value = userValue
    localStorage.setItem(TOKEN_KEY, tokenValue)
    localStorage.setItem(USER_KEY, JSON.stringify(userValue))
  }

  function clear() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  async function loginWithPassword(payload: { username: string; password: string }) {
    const response = await login(payload)
    persist(response.token, response.user)
  }

  async function registerUser(payload: { username: string; email: string; password: string; phone?: string }) {
    const response = await register(payload)
    persist(response.token, response.user)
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
    restore,
    persist,
    clear,
    loginWithPassword,
    registerUser,
    refreshMe
  }
})
