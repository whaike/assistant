<template>
  <view class="mine-page">
    <!-- 用户信息卡片 -->
    <view class="user-card">
      <view class="user-avatar">
        <text class="avatar-icon">👤</text>
      </view>
      <view class="user-info">
        <text class="user-nickname">{{ userStore.nickname }}</text>
        <text class="user-phone">{{ userStore.phone }}</text>
      </view>
    </view>
    
    <!-- 功能列表 -->
    <view class="menu-section">
      <view class="menu-item" @click="handleAbout">
        <view class="menu-item__left">
          <text class="menu-item__icon">ℹ️</text>
          <text class="menu-item__title">关于我们</text>
        </view>
        <text class="menu-item__arrow">→</text>
      </view>
      
      <view class="menu-item" @click="handleFamilyInfo">
        <view class="menu-item__left">
          <text class="menu-item__icon">🏠</text>
          <text class="menu-item__title">家庭信息</text>
        </view>
        <text class="menu-item__arrow">→</text>
      </view>
    </view>
    
    <!-- 退出登录 -->
    <view class="logout-section">
      <button class="logout-btn" @click="handleLogout">
        退出登录
      </button>
    </view>
    
    <!-- 版本信息 -->
    <view class="version-info">
      <text>版本 1.0.0</text>
    </view>
  </view>
</template>

<script setup>
import { useUserStore } from '@/store'

const userStore = useUserStore()

// 关于我们
const handleAbout = () => {
  uni.showModal({
    title: '关于我们',
    content: '生活小助手 v1.0.0\n\n一款智能记账应用，帮助您更好地管理财务。\n\n支持AI自动分类、预算管理、数据分析等功能。',
    showCancel: false
  })
}

// 家庭信息
const handleFamilyInfo = () => {
  uni.showToast({
    title: '功能开发中',
    icon: 'none'
  })
}

// 退出登录
const handleLogout = () => {
  uni.showModal({
    title: '提示',
    content: '确定要退出登录吗？',
    success: (res) => {
      if (res.confirm) {
        userStore.logout()
      }
    }
  })
}
</script>

<style lang="scss" scoped>
.mine-page {
  min-height: 100vh;
  background: $uni-bg-color-grey;
  padding-bottom: 40rpx;
}

.user-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 60rpx 30rpx 40rpx;
  display: flex;
  align-items: center;
  
  .user-avatar {
    width: 120rpx;
    height: 120rpx;
    border-radius: 60rpx;
    background: rgba(255, 255, 255, 0.2);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-right: 30rpx;
    
    .avatar-icon {
      font-size: 60rpx;
    }
  }
  
  .user-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    
    .user-nickname {
      font-size: 36rpx;
      font-weight: bold;
      color: #ffffff;
      margin-bottom: 12rpx;
    }
    
    .user-phone {
      font-size: 26rpx;
      color: rgba(255, 255, 255, 0.8);
    }
  }
}

.menu-section {
  margin-top: 20rpx;
  background: #ffffff;
  border-radius: 16rpx;
  margin: 20rpx 30rpx 0;
  overflow: hidden;
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx 30rpx;
  border-bottom: 2rpx solid #f5f5f5;
  
  &:last-child {
    border-bottom: none;
  }
  
  &__left {
    display: flex;
    align-items: center;
  }
  
  &__icon {
    font-size: 40rpx;
    margin-right: 20rpx;
  }
  
  &__title {
    font-size: 30rpx;
    color: $uni-text-color;
  }
  
  &__arrow {
    font-size: 32rpx;
    color: $uni-text-color-grey;
  }
  
  &:active {
    background: #f5f5f5;
  }
}

.logout-section {
  margin: 40rpx 30rpx 0;
  
  .logout-btn {
    width: 100%;
    height: 88rpx;
    background: #ffffff;
    color: $uni-color-error;
    border-radius: 12rpx;
    font-size: 32rpx;
    border: 2rpx solid $uni-color-error;
    
    &::after {
      border: none;
    }
  }
}

.version-info {
  text-align: center;
  padding: 40rpx 0;
  font-size: 24rpx;
  color: $uni-text-color-grey;
}
</style>

