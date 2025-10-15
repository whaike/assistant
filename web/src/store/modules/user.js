import { defineStore } from 'pinia'
import { login as loginApi, register as registerApi } from '@/api/auth.js'
import { getUserFamilies, switchFamily as switchFamilyApi } from '@/api/user.js'
import { setToken, getToken, removeToken, setItem, getItem, removeItem } from '@/utils/storage.js'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: getToken() || '',
    userInfo: getItem('userInfo') || null,
    familyId: null,
    isLogin: !!getToken()
  }),
  
  getters: {
    // 获取用户ID
    id: (state) => state.userInfo?.user_id || state.userInfo?.id || null,
    
    // 获取用户昵称
    nickname: (state) => state.userInfo?.nickname || '未登录',
    
    // 获取手机号
    phone: (state) => state.userInfo?.phone || '',
    
    // 获取家庭ID
    currentFamilyId: (state) => state.familyId || state.userInfo?.family_id,
    
    // 获取角色
    role: (state) => state.userInfo?.role || null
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
      window.location.href = '/#/login'
    },
    
    // 检查登录状态
    checkLogin() {
      if (!this.isLogin || !this.token) {
        window.location.href = '/#/login'
        return false
      }
      return true
    },
    
    // 获取用户家庭列表
    async fetchFamilies() {
      try {
        const result = await getUserFamilies()
        return result
      } catch (error) {
        console.error('获取家庭列表失败:', error)
        throw error
      }
    },
    
    // 切换家庭
    async switchFamily(familyId) {
      try {
        const result = await switchFamilyApi(familyId)
        
        // 更新本地状态
        this.token = result.token
        this.familyId = result.family_id
        
        // 更新用户信息中的family_id
        if (this.userInfo) {
          this.userInfo.family_id = result.family_id
          this.userInfo.role = result.my_role
          setItem('userInfo', this.userInfo)
        }
        
        // 更新token
        setToken(result.token)
        
        return result
      } catch (error) {
        console.error('切换家庭失败:', error)
        throw error
      }
    }
  }
})

