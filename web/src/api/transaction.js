import { get, post, put, del } from '@/utils/request.js'

/**
 * 交易相关API
 */

// 创建交易
export const createTransaction = (data) => {
  return post('/transactions', data)
}

// 获取交易列表
export const getTransactionList = (params) => {
  return get('/transactions', params)
}

// 获取交易详情
export const getTransactionDetail = (id) => {
  return get(`/transactions/${id}`)
}

// 更新交易
export const updateTransaction = (id, data) => {
  return put(`/transactions/${id}`, data)
}

// 删除交易
export const deleteTransaction = (id) => {
  return del(`/transactions/${id}`)
}

// 获取统计数据
export const getStatistics = (params) => {
  return get('/transactions/statistics', params)
}

// 手动调整分类
export const updateCategory = (id, categoryId) => {
  return put(`/transactions/${id}/category`, { category_id: categoryId })
}

// AI分类建议
export const getAIClassification = (description, type) => {
  return post('/transactions/ai-classify', { description, type })
}

// 手动触发AI分类
export const triggerAIClassification = (id) => {
  return post(`/transactions/${id}/classify`)
}

export default {
  createTransaction,
  getTransactionList,
  getTransactionDetail,
  updateTransaction,
  deleteTransaction,
  getStatistics,
  updateCategory,
  getAIClassification,
  triggerAIClassification
}

