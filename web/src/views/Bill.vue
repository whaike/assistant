<template>
  <div class="bill-page">
    <div class="filter-bar">
      <select class="filter-select" v-model="currentType" @change="loadData">
        <option value="">全部</option>
        <option value="expense">支出</option>
        <option value="income">收入</option>
      </select>
      
      <input
        class="filter-select"
        type="month"
        v-model="currentMonth"
        @change="loadData"
      />
    </div>
    
    <div class="summary-bar">
      <div class="summary-item">
        <span class="summary-label">收入</span>
        <span class="summary-value summary-value--income">
          +{{ formatMoney(monthStatistics?.total_income || 0) }}
        </span>
      </div>
      <div class="summary-divider"></div>
      <div class="summary-item">
        <span class="summary-label">支出</span>
        <span class="summary-value summary-value--expense">
          -{{ formatMoney(monthStatistics?.total_expense || 0) }}
        </span>
      </div>
    </div>
    
    <div class="bill-list" @scroll="handleScroll" ref="listRef">
      <div v-if="groupedList.length > 0">
        <div v-for="group in groupedList" :key="group.date" class="date-group">
          <div class="date-header">
            <span class="date-text">{{ group.dateLabel }}</span>
            <span class="date-total">支出 {{ formatMoney(group.dayTotal) }}</span>
          </div>
          
          <TransactionItem
            v-for="item in group.items"
            :key="item.id"
            :item="item"
            @click="handleItemClick"
          />
        </div>
        
        <div v-if="transactionStore.hasMore" class="load-more">
          <span>{{ transactionStore.loading ? '加载中...' : '上拉加载更多' }}</span>
        </div>
        <div v-else class="load-more">
          <span>没有更多了</span>
        </div>
      </div>
      
      <div v-else class="empty-state">
        <span class="empty-icon">📝</span>
        <span class="empty-text">暂无账单记录</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTransactionStore } from '@/store'
import TransactionItem from '@/components/TransactionItem.vue'
import { formatMoney, formatRelativeDate, formatMonth } from '@/utils/format.js'
import { showToast } from '@/utils/toast.js'

const transactionStore = useTransactionStore()

const currentType = ref('')
const currentMonth = ref(formatMonth(new Date()))
const monthStatistics = ref(null)
const listRef = ref(null)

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
    
    if (item.type === 'expense') {
      groups[date].dayTotal += item.amount
    }
  })
  
  return Object.values(groups).sort((a, b) => {
    return new Date(b.date) - new Date(a.date)
  })
})

const loadData = async () => {
  try {
    const params = {
      page: 1,
      page_size: 20
    }
    
    if (currentType.value) {
      params.type = currentType.value
    }
    
    await transactionStore.fetchList(params)
    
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

const handleScroll = (e) => {
  const { scrollTop, scrollHeight, clientHeight } = e.target
  if (scrollHeight - scrollTop - clientHeight < 50) {
    if (!transactionStore.loading && transactionStore.hasMore) {
      const params = {}
      if (currentType.value) {
        params.type = currentType.value
      }
      transactionStore.loadMore(params)
    }
  }
}

const handleItemClick = (item) => {
  if (confirm('确定要删除这条记录吗？')) {
    transactionStore.deleteTransaction(item.id).then(() => {
      showToast('删除成功', 'success')
      loadData()
    }).catch(error => {
      console.error('删除失败:', error)
    })
  }
}

onMounted(() => {
  loadData()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.bill-page {
  min-height: 100vh;
  background: $bg-color-grey;
  display: flex;
  flex-direction: column;
  padding-bottom: calc(#{$tabbar-height} + 10px);
}

.filter-bar {
  background: #ffffff;
  padding: 12px 15px;
  display: flex;
  gap: 10px;
  
  .filter-select {
    flex: 1;
    height: 32px;
    line-height: 32px;
    text-align: center;
    background: #f5f5f5;
    border-radius: 4px;
    font-size: 14px;
    color: $text-color;
    border: none;
  }
}

.summary-bar {
  background: #ffffff;
  padding: 12px 15px;
  display: flex;
  align-items: center;
  margin-bottom: 10px;
  
  .summary-item {
    flex: 1;
    text-align: center;
    
    .summary-label {
      display: block;
      font-size: 12px;
      color: $text-color-grey;
      margin-bottom: 6px;
    }
    
    .summary-value {
      display: block;
      font-size: 18px;
      font-weight: bold;
      
      &--income {
        color: $color-success;
      }
      
      &--expense {
        color: $color-error;
      }
    }
  }
  
  .summary-divider {
    width: 1px;
    height: 30px;
    background: #e5e5e5;
  }
}

.bill-list {
  flex: 1;
  padding: 0 15px 10px;
  overflow-y: auto;
}

.date-group {
  margin-bottom: 15px;
  
  .date-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 0 8px;
    
    .date-text {
      font-size: 14px;
      font-weight: bold;
      color: $text-color;
    }
    
    .date-total {
      font-size: 12px;
      color: $text-color-grey;
    }
  }
}

.load-more {
  text-align: center;
  padding: 15px 0;
  font-size: 13px;
  color: $text-color-grey;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 100px 0;
  
  .empty-icon {
    font-size: 60px;
    margin-bottom: 10px;
    opacity: 0.5;
  }
  
  .empty-text {
    font-size: 15px;
    color: $text-color-grey;
  }
}
</style>

