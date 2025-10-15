import axios from 'axios'
import { getToken } from './storage.js'
import { showToast } from './toast.js'

// 创建axios实例
const request = axios.create({
  baseURL: '/api/v1',
  timeout: 10000
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    // 添加Token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response) => {
    const { data } = response
    
    // 业务错误
    if (data.code !== 0) {
      // 未登录或Token过期 (2001, 2002, 2003)
      if (data.code === 2001 || data.code === 2002 || data.code === 2003) {
        showToast('登录已过期，请重新登录', 'error')
        
        // 清除本地存储
        localStorage.removeItem('auth_token')
        localStorage.removeItem('userInfo')
        
        // 跳转到登录页
        setTimeout(() => {
          window.location.href = '/#/login'
        }, 1500)
        return Promise.reject(new Error(data.message))
      }
      
      showToast(data.message || '操作失败', 'error')
      return Promise.reject(new Error(data.message))
    }
    
    return data.data
  },
  (error) => {
    console.error('请求错误:', error)
    showToast('网络请求失败', 'error')
    return Promise.reject(error)
  }
)

// 导出便捷方法
export const get = (url, params) => {
  return request({
    url,
    method: 'GET',
    params
  })
}

export const post = (url, data) => {
  return request({
    url,
    method: 'POST',
    data
  })
}

export const put = (url, data) => {
  return request({
    url,
    method: 'PUT',
    data
  })
}

export const del = (url, params) => {
  return request({
    url,
    method: 'DELETE',
    params
  })
}

export default request

