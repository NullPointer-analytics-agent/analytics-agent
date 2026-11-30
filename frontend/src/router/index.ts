
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

export const API_BASE_URL: string = import.meta.env.VITE_API_URL || 'http://localhost:8083/api'

const api = axios.create({
  baseURL: API_BASE_URL,
})
export default api

api.interceptors.request.use((config) => {
  const authStore = useAuthStore()
  if (authStore.token) {
    config.headers.Authorization = `Bearer ${authStore.token}`
  }
  return config
})

api.interceptors.response.use(
  (r) => r,
  async (error) => {
    const isLoginRequest = error.config?.url?.includes('/auth/login')
    if (error.response?.status === 401 && !isLoginRequest) {
      const authStore = useAuthStore()
      authStore.logout()
      const { default: router } = await import('@/router')
      router.push('/login')
    }
    return Promise.reject(error)
  },
)
