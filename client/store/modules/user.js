import { defineStore } from 'pinia'
import { login as loginApi, register as registerApi } from '@/api/auth.js'
import { setToken, getToken, removeToken, setItem, getItem, removeItem } from '@/utils/storage.js'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: getToken() || '',
    userInfo: getItem('userInfo') || null,
    familyId: null,
    isLogin: !!getToken()
  }),
  
  getters: {
    // 获取用户昵称
    nickname: (state) => state.userInfo?.nickname || '未登录',
    
    // 获取手机号
    phone: (state) => state.userInfo?.phone || '',
    
    // 获取家庭ID
    currentFamilyId: (state) => state.familyId || state.userInfo?.family_id
  },
  
  actions: {
    // 登录
    async login(phone, password) {
      try {
        const res = await loginApi(phone, password)
        
        // 保存登录信息
        this.token = res.token
        this.userInfo = {
          user_id: res.user_id,
          phone: res.phone,
          nickname: res.nickname,
          family_id: res.family_id
        }
        this.familyId = res.family_id
        this.isLogin = true
        
        // 持久化存储
        setToken(res.token)
        setItem('userInfo', this.userInfo)
        
        return res
      } catch (error) {
        console.error('登录失败:', error)
        throw error
      }
    },
    
    // 注册
    async register(phone, password, nickname) {
      try {
        const res = await registerApi(phone, password, nickname)
        
        // 注册成功后自动登录
        this.token = res.token
        this.userInfo = {
          user_id: res.user_id,
          phone: res.phone,
          nickname: res.nickname,
          family_id: res.family_id
        }
        this.familyId = res.family_id
        this.isLogin = true
        
        // 持久化存储
        setToken(res.token)
        setItem('userInfo', this.userInfo)
        
        return res
      } catch (error) {
        console.error('注册失败:', error)
        throw error
      }
    },
    
    // 退出登录
    logout() {
      this.token = ''
      this.userInfo = null
      this.familyId = null
      this.isLogin = false
      
      // 清除存储
      removeToken()
      removeItem('userInfo')
      
      // 跳转登录页
      uni.reLaunch({
        url: '/pages/login/login'
      })
    },
    
    // 检查登录状态
    checkLogin() {
      if (!this.isLogin || !this.token) {
        uni.reLaunch({
          url: '/pages/login/login'
        })
        return false
      }
      return true
    }
  }
})

