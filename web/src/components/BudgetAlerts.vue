<template>
  <div class="budget-alerts">
    <div class="alerts-header">
      <h3>预算预警</h3>
      <span class="alert-count" :class="{ 'has-alerts': alertList.length > 0 }">
        {{ alertList.length }}
      </span>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <span>加载中...</span>
    </div>

    <div v-else-if="error" class="error-state">
      <span class="error-icon">⚠️</span>
      <span>{{ error }}</span>
    </div>

    <div v-else-if="alertList.length === 0" class="empty-state">
      <span class="empty-icon">✅</span>
      <span>暂无预警</span>
      <p>所有预算都在正常范围内</p>
    </div>

    <div v-else class="alerts-list">
      <div
        v-for="alert in alertList"
        :key="alert.id"
        class="alert-item"
        :class="`alert-${alert.level}`"
      >
        <div class="alert-icon">
          <span v-if="alert.level === 'warning'">⚠️</span>
          <span v-else-if="alert.level === 'danger'">🚨</span>
          <span v-else>ℹ️</span>
        </div>

        <div class="alert-content">
          <div class="alert-title">
            <span class="category-name">{{ alert.category_name || '总预算' }}</span>
            <span class="alert-level" :class="`level-${alert.level}`">
              {{ getAlertLevelText(alert.level) }}
            </span>
          </div>

          <div class="alert-message">
            {{ alert.message }}
          </div>

          <div class="alert-details">
            <div class="detail-item">
              <span class="detail-label">预算金额:</span>
              <span class="detail-value">¥{{ formatAmount(alert.budget_amount) }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">已使用:</span>
              <span class="detail-value">¥{{ formatAmount(alert.used_amount) }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">剩余:</span>
              <span class="detail-value">¥{{ formatAmount(alert.remaining_amount) }}</span>
            </div>
          </div>

          <div class="alert-progress">
            <div class="progress-bar">
              <div
                class="progress-fill"
                :style="{ width: `${Math.min(alert.progress * 100, 100)}%` }"
                :class="{
                  'progress-danger': alert.progress >= 1,
                  'progress-warning': alert.progress >= alert.alert_threshold && alert.progress < 1
                }"
              ></div>
            </div>
            <span class="progress-text">{{ formatProgress(alert.progress) }}</span>
          </div>
        </div>

        <div class="alert-actions">
          <button class="btn btn-sm btn-primary" @click="$emit('view-budget', alert)">
            查看
          </button>
          <button class="btn btn-sm btn-secondary" @click="$emit('edit-budget', alert)">
            调整
          </button>
        </div>
      </div>
    </div>

    <div v-if="alertList.length > 0" class="alerts-summary">
      <div class="summary-item">
        <span class="summary-label">总预警数:</span>
        <span class="summary-value">{{ alertList.length }}</span>
      </div>
      <div class="summary-item">
        <span class="summary-label">高风险:</span>
        <span class="summary-value danger">{{ getAlertCountByLevel('danger') }}</span>
      </div>
      <div class="summary-item">
        <span class="summary-label">需注意:</span>
        <span class="summary-value warning">{{ getAlertCountByLevel('warning') }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { getBudgetAlerts } from '@/api/budget.js'
import { showToast } from '@/utils/toast.js'

const emit = defineEmits(['view-budget', 'edit-budget'])

const loading = ref(false)
const error = ref(null)
const alertList = ref([])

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

// 获取预警级别文本
const getAlertLevelText = (level) => {
  const levelMap = {
    warning: '需注意',
    danger: '高风险',
    info: '提醒'
  }
  return levelMap[level] || level
}

// 获取指定级别的预警数量
const getAlertCountByLevel = (level) => {
  return alertList.value.filter(alert => alert.level === level).length
}

// 加载预算预警数据
const loadBudgetAlerts = async () => {
  loading.value = true
  error.value = null

  try {
    const response = await getBudgetAlerts()
    alertList.value = response || []
  } catch (err) {
    console.error('加载预算预警失败:', err)
    error.value = '加载预算预警失败，请稍后重试'
    showToast('加载预算预警失败', 'error')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadBudgetAlerts()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.budget-alerts {
  .alerts-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: $spacing-medium;

    h3 {
      font-size: $font-large;
      color: $text-color;
      margin: 0;
    }

    .alert-count {
      background-color: $bg-color-grey;
      color: $text-color-grey;
      padding: 4px 12px;
      border-radius: 12px;
      font-size: $font-small;
      font-weight: 600;

      &.has-alerts {
        background-color: #e74c3c;
        color: white;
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

    p {
      margin: $spacing-small 0 0 0;
      font-size: $font-small;
    }
  }

  .alerts-list {
    display: flex;
    flex-direction: column;
    gap: $spacing-medium;
    margin-bottom: $spacing-medium;
  }

  .alert-item {
    display: flex;
    align-items: flex-start;
    gap: $spacing-medium;
    background-color: $card-bg;
    border-radius: $border-radius-base;
    padding: $spacing-medium;
    box-shadow: $shadow-sm;
    border-left: 4px solid;
    transition: all 0.2s ease;

    &.alert-warning {
      border-left-color: #f39c12;
    }

    &.alert-danger {
      border-left-color: #e74c3c;
    }

    &.alert-info {
      border-left-color: $primary-color;
    }

    &:hover {
      box-shadow: $shadow-md;
    }

    .alert-icon {
      font-size: 24px;
      flex-shrink: 0;
    }

    .alert-content {
      flex: 1;

      .alert-title {
        display: flex;
        align-items: center;
        gap: $spacing-small;
        margin-bottom: $spacing-small;

        .category-name {
          font-size: $font-medium;
          font-weight: 600;
          color: $text-color;
        }

        .alert-level {
          font-size: $font-xs;
          padding: 2px 8px;
          border-radius: $border-radius-sm;
          color: white;
          font-weight: 600;

          &.level-warning {
            background-color: #f39c12;
          }

          &.level-danger {
            background-color: #e74c3c;
          }

          &.level-info {
            background-color: $primary-color;
          }
        }
      }

      .alert-message {
        font-size: $font-small;
        color: $text-color;
        margin-bottom: $spacing-small;
        line-height: 1.5;
      }

      .alert-details {
        display: flex;
        flex-wrap: wrap;
        gap: $spacing-medium;
        margin-bottom: $spacing-small;

        .detail-item {
          display: flex;
          flex-direction: column;
          gap: 2px;

          .detail-label {
            font-size: $font-xs;
            color: $text-color-grey;
          }

          .detail-value {
            font-size: $font-small;
            font-weight: 600;
            color: $text-color;
          }
        }
      }

      .alert-progress {
        display: flex;
        align-items: center;
        gap: $spacing-small;

        .progress-bar {
          flex: 1;
          height: 6px;
          background-color: $bg-color-grey;
          border-radius: 3px;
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
          font-size: $font-xs;
          font-weight: 600;
          color: $text-color;
          min-width: 35px;
          text-align: right;
        }
      }
    }

    .alert-actions {
      display: flex;
      flex-direction: column;
      gap: $spacing-xs;
      flex-shrink: 0;

      .btn {
        padding: 4px 8px;
        border: none;
        border-radius: $border-radius-sm;
        font-size: $font-xs;
        cursor: pointer;
        transition: all 0.2s ease;
        min-width: 50px;

        &.btn-sm {
          padding: 4px 8px;
          font-size: $font-xs;
        }

        &.btn-primary {
          background-color: $primary-color;
          color: white;

          &:hover {
            background-color: darken($primary-color, 5%);
          }
        }

        &.btn-secondary {
          background-color: $bg-color-grey;
          color: $text-color;

          &:hover {
            background-color: darken($bg-color-grey, 5%);
          }
        }
      }
    }
  }

  .alerts-summary {
    display: flex;
    justify-content: space-around;
    background-color: $bg-color-grey;
    border-radius: $border-radius-base;
    padding: $spacing-medium;

    .summary-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 4px;

      .summary-label {
        font-size: $font-xs;
        color: $text-color-grey;
      }

      .summary-value {
        font-size: $font-large;
        font-weight: 600;
        color: $text-color;

        &.danger {
          color: #e74c3c;
        }

        &.warning {
          color: #f39c12;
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
