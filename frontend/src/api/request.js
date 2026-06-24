import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router'
import { useUserStore } from '../store/user'

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || 'http://localhost:8080/api',
  timeout: 20000
})

request.interceptors.request.use((config) => {
  const token = localStorage.getItem('gameops_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

request.interceptors.response.use(
  (response) => {
    const payload = response.data
    if (payload.code === 200) {
      return payload.data
    }
    if (payload.code === 401) {
      const store = useUserStore()
      store.logout()
      router.replace('/login')
    }
    ElMessage.error(payload.msg || '请求失败')
    return Promise.reject(new Error(payload.msg || '请求失败'))
  },
  (error) => {
    ElMessage.error(error.message || '网络异常')
    return Promise.reject(error)
  }
)

export default request
