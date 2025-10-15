import { get } from '@/utils/request.js'

/**
 * 分类相关API
 */

// 获取分类列表
export const getCategoryList = (params) => {
  return get('/categories', params)
}

export default {
  getCategoryList
}

