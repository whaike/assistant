import { defineStore } from 'pinia'
import { showToast } from '@/utils/toast.js'

export const useAppStore = defineStore('app', {
  state: () => ({
    loading: false,       // 全局加载状态
    config: {
      apiBaseUrl: '/api/v1',
      appName: '生活小助手',
      version: '1.0.0'
    }
  }),
  
  actions: {
    // 显示加载
    showLoading(title = '加载中...') {
      this.loading = true
      // Web版本暂不实现全局loading，可以后续添加
    },
    
    // 隐藏加载
    hideLoading() {
      this.loading = false
    },
    
    // 显示提示
    showToast(title, icon = 'info', duration = 2000) {
      const type = icon === 'success' ? 'success' : icon === 'error' ? 'error' : 'info'
      showToast(title, type, duration)
    },
    
    // 显示成功提示
    showSuccess(title = '操作成功') {
      showToast(title, 'success')
    },
    
    // 显示错误提示
    showError(title = '操作失败') {
      showToast(title, 'error')
    }
  }
})

