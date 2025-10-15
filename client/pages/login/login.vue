<template>
  <view class="login-page">
    <view class="login-header">
      <text class="login-logo">🏠</text>
      <text class="login-title">生活小助手</text>
      <text class="login-subtitle">智能记账，轻松理财</text>
    </view>
    
    <view class="login-form">
      <!-- 登录/注册切换 -->
      <view class="login-tabs">
        <view
          class="login-tab"
          :class="{ 'login-tab--active': isLogin }"
          @click="switchMode(true)"
        >
          <text>登录</text>
        </view>
        <view
          class="login-tab"
          :class="{ 'login-tab--active': !isLogin }"
          @click="switchMode(false)"
        >
          <text>注册</text>
        </view>
      </view>
      
      <!-- 表单 -->
      <view class="form-group">
        <view class="form-label">手机号</view>
        <input
          class="form-input"
          type="number"
          maxlength="11"
          v-model="formData.phone"
          placeholder="请输入11位手机号"
        />
      </view>
      
      <view class="form-group">
        <view class="form-label">密码</view>
        <input
          class="form-input"
          :type="showPassword ? 'text' : 'password'"
          maxlength="20"
          v-model="formData.password"
          placeholder="8-20位，包含字母和数字"
        />
        <view class="form-icon" @click="showPassword = !showPassword">
          {{ showPassword ? '👁️' : '👁️‍🗨️' }}
        </view>
      </view>
      
      <view v-if="!isLogin" class="form-group">
        <view class="form-label">昵称</view>
        <input
          class="form-input"
          type="text"
          maxlength="20"
          v-model="formData.nickname"
          placeholder="请输入昵称"
        />
      </view>
      
      <!-- 提交按钮 -->
      <button class="submit-btn" :loading="loading" @click="handleSubmit">
        {{ isLogin ? '登录' : '注册' }}
      </button>
      
      <!-- 切换提示 -->
      <view class="login-tip" @click="switchMode(!isLogin)">
        <text>{{ isLogin ? '还没有账号？去注册' : '已有账号？去登录' }}</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { useUserStore } from '@/store'
import { validatePhone, validatePassword, validateNickname } from '@/utils/validate.js'

const userStore = useUserStore()

// 表单数据
const formData = ref({
  phone: '',
  password: '',
  nickname: ''
})

// 状态
const isLogin = ref(true)
const showPassword = ref(false)
const loading = ref(false)

// 切换登录/注册模式
const switchMode = (login) => {
  isLogin.value = login
  // 清空表单
  formData.value = {
    phone: '',
    password: '',
    nickname: ''
  }
}

// 表单验证
const validate = () => {
  // 验证手机号
  if (!validatePhone(formData.value.phone)) {
    uni.showToast({
      title: '请输入正确的手机号',
      icon: 'none'
    })
    return false
  }
  
  // 验证密码
  if (!validatePassword(formData.value.password)) {
    uni.showToast({
      title: '密码必须8-20位，包含字母和数字',
      icon: 'none'
    })
    return false
  }
  
  // 注册时验证昵称
  if (!isLogin.value && !validateNickname(formData.value.nickname)) {
    uni.showToast({
      title: '昵称长度应在2-20个字符之间',
      icon: 'none'
    })
    return false
  }
  
  return true
}

// 提交表单
const handleSubmit = async () => {
  // 验证表单
  if (!validate()) return
  
  loading.value = true
  
  try {
    if (isLogin.value) {
      // 登录
      await userStore.login(formData.value.phone, formData.value.password)
      
      uni.showToast({
        title: '登录成功',
        icon: 'success'
      })
      
      // 跳转首页
      setTimeout(() => {
        uni.switchTab({
          url: '/pages/index/index'
        })
      }, 1500)
    } else {
      // 注册
      await userStore.register(
        formData.value.phone,
        formData.value.password,
        formData.value.nickname
      )
      
      uni.showToast({
        title: '注册成功',
        icon: 'success'
      })
      
      // 跳转首页
      setTimeout(() => {
        uni.switchTab({
          url: '/pages/index/index'
        })
      }, 1500)
    }
  } catch (error) {
    console.error('提交失败:', error)
    // 错误提示由request.js统一处理
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 0 60rpx;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.login-header {
  text-align: center;
  margin-bottom: 80rpx;
  
  .login-logo {
    font-size: 120rpx;
    display: block;
    margin-bottom: 20rpx;
  }
  
  .login-title {
    display: block;
    font-size: 48rpx;
    font-weight: bold;
    color: #ffffff;
    margin-bottom: 16rpx;
  }
  
  .login-subtitle {
    display: block;
    font-size: 28rpx;
    color: rgba(255, 255, 255, 0.8);
  }
}

.login-form {
  background: #ffffff;
  border-radius: 24rpx;
  padding: 40rpx 30rpx;
}

.login-tabs {
  display: flex;
  margin-bottom: 40rpx;
  border-bottom: 2rpx solid #e5e5e5;
}

.login-tab {
  flex: 1;
  text-align: center;
  padding: 20rpx 0;
  font-size: 32rpx;
  color: #999999;
  position: relative;
  
  &--active {
    color: $uni-color-primary;
    font-weight: bold;
    
    &::after {
      content: '';
      position: absolute;
      bottom: 0;
      left: 50%;
      transform: translateX(-50%);
      width: 60rpx;
      height: 4rpx;
      background: $uni-color-primary;
      border-radius: 2rpx;
    }
  }
}

.form-group {
  margin-bottom: 32rpx;
  position: relative;
  
  .form-label {
    font-size: 28rpx;
    color: $uni-text-color;
    margin-bottom: 16rpx;
  }
  
  .form-input {
    width: 100%;
    height: 88rpx;
    padding: 0 24rpx;
    background: #f5f5f5;
    border-radius: 12rpx;
    font-size: 30rpx;
  }
  
  .form-icon {
    position: absolute;
    right: 24rpx;
    bottom: 24rpx;
    font-size: 32rpx;
    cursor: pointer;
  }
}

.submit-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #ffffff;
  border-radius: 12rpx;
  font-size: 32rpx;
  font-weight: bold;
  border: none;
  margin-top: 20rpx;
  
  &::after {
    border: none;
  }
}

.login-tip {
  text-align: center;
  margin-top: 30rpx;
  font-size: 26rpx;
  color: #999999;
}
</style>

