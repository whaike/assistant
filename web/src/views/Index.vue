<template>
  <div class="home-page">
    <div class="stats-section">
      <div class="stats-header">
        <span class="stats-title">本月账单</span>
        <span class="stats-date">{{ currentMonth }}</span>
      </div>
      
      <div class="stats-cards">
        <StatCard title="收入" :amount="statistics?.TotalIncome || 0" type="income" icon="📈" />
        <StatCard title="支出" :amount="statistics?.TotalExpense || 0" type="expense" icon="📉" />
        <StatCard title="结余" :amount="statistics?.Balance || 0" type="default" icon="💰" />
      </div>
    </div>
    
    <div class="quick-actions">
      <div class="quick-btn quick-btn--expense" @click="goToAdd('expense')">
        <span class="quick-btn__icon">➖</span>
        <span class="quick-btn__text">记一笔</span>
      </div>
      <div class="quick-btn quick-btn--income" @click="goToAdd('income')">
        <span class="quick-btn__icon">➕</span>
        <span class="quick-btn__text">记收入</span>
      </div>
    </div>
    
    <div class="recent-section">
      <div class="section-header">
        <span class="section-title">最近交易</span>
        <span class="section-more" @click="goToBill">查看更多 →</span>
      </div>
      
      <div v-if="recentList.length > 0" class="recent-list">
        <TransactionItem
          v-for="item in recentList"
          :key="item.id"
          :item="item"
          @click="handleItemClick"
        />
      </div>
      
      <div v-else class="empty-state">
        <span class="empty-icon">📝</span>
        <span class="empty-text">还没有记账记录</span>
        <span class="empty-tip">点击上方按钮开始记账</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore, useTransactionStore } from '@/store'
import StatCard from '@/components/StatCard.vue'
import TransactionItem from '@/components/TransactionItem.vue'
import { formatMonth } from '@/utils/format.js'

const router = useRouter()
const userStore = useUserStore()
const transactionStore = useTransactionStore()

const statistics = ref(null)
const recentList = ref([])
const loading = ref(false)

const currentMonth = computed(() => formatMonth(new Date()))

const loadData = async () => {
  if (!userStore.checkLogin()) return
  
  loading.value = true
  
  try {
    // 获取当月统计数据
    const currentDate = new Date()
    const startOfMonth = new Date(currentDate.getFullYear(), currentDate.getMonth(), 1)
    const endOfMonth = new Date(currentDate.getFullYear(), currentDate.getMonth() + 1, 0)
    
    const startDate = startOfMonth.toISOString().split('T')[0] // YYYY-MM-DD
    const endDate = endOfMonth.toISOString().split('T')[0] // YYYY-MM-DD

    const [stats, listRes] = await Promise.all([
      transactionStore.fetchStatistics({ start_date: startDate, end_date: endDate }),
      transactionStore.fetchList({ page: 1, page_size: 5 }),
      transactionStore.fetchCategories()
    ])

    console.log('stats', stats)
    
    statistics.value = stats

    console.log('liststatistics.valueRes', statistics.value)

    recentList.value = listRes?.list || []
  } catch (error) {
    console.error('加载数据失败:', error)
  } finally {
    loading.value = false
  }
}

const goToAdd = (type) => {
  router.push(`/add?type=${type}`)
}

const goToBill = () => {
  router.push('/bill')
}

const handleItemClick = (item) => {
  console.log('点击交易:', item)
}

onMounted(() => {
  loadData()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.home-page {
  min-height: 100vh;
  background: $bg-color-grey;
  padding-bottom: calc(#{$tabbar-height} + 10px);
}

.stats-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px 15px 15px;
  border-radius: 0 0 16px 16px;
  
  .stats-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 15px;
    
    .stats-title {
      font-size: 18px;
      font-weight: bold;
      color: #ffffff;
    }
    
    .stats-date {
      font-size: 13px;
      color: rgba(255, 255, 255, 0.8);
    }
  }
  
  .stats-cards {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
}

.quick-actions {
  display: flex;
  gap: 10px;
  padding: 15px 15px 10px;
  
  .quick-btn {
    flex: 1;
    height: 60px;
    border-radius: 8px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    box-shadow: 0 2px 6px rgba(0, 0, 0, 0.1);
    cursor: pointer;
    transition: all 0.3s;
    
    &__icon {
      font-size: 24px;
      margin-bottom: 4px;
    }
    
    &__text {
      font-size: 14px;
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
  padding: 0 15px;
  
  .section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 0;
    
    .section-title {
      font-size: 16px;
      font-weight: bold;
      color: $text-color;
    }
    
    .section-more {
      font-size: 13px;
      color: $color-primary;
      cursor: pointer;
    }
  }
  
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 50px 0;
    
    .empty-icon {
      font-size: 60px;
      margin-bottom: 10px;
      opacity: 0.5;
    }
    
    .empty-text {
      font-size: 15px;
      color: $text-color-grey;
      margin-bottom: 6px;
    }
    
    .empty-tip {
      font-size: 13px;
      color: $text-color-grey;
    }
  }
}
</style>

