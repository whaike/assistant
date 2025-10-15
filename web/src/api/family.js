import { get, post, put, del } from '@/utils/request.js'

/**
 * 家庭管理相关API
 */

// 获取家庭信息
export const getFamilyInfo = () => {
  return get('/family')
}

// 更新家庭信息
export const updateFamilyInfo = (data) => {
  return put('/family', data)
}

// 获取家庭成员列表
export const getFamilyMembers = () => {
  return get('/family/members')
}

// 生成邀请码
export const generateInviteCode = () => {
  return post('/family/invite')
}

// 加入家庭
export const joinFamily = (inviteCode) => {
  return post('/family/join', { invite_code: inviteCode })
}

// 移除成员
export const removeFamilyMember = (userId) => {
  return del(`/family/members/${userId}`)
}

// 更新成员角色
export const updateMemberRole = (userId, role) => {
  return put('/family/members/role', { user_id: userId, role })
}

export default {
  getFamilyInfo,
  updateFamilyInfo,
  getFamilyMembers,
  generateInviteCode,
  joinFamily,
  removeFamilyMember,
  updateMemberRole
}

