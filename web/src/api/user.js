import { get, post } from '@/utils/request.js'

/**
 * 用户相关API
 */

// 获取用户家庭列表
export const getUserFamilies = () => {
  return get('/user/families')
}

// 切换家庭
export const switchFamily = (familyId) => {
  return post('/user/switch-family', { family_id: familyId })
}

// 获取用户信息
export const getUserProfile = () => {
  return get('/user/profile')
}

export default {
  getUserFamilies,
  switchFamily,
  getUserProfile
}

