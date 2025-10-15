import { get, post, put, del } from '@/utils/request.js'

/**
 * 预算管理相关API
 */

// 创建预算
export const createBudget = (data) => {
  return post('/budgets', data)
}

// 获取预算列表
export const getBudgets = (params) => {
  return get('/budgets', params)
}

// 获取预算详情
export const getBudget = (id) => {
  return get(`/budgets/${id}`)
}

// 更新预算
export const updateBudget = (id, data) => {
  return put(`/budgets/${id}`, data)
}

// 删除预算
export const deleteBudget = (id) => {
  return del(`/budgets/${id}`)
}

// 获取预算进度
export const getBudgetProgress = () => {
  return get('/budgets/progress')
}

// 获取预算预警
export const getBudgetAlerts = () => {
  return get('/budgets/alerts')
}

export default {
  createBudget,
  getBudgets,
  getBudget,
  updateBudget,
  deleteBudget,
  getBudgetProgress,
  getBudgetAlerts
}
