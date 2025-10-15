import { get } from '@/utils/request.js'

/**
 * 数据分析相关API
 */

// 获取消费趋势数据
export const getTrends = (params) => {
  return get('/analytics/trends', params)
}

// 获取分类分析数据
export const getCategoryAnalysis = (params) => {
  return get('/analytics/categories', params)
}

// 获取对比分析数据
export const getComparison = (params) => {
  return get('/analytics/comparison', params)
}

export default {
  getTrends,
  getCategoryAnalysis,
  getComparison
}
