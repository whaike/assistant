<template>
  <div id="app" class="app-container">
    <router-view v-slot="{ Component }">
      <keep-alive :include="keepAliveViews">
        <component :is="Component" :key="$route.path" />
      </keep-alive>
    </router-view>
    
    <!-- 底部TabBar -->
    <TabBar v-if="showTabBar" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import TabBar from './components/TabBar.vue'

const route = useRoute()

    // 需要缓存的页面
    const keepAliveViews = ['Index', 'Bill', 'Analytics', 'Budget']
    
    // 显示TabBar的页面
    const tabBarPages = ['/index', '/bill', '/analytics', '/budget', '/mine']

const showTabBar = computed(() => {
  return tabBarPages.includes(route.path)
})
</script>

<style lang="scss">
@import './styles/variables.scss';

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body, #app {
  width: 100%;
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

.app-container {
  width: 100%;
  height: 100%;
  background: $bg-color-grey;
  display: flex;
  flex-direction: column;
}
</style>

