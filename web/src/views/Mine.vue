<template>
  <div class="mine-page">
    <div class="user-card">
      <div class="user-avatar">
        <span class="avatar-icon">👤</span>
      </div>
      <div class="user-info">
        <span class="user-nickname">{{ userStore.nickname }}</span>
        <span class="user-phone">{{ userStore.phone }}</span>
      </div>
    </div>
    
    <div class="menu-section">
      <div class="section-title">家庭管理</div>
      
      <div class="menu-item" @click="goToFamilyList">
        <div class="menu-item__left">
          <span class="menu-item__icon">👥</span>
          <span class="menu-item__title">我的家庭</span>
        </div>
        <span class="menu-item__arrow">→</span>
      </div>
      
      <div class="menu-item" @click="handleFamilyInfo">
        <div class="menu-item__left">
          <span class="menu-item__icon">🏠</span>
          <span class="menu-item__title">当前家庭</span>
        </div>
        <span class="menu-item__arrow">→</span>
      </div>
      
      <div class="menu-item" @click="goToJoinFamily">
        <div class="menu-item__left">
          <span class="menu-item__icon">🎫</span>
          <span class="menu-item__title">加入家庭</span>
        </div>
        <span class="menu-item__arrow">→</span>
      </div>
    </div>
    
    <div class="menu-section">
      <div class="section-title">其他</div>
      
      <div class="menu-item" @click="handleAbout">
        <div class="menu-item__left">
          <span class="menu-item__icon">ℹ️</span>
          <span class="menu-item__title">关于我们</span>
        </div>
        <span class="menu-item__arrow">→</span>
      </div>
    </div>
    
    <div class="logout-section">
      <button class="logout-btn" @click="handleLogout">
        退出登录
      </button>
    </div>
    
    <div class="version-info">
      <span>版本 1.0.0</span>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store'
import { showToast } from '@/utils/toast.js'

const router = useRouter()
const userStore = useUserStore()

const handleAbout = () => {
  alert('生活小助手 v1.0.0\n\n一款智能记账应用，帮助您更好地管理财务。\n\n支持AI自动分类、预算管理、数据分析等功能。')
}

const goToFamilyList = () => {
  router.push('/family-list')
}

const handleFamilyInfo = () => {
  router.push('/family-info')
}

const goToJoinFamily = () => {
  router.push('/join-family')
}

const handleLogout = () => {
  if (confirm('确定要退出登录吗？')) {
    userStore.logout()
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.mine-page {
  min-height: 100vh;
  background: $bg-color-grey;
  padding-bottom: calc(#{$tabbar-height} + 20px);
}

.user-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 30px 15px 20px;
  display: flex;
  align-items: center;
  
  .user-avatar {
    width: 60px;
    height: 60px;
    border-radius: 30px;
    background: rgba(255, 255, 255, 0.2);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-right: 15px;
    
    .avatar-icon {
      font-size: 30px;
    }
  }
  
  .user-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    
    .user-nickname {
      font-size: 18px;
      font-weight: bold;
      color: #ffffff;
      margin-bottom: 6px;
    }
    
    .user-phone {
      font-size: 13px;
      color: rgba(255, 255, 255, 0.8);
    }
  }
}

.menu-section {
  margin: 10px 15px 0;
  background: #ffffff;
  border-radius: 8px;
  overflow: hidden;
  
  .section-title {
    padding: 12px 15px 8px;
    font-size: $font-size-xs;
    color: $text-color-grey;
    font-weight: 600;
    background-color: $bg-color-grey;
  }
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 15px;
  border-bottom: 1px solid #f5f5f5;
  cursor: pointer;
  
  &:last-child {
    border-bottom: none;
  }
  
  &__left {
    display: flex;
    align-items: center;
  }
  
  &__icon {
    font-size: 20px;
    margin-right: 10px;
  }
  
  &__title {
    font-size: 15px;
    color: $text-color;
  }
  
  &__arrow {
    font-size: 16px;
    color: $text-color-grey;
  }
  
  &:hover {
    background: #f5f5f5;
  }
}

.logout-section {
  margin: 20px 15px 0;
  
  .logout-btn {
    width: 100%;
    height: 44px;
    background: #ffffff;
    color: $color-error;
    border-radius: 6px;
    font-size: 16px;
    border: 1px solid $color-error;
  }
}

.version-info {
  text-align: center;
  padding: 20px 0;
  font-size: 12px;
  color: $text-color-grey;
}
</style>

