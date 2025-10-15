<template>
  <view class="bill-page">
    <!-- 筛选栏 -->
    <view class="filter-bar">
      <picker
        mode="selector"
        :range="typeOptions"
        :range-key="'label'"
        :value="typeIndex"
        @change="handleTypeChange"
      >
        <view class="filter-item">
          {{ typeOptions[typeIndex].label }} ▼
        </view>
      </picker>
      
      <picker
        mode="date"
        fields="month"
        :value="currentMonth"
        @change="handleMonthChange"
      >
        <view class="filter-item">
          {{ currentMonth }} ▼
        </view>
      </picker>
    </view>
    
    <!-- 统计摘要 -->
    <view class="summary-bar">
      <view class="summary-item">
        <text class="summary-label">收入</text>
        <text class="summary-value summary-value--income">
          +{{ formatMoney(monthStatistics?.total_income || 0) }}
        </text>
      </view>
      <view class="summary-divider"></view>
      <view class="summary-item">
        <text class="summary-label">支出</text>
        <text class="summary-value summary-value--expense">
          -{{ formatMoney(monthStatistics?.total_expense || 0) }}
        </text>
      </view>
    </view>
    
    <!-- 账单列表 -->
    <scroll-view
      class="bill-list"
      scroll-y
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
      @scrolltolower="onLoadMore"
    >
      <view v-if="groupedList.length > 0">
        <view v-for="group in groupedList" :key="group.date" class="date-group">
          <view class="date-header">
            <text class="date-text">{{ group.dateLabel }}</text>
            <text class="date-total">支出 {{ formatMoney(group.dayTotal) }}</text>
          </view>
          
          <TransactionItem
            v-for="item in group.items"
            :key="item.id"
            :item="item"
            @click="handleItemClick"
          />
        </view>
        
        <!-- 加载更多提示 -->
        <view v-if="transactionStore.hasMore" class="load-more">
          <text>{{ transactionStore.loading ? '加载中...' : '上拉加载更多' }}</text>
        </view>
        <view v-else class="load-more">
          <text>没有更多了</text>
        </view>
      </view>
      
      <!-- 空状态 -->
      <view v-else class="empty-state">
        <text class="empty-icon">📝</text>
        <text class="empty-text">暂无账单记录</text>
      </view>
    </scroll-view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTransactionStore } from '@/store'
import TransactionItem from '@/components/TransactionItem.vue'
import { formatMoney, formatRelativeDate, formatMonth } from '@/utils/format.js'

const transactionStore = useTransactionStore()

// 筛选条件
const typeOptions = [
  { label: '全部', value: '' },
  { label: '支出', value: 'expense' },
  { label: '收入', value: 'income' }
]
const typeIndex = ref(0)
const currentMonth = ref(formatMonth(new Date()))

// 月度统计
const monthStatistics = ref(null)

// 刷新状态
const refreshing = ref(false)

// 类型筛选
const currentType = computed(() => {
  return typeOptions[typeIndex.value].value
})

// 按日期分组的列表
const groupedList = computed(() => {
  const groups = {}
  
  transactionStore.list.forEach(item => {
    const date = item.transaction_time.split('T')[0]
    if (!groups[date]) {
      groups[date] = {
        date,
        dateLabel: formatRelativeDate(item.transaction_time),
        items: [],
        dayTotal: 0
      }
    }
    
    groups[date].items.push(item)
    
    // 计算当日支出总计
    if (item.type === 'expense') {
      groups[date].dayTotal += item.amount
    }
  })
  
  // 转换为数组并排序
  return Object.values(groups).sort((a, b) => {
    return new Date(b.date) - new Date(a.date)
  })
})

// 加载数据
const loadData = async () => {
  try {
    // 构建查询参数
    const params = {
      page: 1,
      page_size: 20
    }
    
    if (currentType.value) {
      params.type = currentType.value
    }
    
    // 加载交易列表
    await transactionStore.fetchList(params)
    
    // 加载月度统计
    const year = currentMonth.value.split('-')[0]
    const month = currentMonth.value.split('-')[1]
    monthStatistics.value = await transactionStore.fetchStatistics({
      start_date: `${year}-${month}-01`,
      end_date: `${year}-${month}-31`
    })
  } catch (error) {
    console.error('加载数据失败:', error)
  }
}

// 类型变化
const handleTypeChange = (e) => {
  typeIndex.value = e.detail.value
  loadData()
}

// 月份变化
const handleMonthChange = (e) => {
  currentMonth.value = e.detail.value
  loadData()
}

// 下拉刷新
const onRefresh = async () => {
  refreshing.value = true
  await loadData()
  refreshing.value = false
}

// 加载更多
const onLoadMore = () => {
  if (!transactionStore.loading && transactionStore.hasMore) {
    const params = {}
    if (currentType.value) {
      params.type = currentType.value
    }
    transactionStore.loadMore(params)
  }
}

// 点击交易项
const handleItemClick = (item) => {
  // 可以跳转到详情页或显示操作菜单
  uni.showActionSheet({
    itemList: ['删除'],
    success: (res) => {
      if (res.tapIndex === 0) {
        // 删除
        uni.showModal({
          title: '提示',
          content: '确定要删除这条记录吗？',
          success: async (modalRes) => {
            if (modalRes.confirm) {
              try {
                await transactionStore.deleteTransaction(item.id)
                uni.showToast({
                  title: '删除成功',
                  icon: 'success'
                })
                // 重新加载统计数据
                loadData()
              } catch (error) {
                console.error('删除失败:', error)
              }
            }
          }
        })
      }
    }
  })
}

// 页面加载
onMounted(() => {
  loadData()
})
</script>

<style lang="scss" scoped>
.bill-page {
  min-height: 100vh;
  background: $uni-bg-color-grey;
  display: flex;
  flex-direction: column;
}

.filter-bar {
  background: #ffffff;
  padding: 24rpx 30rpx;
  display: flex;
  gap: 20rpx;
  
  .filter-item {
    flex: 1;
    height: 64rpx;
    line-height: 64rpx;
    text-align: center;
    background: #f5f5f5;
    border-radius: 8rpx;
    font-size: 28rpx;
    color: $uni-text-color;
  }
}

.summary-bar {
  background: #ffffff;
  padding: 24rpx 30rpx;
  display: flex;
  align-items: center;
  margin-bottom: 20rpx;
  
  .summary-item {
    flex: 1;
    text-align: center;
    
    .summary-label {
      display: block;
      font-size: 24rpx;
      color: $uni-text-color-grey;
      margin-bottom: 12rpx;
    }
    
    .summary-value {
      display: block;
      font-size: 36rpx;
      font-weight: bold;
      
      &--income {
        color: $uni-color-success;
      }
      
      &--expense {
        color: $uni-color-error;
      }
    }
  }
  
  .summary-divider {
    width: 2rpx;
    height: 60rpx;
    background: #e5e5e5;
  }
}

.bill-list {
  flex: 1;
  padding: 0 30rpx 20rpx;
}

.date-group {
  margin-bottom: 30rpx;
  
  .date-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20rpx 0 16rpx;
    
    .date-text {
      font-size: 28rpx;
      font-weight: bold;
      color: $uni-text-color;
    }
    
    .date-total {
      font-size: 24rpx;
      color: $uni-text-color-grey;
    }
  }
}

.load-more {
  text-align: center;
  padding: 30rpx 0;
  font-size: 26rpx;
  color: $uni-text-color-grey;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 200rpx 0;
  
  .empty-icon {
    font-size: 120rpx;
    margin-bottom: 20rpx;
    opacity: 0.5;
  }
  
  .empty-text {
    font-size: 30rpx;
    color: $uni-text-color-grey;
  }
}
</style>

