import { defineStore } from 'pinia'
import { getCategoryList } from '@/api/category.js'

export const useCategoryStore = defineStore('category', {
  state: () => ({
    categories: [],
    loading: false,
    error: null,
    lastFetchTime: null
  }),

  getters: {
    // 支出分类
    expenseCategories: (state) => {
      return state.categories.filter(cat => cat.type === 'expense')
    },

    // 收入分类
    incomeCategories: (state) => {
      return state.categories.filter(cat => cat.type === 'income')
    },

    // 根据ID获取分类
    getCategoryById: (state) => (id) => {
      return state.categories.find(cat => cat.id === id)
    },

    // 根据类型获取分类
    getCategoriesByType: (state) => (type) => {
      return state.categories.filter(cat => cat.type === type)
    },

    // 是否需要重新获取（5分钟缓存）
    shouldRefetch: (state) => {
      if (!state.lastFetchTime) return true
      const fiveMinutes = 5 * 60 * 1000
      return Date.now() - state.lastFetchTime > fiveMinutes
    }
  },

  actions: {
    // 获取分类列表
    async fetchCategories(force = false) {
      // 如果有缓存且未过期，不重新获取
      if (!force && this.categories.length > 0 && !this.shouldRefetch) {
        return this.categories
      }

      this.loading = true
      this.error = null

      try {
        const response = await getCategoryList()
        
        // 处理不同的响应格式
        let categories = []
        
        if (Array.isArray(response)) {
          // 如果是数组，直接使用
          categories = response
        } else if (response && typeof response === 'object') {
          // 如果是对象（包含income和expense），合并数组
          if (response.income && response.expense) {
            categories = [...response.income, ...response.expense]
          }
        }
        
        this.categories = categories
        this.lastFetchTime = Date.now()
        return this.categories
      } catch (err) {
        this.error = err.message || '获取分类失败'
        this.categories = [] // 确保出错时也是数组
        console.error('❌ 获取分类失败:', err)
        throw err
      } finally {
        this.loading = false
      }
    },

    // 清空分类
    clearCategories() {
      this.categories = []
      this.lastFetchTime = null
      this.error = null
    },

    // 添加分类（本地更新）
    addCategory(category) {
      this.categories.push(category)
    },

    // 更新分类（本地更新）
    updateCategory(id, updates) {
      const index = this.categories.findIndex(cat => cat.id === id)
      if (index !== -1) {
        this.categories[index] = { ...this.categories[index], ...updates }
      }
    },

    // 删除分类（本地更新）
    removeCategory(id) {
      const index = this.categories.findIndex(cat => cat.id === id)
      if (index !== -1) {
        this.categories.splice(index, 1)
      }
    }
  }
})

