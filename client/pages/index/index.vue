<template>
  <view class="home-page">
    <!-- 顶部统计卡片 -->
    <view class="stats-section">
      <view class="stats-header">
        <text class="stats-title">本月账单</text>
        <text class="stats-date">{{ currentMonth }}</text>
      </view>
      
      <view class="stats-cards">
        <StatCard
          title="收入"
          :amount="statistics?.total_income || 0"
          type="income"
          icon="📈"
        />
        <StatCard
          title="支出"
          :amount="statistics?.total_expense || 0"
          type="expense"
          icon="📉"
        />
        <StatCard
          title="结余"
          :amount="statistics?.balance || 0"
          type="default"
          icon="💰"
        />
      </view>
    </view>
    
    <!-- 快捷记账按钮 -->
    <view class="quick-actions">
      <view class="quick-btn quick-btn--expense" @click="goToAdd('expense')">
        <text class="quick-btn__icon">➖</text>
        <text class="quick-btn__text">记一笔</text>
      </view>
      <view class="quick-btn quick-btn--income" @click="goToAdd('income')">
        <text class="quick-btn__icon">➕</text>
        <text class="quick-btn__text">记收入</text>
      </view>
    </view>
    
    <!-- 最近交易 -->
    <view class="recent-section">
      <view class="section-header">
        <text class="section-title">最近交易</text>
        <text class="section-more" @click="goToBill">查看更多 →</text>
      </view>
      
      <view v-if="recentList.length > 0" class="recent-list">
        <TransactionItem
          v-for="item in recentList"
          :key="item.id"
          :item="item"
          @click="handleItemClick"
        />
      </view>
      
      <view v-else class="empty-state">
        <text class="empty-icon">📝</text>
        <text class="empty-text">还没有记账记录</text>
        <text class="empty-tip">点击上方按钮开始记账</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useUserStore, useTransactionStore } from '@/store'
import StatCard from '@/components/StatCard.vue'
import TransactionItem from '@/components/TransactionItem.vue'
import { formatMonth } from '@/utils/format.js'

const userStore = useUserStore()
const transactionStore = useTransactionStore()

// 数据
const statistics = ref(null)
const recentList = ref([])
const loading = ref(false)

// 当前月份
const currentMonth = computed(() => {
  return formatMonth(new Date())
})

// 加载首页数据
const loadData = async () => {
  // 检查登录状态
  if (!userStore.checkLogin()) {
    return
  }
  
  loading.value = true
  
  try {
    // 并发请求：统计数据、最近交易、分类列表
    const [stats, listRes] = await Promise.all([
      transactionStore.fetchStatistics(),
      transactionStore.fetchList({ page: 1, page_size: 5 }),
      transactionStore.fetchCategories()
    ])
    
    statistics.value = stats
    recentList.value = listRes.list || []
  } catch (error) {
    console.error('加载数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 跳转到记账页
const goToAdd = (type) => {
  uni.navigateTo({
    url: `/pages/transaction/add?type=${type}`
  })
}

// 跳转到账单页
const goToBill = () => {
  uni.switchTab({
    url: '/pages/bill/list'
  })
}

// 点击交易项
const handleItemClick = (item) => {
  // 后续可以跳转到详情页
  console.log('点击交易:', item)
}

// 页面加载
onMounted(() => {
  loadData()
})

// 下拉刷新
const onPullDownRefresh = async () => {
  await loadData()
  uni.stopPullDownRefresh()
}

// 暴露方法供页面配置使用
defineExpose({
  onPullDownRefresh
})
</script>

<style lang="scss" scoped>
.home-page {
  min-height: 100vh;
  background: $uni-bg-color-grey;
  padding-bottom: 20rpx;
}

.stats-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 40rpx 30rpx 30rpx;
  border-radius: 0 0 32rpx 32rpx;
  
  .stats-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 30rpx;
    
    .stats-title {
      font-size: 36rpx;
      font-weight: bold;
      color: #ffffff;
    }
    
    .stats-date {
      font-size: 26rpx;
      color: rgba(255, 255, 255, 0.8);
    }
  }
  
  .stats-cards {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 20rpx;
  }
}

.quick-actions {
  display: flex;
  gap: 20rpx;
  padding: 30rpx 30rpx 20rpx;
  
  .quick-btn {
    flex: 1;
    height: 120rpx;
    border-radius: 16rpx;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.1);
    transition: all 0.3s;
    
    &__icon {
      font-size: 48rpx;
      margin-bottom: 8rpx;
    }
    
    &__text {
      font-size: 28rpx;
      font-weight: bold;
    }
    
    &--expense {
      background: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
      color: #ffffff;
    }
    
    &--income {
      background: linear-gradient(135deg, #30cfd0 0%, #330867 100%);
      color: #ffffff;
    }
    
    &:active {
      opacity: 0.8;
      transform: scale(0.98);
    }
  }
}

.recent-section {
  padding: 0 30rpx;
  
  .section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20rpx 0;
    
    .section-title {
      font-size: 32rpx;
      font-weight: bold;
      color: $uni-text-color;
    }
    
    .section-more {
      font-size: 26rpx;
      color: $uni-color-primary;
    }
  }
  
  .recent-list {
    // TransactionItem组件已有margin-bottom
  }
  
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 100rpx 0;
    
    .empty-icon {
      font-size: 120rpx;
      margin-bottom: 20rpx;
      opacity: 0.5;
    }
    
    .empty-text {
      font-size: 30rpx;
      color: $uni-text-color-grey;
      margin-bottom: 12rpx;
    }
    
    .empty-tip {
      font-size: 26rpx;
      color: $uni-text-color-grey;
    }
  }
}
</style>
