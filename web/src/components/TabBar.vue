<template>
  <div class="tab-bar">
    <div
      v-for="item in tabList"
      :key="item.path"
      class="tab-item"
      :class="{ 'tab-item--active': currentPath === item.path }"
      @click="handleTabClick(item.path)"
    >
      <span class="tab-item__icon">{{ item.icon }}</span>
      <span class="tab-item__text">{{ item.text }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()

    // Tab列表
    const tabList = [
      { path: '/index', text: '首页', icon: '🏠' },
      { path: '/bill', text: '账单', icon: '📋' },
      { path: '/analytics', text: '分析', icon: '📊' },
      { path: '/budget', text: '预算', icon: '💰' },
      { path: '/mine', text: '我的', icon: '👤' }
    ]

// 当前路径
const currentPath = computed(() => route.path)

// 点击Tab
const handleTabClick = (path) => {
  if (currentPath.value !== path) {
    router.push(path)
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.tab-bar {
  display: flex;
  align-items: center;
  justify-content: space-around;
  height: $tabbar-height;
  background: $bg-color;
  border-top: 1px solid $border-color;
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 999;
  
  /* 桌面端居中 */
  @media (min-width: 768px) {
    max-width: 414px;
    margin: 0 auto;
  }
}

.tab-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s;
  
  &__icon {
    font-size: 24px;
    margin-bottom: 4px;
  }
  
  &__text {
    font-size: 12px;
    color: $text-color-grey;
  }
  
  &--active {
    .tab-item__text {
      color: $color-primary;
      font-weight: bold;
    }
  }
  
  &:active {
    opacity: 0.7;
  }
}
</style>

