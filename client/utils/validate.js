/**
 * 表单验证工具
 */

// 验证手机号
export const validatePhone = (phone) => {
  const reg = /^1[3-9]\d{9}$/
  return reg.test(phone)
}

// 验证密码
export const validatePassword = (password) => {
  if (!password) return false
  if (password.length < 8 || password.length > 20) return false
  // 必须包含字母和数字
  const hasLetter = /[a-zA-Z]/.test(password)
  const hasNumber = /\d/.test(password)
  return hasLetter && hasNumber
}

// 验证金额
export const validateAmount = (amount) => {
  const num = parseFloat(amount)
  return !isNaN(num) && num > 0
}

// 验证昵称
export const validateNickname = (nickname) => {
  return nickname && nickname.trim().length >= 2 && nickname.trim().length <= 20
}

export default {
  validatePhone,
  validatePassword,
  validateAmount,
  validateNickname
}

