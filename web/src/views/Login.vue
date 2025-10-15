<template>
  <div class="login-page">
    <div class="login-header">
      <span class="login-logo">🏠</span>
      <span class="login-title">生活小助手</span>
      <span class="login-subtitle">智能记账，轻松理财</span>
    </div>
    
    <div class="login-form">
      <div class="login-tabs">
        <div
          class="login-tab"
          :class="{ 'login-tab--active': isLogin }"
          @click="switchMode(true)"
        >
          <span>登录</span>
        </div>
        <div
          class="login-tab"
          :class="{ 'login-tab--active': !isLogin }"
          @click="switchMode(false)"
        >
          <span>注册</span>
        </div>
      </div>
      
      <div class="form-group">
        <div class="form-label">手机号</div>
        <input
          class="form-input"
          type="tel"
          maxlength="11"
          v-model="formData.phone"
          placeholder="请输入11位手机号"
        />
      </div>
      
      <div class="form-group">
        <div class="form-label">密码</div>
        <input
          class="form-input"
          :type="showPassword ? 'text' : 'password'"
          maxlength="20"
          v-model="formData.password"
          placeholder="8-20位，包含字母和数字"
        />
        <div class="form-icon" @click="showPassword = !showPassword">
          {{ showPassword ? '👁️' : '👁️‍🗨️' }}
        </div>
      </div>
      
      <div v-if="!isLogin" class="form-group">
        <div class="form-label">昵称</div>
        <input
          class="form-input"
          type="text"
          maxlength="20"
          v-model="formData.nickname"
          placeholder="请输入昵称"
        />
      </div>
      
      <button class="submit-btn" :disabled="loading" @click="handleSubmit">
        {{ loading ? '提交中...' : (isLogin ? '登录' : '注册') }}
      </button>
      
      <div class="login-tip" @click="switchMode(!isLogin)">
        <span>{{ isLogin ? '还没有账号？去注册' : '已有账号？去登录' }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store'
import { validatePhone, validatePassword, validateNickname } from '@/utils/validate.js'
import { showToast } from '@/utils/toast.js'

const router = useRouter()
const userStore = useUserStore()

const formData = ref({
  phone: '',
  password: '',
  nickname: ''
})

const isLogin = ref(true)
const showPassword = ref(false)
const loading = ref(false)

const switchMode = (login) => {
  isLogin.value = login
  formData.value = { phone: '', password: '', nickname: '' }
}

const validate = () => {
  if (!validatePhone(formData.value.phone)) {
    showToast('请输入正确的手机号', 'error')
    return false
  }
  
  if (!validatePassword(formData.value.password)) {
    showToast('密码必须8-20位，包含字母和数字', 'error')
    return false
  }
  
  if (!isLogin.value && !validateNickname(formData.value.nickname)) {
    showToast('昵称长度应在2-20个字符之间', 'error')
    return false
  }
  
  return true
}

const handleSubmit = async () => {
  if (!validate()) return
  
  loading.value = true
  
  try {
    if (isLogin.value) {
      await userStore.login(formData.value.phone, formData.value.password)
      showToast('登录成功', 'success')
      setTimeout(() => router.push('/index'), 1500)
    } else {
      await userStore.register(formData.value.phone, formData.value.password, formData.value.nickname)
      showToast('注册成功', 'success')
      setTimeout(() => router.push('/index'), 1500)
    }
  } catch (error) {
    console.error('提交失败:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.login-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 0 30px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.login-header {
  text-align: center;
  margin-bottom: 40px;
  
  .login-logo {
    font-size: 60px;
    display: block;
    margin-bottom: 10px;
  }
  
  .login-title {
    display: block;
    font-size: 24px;
    font-weight: bold;
    color: #ffffff;
    margin-bottom: 8px;
  }
  
  .login-subtitle {
    display: block;
    font-size: 14px;
    color: rgba(255, 255, 255, 0.8);
  }
}

.login-form {
  background: #ffffff;
  border-radius: 12px;
  padding: 20px 15px;
}

.login-tabs {
  display: flex;
  margin-bottom: 20px;
  border-bottom: 1px solid #e5e5e5;
}

.login-tab {
  flex: 1;
  text-align: center;
  padding: 10px 0;
  font-size: 16px;
  color: #999999;
  position: relative;
  cursor: pointer;
  
  &--active {
    color: $color-primary;
    font-weight: bold;
    
    &::after {
      content: '';
      position: absolute;
      bottom: 0;
      left: 50%;
      transform: translateX(-50%);
      width: 30px;
      height: 2px;
      background: $color-primary;
      border-radius: 1px;
    }
  }
}

.form-group {
  margin-bottom: 16px;
  position: relative;
  
  .form-label {
    font-size: 14px;
    color: $text-color;
    margin-bottom: 8px;
  }
  
  .form-input {
    width: 100%;
    height: 44px;
    padding: 0 12px;
    background: #f5f5f5;
    border-radius: 6px;
    font-size: 15px;
  }
  
  .form-icon {
    position: absolute;
    right: 12px;
    bottom: 12px;
    font-size: 16px;
    cursor: pointer;
  }
}

.submit-btn {
  width: 100%;
  height: 44px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #ffffff;
  border-radius: 6px;
  font-size: 16px;
  font-weight: bold;
  margin-top: 10px;
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.login-tip {
  text-align: center;
  margin-top: 15px;
  font-size: 13px;
  color: #999999;
  cursor: pointer;
}
</style>

