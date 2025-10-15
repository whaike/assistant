import { defineStore } from 'pinia'
import {
  createTransaction as createTransactionApi,
  getTransactionList as getTransactionListApi,
  getStatistics as getStatisticsApi,
  deleteTransaction as deleteTransactionApi
} from '@/api/transaction.js'
import { getCategoryList as getCategoryListApi } from '@/api/category.js'
import { setItem, getItem } from '@/utils/storage.js'

export const useTransactionStore = defineStore('transaction', {
  state: () => {
    const cachedCategories = getItem('categories')
    return {
      list: [],                    // 交易列表
      total: 0,                    // 总数
      statistics: null,            // 统计数据
      categories: Array.isArray(cachedCategories) ? cachedCategories : [],  // 分类列表（缓存）
      loading: false,              // 加载状态
      hasMore: true,               // 是否有更多数据
      currentPage: 1,              // 当前页码
      pageSize: 20                 // 每页数量
    }
  },
  
  getters: {
    // 支出分类
    expenseCategories: (state) => {
      return (state.categories || []).filter(c => c.type === 'expense')
    },
    
    // 收入分类
    incomeCategories: (state) => {
      return (state.categories || []).filter(c => c.type === 'income')
    },
    
    // 按分类ID获取分类
    getCategoryById: (state) => {
      return (id) => (state.categories || []).find(c => c.id === id)
    }
  },
  
  actions: {
    // 获取交易列表
    async fetchList(params = {}, append = false) {
      this.loading = true
      try {
        const defaultParams = {
          page: this.currentPage,
          page_size: this.pageSize,
          ...params
        }
        
        const res = await getTransactionListApi(defaultParams)
        
        if (append) {
          this.list = [...this.list, ...(res.list || [])]
        } else {
          this.list = res.list || []
        }
        
        this.total = res.total || 0
        this.hasMore = this.list.length < this.total
        
        return res
      } catch (error) {
        console.error('获取交易列表失败:', error)
        throw error
      } finally {
        this.loading = false
      }
    },
    
    // 加载更多
    async loadMore(params = {}) {
      if (!this.hasMore || this.loading) return
      this.currentPage++
      await this.fetchList(params, true)
    },
    
    // 刷新列表
    async refresh(params = {}) {
      this.currentPage = 1
      this.hasMore = true
      await this.fetchList(params, false)
    },
    
    // 获取统计数据
    async fetchStatistics(params = {}) {
      try {
        this.statistics = await getStatisticsApi(params)
        return this.statistics
      } catch (error) {
        console.error('获取统计数据失败:', error)
        throw error
      }
    },
    
    // 获取分类列表
    async fetchCategories() {
      try {
        const response = await getCategoryListApi()
        
        // 后端返回格式: {income: [], expense: []}
        if (response && (response.income || response.expense)) {
          // 合并收入和支出分类
          const categories = [
            ...(response.income || []),
            ...(response.expense || [])
          ]
          
          this.categories = categories
          // 缓存分类列表
          setItem('categories', categories)
          console.log('分类数据加载成功:', categories.length, '个')
          return categories
        } else if (Array.isArray(response)) {
          // 兼容直接数组格式
          this.categories = response
          setItem('categories', response)
          console.log('分类数据加载成功(数组格式):', response.length, '个')
          return response
        } else {
          console.warn('API返回的分类数据格式不正确:', response)
          this.categories = []
          return []
        }
      } catch (error) {
        console.error('获取分类列表失败:', error)
        // 确保失败时categories仍然是数组
        this.categories = this.categories || []
        throw error
      }
    },
    
    // 创建交易
    async createTransaction(data) {
      try {
        const res = await createTransactionApi(data)
        
        // 获取当月统计数据
        const currentDate = new Date()
        const startOfMonth = new Date(currentDate.getFullYear(), currentDate.getMonth(), 1)
        const endOfMonth = new Date(currentDate.getFullYear(), currentDate.getMonth() + 1, 0)
        
        const startDate = startOfMonth.toISOString().split('T')[0] // YYYY-MM-DD
        const endDate = endOfMonth.toISOString().split('T')[0] // YYYY-MM-DD
        
        // 刷新列表和统计
        await Promise.all([
          this.refresh(),
          this.fetchStatistics({ start_date: startDate, end_date: endDate })
        ])
        
        return res
      } catch (error) {
        console.error('创建交易失败:', error)
        throw error
      }
    },
    
    // 删除交易
    async deleteTransaction(id) {
      try {
        await deleteTransactionApi(id)
        
        // 从列表中移除
        this.list = this.list.filter(item => item.id !== id)
        this.total--
        
        // 刷新统计
        await this.fetchStatistics()
      } catch (error) {
        console.error('删除交易失败:', error)
        throw error
      }
    },
    
    // 重置状态
    reset() {
      this.list = []
      this.total = 0
      this.statistics = null
      this.loading = false
      this.hasMore = true
      this.currentPage = 1
    }
  }
})

