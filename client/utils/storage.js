// Token 相关
const TOKEN_KEY = 'auth_token'

export const setToken = (token) => {
  uni.setStorageSync(TOKEN_KEY, token)
}

export const getToken = () => {
  return uni.getStorageSync(TOKEN_KEY)
}

export const removeToken = () => {
  uni.removeStorageSync(TOKEN_KEY)
}

// 通用存储方法
export const setItem = (key, value) => {
  try {
    uni.setStorageSync(key, JSON.stringify(value))
  } catch (e) {
    console.error('setItem error:', e)
  }
}

export const getItem = (key) => {
  try {
    const value = uni.getStorageSync(key)
    return value ? JSON.parse(value) : null
  } catch (e) {
    console.error('getItem error:', e)
    return null
  }
}

export const removeItem = (key) => {
  uni.removeStorageSync(key)
}

export const clear = () => {
  uni.clearStorageSync()
}

