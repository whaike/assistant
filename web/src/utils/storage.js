/**
 * 本地存储工具（Web版本）
 */

// Token 相关
const TOKEN_KEY = 'auth_token'

export const setToken = (token) => {
  localStorage.setItem(TOKEN_KEY, token)
}

export const getToken = () => {
  return localStorage.getItem(TOKEN_KEY)
}

export const removeToken = () => {
  localStorage.removeItem(TOKEN_KEY)
}

// 通用存储方法
export const setItem = (key, value) => {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch (e) {
    console.error('setItem error:', e)
  }
}

export const getItem = (key) => {
  try {
    const value = localStorage.getItem(key)
    return value ? JSON.parse(value) : null
  } catch (e) {
    console.error('getItem error:', e)
    return null
  }
}

export const removeItem = (key) => {
  localStorage.removeItem(key)
}

export const clear = () => {
  localStorage.clear()
}

export default {
  setToken,
  getToken,
  removeToken,
  setItem,
  getItem,
  removeItem,
  clear
}

