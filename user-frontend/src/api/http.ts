import axios, { AxiosError } from 'axios'
import { message } from 'ant-design-vue'

const TOKEN_KEY = 'bookstore_user_token'
const USER_KEY = 'bookstore_user_info'

const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api',
  timeout: 12000
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers = config.headers ?? {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => response.data,
  (error: AxiosError) => {
    const status = error.response?.status
    const payload = error.response?.data as Record<string, unknown> | undefined
    const config = error.config ?? {}

    let msg = '请求失败，请稍后重试'
    if (typeof payload?.message === 'string' && payload.message) {
      msg = payload.message
    } else if (typeof payload?.error === 'string' && payload.error) {
      msg = payload.error
    } else if (error.message) {
      msg = error.message
    }

    if (status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      if (!location.pathname.startsWith('/auth')) {
        location.href = '/auth'
      }
    }

    if (!config.silentError) {
      message.error(msg)
    }

    return Promise.reject(new Error(msg))
  }
)

export default http
