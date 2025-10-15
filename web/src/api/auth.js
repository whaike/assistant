import { post } from '@/utils/request.js'

/**
 * 认证相关API
 */

// 用户注册
export const register = (phone, password, nickname) => {
  return post('/auth/register', {
    phone,
    password,
    nickname
  })
}

// 用户登录
export const login = (phone, password) => {
  return post('/auth/login', {
    phone,
    password
  })
}

export default {
  register,
  login
}

