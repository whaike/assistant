import { defineStore } from 'pinia'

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
      uni.showLoading({
        title,
        mask: true
      })
    },
    
    // 隐藏加载
    hideLoading() {
      this.loading = false
      uni.hideLoading()
    },
    
    // 显示提示
    showToast(title, icon = 'none', duration = 2000) {
      uni.showToast({
        title,
        icon,
        duration
      })
    },
    
    // 显示成功提示
    showSuccess(title = '操作成功') {
      this.showToast(title, 'success')
    },
    
    // 显示错误提示
    showError(title = '操作失败') {
      this.showToast(title, 'none')
    }
  }
})

