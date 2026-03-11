import axios, { AxiosError } from 'axios'
import { ElMessage } from 'element-plus'

const TOKEN_KEY = 'bookstore_admin_token'
const USER_KEY = 'bookstore_admin_user'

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
    const config = error.config ?? {}
    const status = error.response?.status
    const payload = error.response?.data as Record<string, unknown> | undefined

    let message = '请求失败，请稍后重试'
    if (typeof payload?.message === 'string' && payload.message) {
      message = payload.message
    } else if (typeof payload?.error === 'string' && payload.error) {
      message = payload.error
    } else if (error.message) {
      message = error.message
    }

    if (status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      if (location.pathname !== '/login') {
        location.href = '/login'
      }
    }

    if (!config.silentError) {
      ElMessage.error(message)
    }

    return Promise.reject(new Error(message))
  }
)

export default http
