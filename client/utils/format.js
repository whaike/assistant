/**
 * 格式化工具函数
 */

// 格式化金额
export const formatMoney = (amount) => {
  if (!amount && amount !== 0) return '0.00'
  return parseFloat(amount).toFixed(2)
}

// 格式化日期
export const formatDate = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

// 格式化时间
export const formatTime = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  return `${hours}:${minutes}`
}

// 格式化日期时间
export const formatDateTime = (dateStr) => {
  if (!dateStr) return ''
  return `${formatDate(dateStr)} ${formatTime(dateStr)}`
}

// 格式化相对时间（今天、昨天等）
export const formatRelativeDate = (dateStr) => {
  if (!dateStr) return ''
  
  const date = new Date(dateStr)
  const today = new Date()
  const yesterday = new Date(today)
  yesterday.setDate(yesterday.getDate() - 1)
  
  const dateString = formatDate(dateStr)
  const todayString = formatDate(today)
  const yesterdayString = formatDate(yesterday)
  
  if (dateString === todayString) {
    return '今天'
  } else if (dateString === yesterdayString) {
    return '昨天'
  } else {
    return dateString
  }
}

// 格式化月份
export const formatMonth = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  return `${year}-${month}`
}

export default {
  formatMoney,
  formatDate,
  formatTime,
  formatDateTime,
  formatRelativeDate,
  formatMonth
}

