import { getToken } from './storage.js'

// 配置
const config = {
  baseURL: process.env.NODE_ENV === 'development' 
    ? 'http://localhost:8080/api/v1'
    : '/api/v1',
  timeout: 10000
}

// 请求拦截
const requestInterceptor = (options) => {
  // 添加 token
  const token = getToken()
  if (token) {
    options.header = {
      ...options.header,
      'Authorization': `Bearer ${token}`
    }
  }
  
  // 添加默认 header
  options.header = {
    'Content-Type': 'application/json',
    ...options.header
  }
  
  return options
}

// 响应拦截
const responseInterceptor = (response) => {
  const { data, statusCode } = response
  
  // HTTP 错误
  if (statusCode !== 200) {
    uni.showToast({
      title: '请求失败',
      icon: 'none'
    })
    return Promise.reject(new Error('请求失败'))
  }
  
  // 业务错误
  if (data.code !== 0) {
    // token 过期
    if (data.code === 2002 || data.code === 2003) {
      uni.showToast({
        title: 'Token已过期，请重新登录',
        icon: 'none'
      })
      // 跳转到登录页
      setTimeout(() => {
        uni.reLaunch({
          url: '/pages/login/login'
        })
      }, 1500)
      return Promise.reject(new Error(data.message))
    }
    
    uni.showToast({
      title: data.message || '操作失败',
      icon: 'none'
    })
    return Promise.reject(new Error(data.message))
  }
  
  return data.data
}

// 封装请求方法
const request = (options) => {
  return new Promise((resolve, reject) => {
    // 处理请求选项
    const requestOptions = requestInterceptor({
      url: config.baseURL + options.url,
      method: options.method || 'GET',
      data: options.data,
      header: options.header || {},
      timeout: options.timeout || config.timeout
    })
    
    // 发起请求
    uni.request({
      ...requestOptions,
      success: (response) => {
        responseInterceptor(response)
          .then(resolve)
          .catch(reject)
      },
      fail: (error) => {
        uni.showToast({
          title: '网络请求失败',
          icon: 'none'
        })
        reject(error)
      }
    })
  })
}

// 导出便捷方法
export const get = (url, params) => {
  return request({
    url,
    method: 'GET',
    data: params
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
    data: params
  })
}

export default request

