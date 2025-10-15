<template>
  <div class="budget-progress">
    <div class="progress-header">
      <h3>预算进度</h3>
      <select v-model="selectedPeriod" @change="handlePeriodChange" class="period-select">
        <option value="">全部</option>
        <option value="month">月度</option>
        <option value="half_year">半年</option>
        <option value="year">年度</option>
      </select>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <span>加载中...</span>
    </div>

    <div v-else-if="error" class="error-state">
      <span class="error-icon">⚠️</span>
      <span>{{ error }}</span>
    </div>

    <div v-else-if="budgetList.length === 0" class="empty-state">
      <span class="empty-icon">📊</span>
      <span>暂无预算数据</span>
      <button class="btn btn-primary" @click="$emit('create-budget')">
        创建预算
      </button>
    </div>

    <div v-else class="progress-list">
      <div
        v-for="budget in budgetList"
        :key="budget.id"
        class="budget-item"
        :class="{ 'budget-over': budget.progress >= 1, 'budget-warning': budget.progress >= budget.alert_threshold }"
      >
        <div class="budget-info">
          <div class="budget-category">
            <span class="category-name">{{ budget.category_name || '总预算' }}</span>
            <span class="period-badge" :class="`period-${budget.period_type}`">
              {{ getPeriodText(budget.period_type) }}
            </span>
          </div>
          <div class="budget-amounts">
            <span class="used-amount">¥{{ formatAmount(budget.used_amount) }}</span>
            <span class="total-amount">/ ¥{{ formatAmount(budget.amount) }}</span>
          </div>
        </div>

        <div class="progress-bar-container">
          <div class="progress-bar">
            <div
              class="progress-fill"
              :style="{ width: `${Math.min(budget.progress * 100, 100)}%` }"
              :class="{
                'progress-danger': budget.progress >= 1,
                'progress-warning': budget.progress >= budget.alert_threshold && budget.progress < 1
              }"
            ></div>
          </div>
          <span class="progress-text">{{ formatProgress(budget.progress) }}</span>
        </div>

        <div class="budget-actions">
          <button class="btn btn-sm btn-secondary" @click="$emit('edit-budget', budget)">
            编辑
          </button>
          <button class="btn btn-sm btn-danger" @click="$emit('delete-budget', budget)">
            删除
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { getBudgetProgress } from '@/api/budget.js'
import { showToast } from '@/utils/toast.js'

const props = defineProps({
  periodType: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['period-change', 'create-budget', 'edit-budget', 'delete-budget'])

const loading = ref(false)
const error = ref(null)
const budgetList = ref([])
const selectedPeriod = ref(props.periodType)

// 格式化金额
const formatAmount = (amount) => {
  if (!amount) return '0.00'
  return parseFloat(amount).toFixed(2)
}

// 格式化进度
const formatProgress = (progress) => {
  if (!progress) return '0%'
  return `${Math.min(progress * 100, 100).toFixed(1)}%`
}

// 获取周期文本
const getPeriodText = (periodType) => {
  const periodMap = {
    month: '月度',
    half_year: '半年',
    year: '年度'
  }
  return periodMap[periodType] || periodType
}

// 加载预算进度数据
const loadBudgetProgress = async () => {
  loading.value = true
  error.value = null

  try {
    const response = await getBudgetProgress()
    budgetList.value = response || []
  } catch (err) {
    console.error('加载预算进度失败:', err)
    error.value = '加载预算进度失败，请稍后重试'
    showToast('加载预算进度失败', 'error')
  } finally {
    loading.value = false
  }
}

// 处理周期变化
const handlePeriodChange = () => {
  emit('period-change', selectedPeriod.value)
  // 可以在这里添加筛选逻辑
  loadBudgetProgress()
}

onMounted(() => {
  loadBudgetProgress()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.budget-progress {
  .progress-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: $spacing-medium;

    h3 {
      font-size: $font-large;
      color: $text-color;
      margin: 0;
    }

    .period-select {
      padding: $spacing-small $spacing-medium;
      border: 1px solid $border-color;
      border-radius: $border-radius-sm;
      background-color: $bg-color;
      color: $text-color;
      font-size: $font-small;
      cursor: pointer;

      &:focus {
        outline: none;
        border-color: $primary-color;
      }
    }
  }

  .loading-state,
  .error-state,
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: $spacing-large;
    text-align: center;
    color: $text-color-grey;

    .loading-spinner {
      width: 32px;
      height: 32px;
      border: 3px solid $border-color;
      border-top: 3px solid $primary-color;
      border-radius: 50%;
      animation: spin 1s linear infinite;
      margin-bottom: $spacing-small;
    }

    .error-icon,
    .empty-icon {
      font-size: 48px;
      margin-bottom: $spacing-small;
    }

    .btn {
      margin-top: $spacing-medium;
      padding: $spacing-small $spacing-medium;
      background-color: $primary-color;
      color: white;
      border: none;
      border-radius: $border-radius-sm;
      font-size: $font-small;
      cursor: pointer;
      transition: background-color 0.2s ease;

      &:hover {
        background-color: darken($primary-color, 5%);
      }
    }
  }

  .progress-list {
    display: flex;
    flex-direction: column;
    gap: $spacing-medium;
  }

  .budget-item {
    background-color: $card-bg;
    border-radius: $border-radius-base;
    padding: $spacing-medium;
    box-shadow: $shadow-sm;
    border-left: 4px solid $primary-color;
    transition: all 0.2s ease;

    &:hover {
      box-shadow: $shadow-md;
    }

    &.budget-warning {
      border-left-color: #f39c12;
    }

    &.budget-over {
      border-left-color: #e74c3c;
    }

    .budget-info {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: $spacing-small;

      .budget-category {
        display: flex;
        flex-direction: column;
        gap: $spacing-xs;

        .category-name {
          font-size: $font-medium;
          font-weight: 600;
          color: $text-color;
        }

        .period-badge {
          font-size: $font-xs;
          padding: 2px 8px;
          border-radius: $border-radius-sm;
          color: white;
          width: fit-content;

          &.period-month {
            background-color: #3498db;
          }

          &.period-half_year {
            background-color: #9b59b6;
          }

          &.period-year {
            background-color: #e67e22;
          }
        }
      }

      .budget-amounts {
        text-align: right;

        .used-amount {
          font-size: $font-large;
          font-weight: 600;
          color: $text-color;
        }

        .total-amount {
          font-size: $font-small;
          color: $text-color-grey;
        }
      }
    }

    .progress-bar-container {
      display: flex;
      align-items: center;
      gap: $spacing-small;
      margin-bottom: $spacing-small;

      .progress-bar {
        flex: 1;
        height: 8px;
        background-color: $bg-color-grey;
        border-radius: 4px;
        overflow: hidden;

        .progress-fill {
          height: 100%;
          background-color: $primary-color;
          transition: width 0.3s ease;

          &.progress-warning {
            background-color: #f39c12;
          }

          &.progress-danger {
            background-color: #e74c3c;
          }
        }
      }

      .progress-text {
        font-size: $font-small;
        font-weight: 600;
        color: $text-color;
        min-width: 40px;
        text-align: right;
      }
    }

    .budget-actions {
      display: flex;
      gap: $spacing-small;
      justify-content: flex-end;

      .btn {
        padding: 4px 12px;
        border: none;
        border-radius: $border-radius-sm;
        font-size: $font-xs;
        cursor: pointer;
        transition: all 0.2s ease;

        &.btn-sm {
          padding: 4px 8px;
          font-size: $font-xs;
        }

        &.btn-secondary {
          background-color: $bg-color-grey;
          color: $text-color;

          &:hover {
            background-color: darken($bg-color-grey, 5%);
          }
        }

        &.btn-danger {
          background-color: #e74c3c;
          color: white;

          &:hover {
            background-color: darken(#e74c3c, 5%);
          }
        }
      }
    }
  }
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}
</style>
