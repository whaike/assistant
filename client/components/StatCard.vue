<template>
  <view class="stat-card" :class="typeClass">
    <view class="stat-card__header">
      <text class="stat-card__title">{{ title }}</text>
      <text v-if="icon" class="stat-card__icon">{{ icon }}</text>
    </view>
    <view class="stat-card__amount">
      <text class="stat-card__symbol">{{ typeSymbol }}</text>
      <text class="stat-card__value">{{ formattedAmount }}</text>
    </view>
  </view>
</template>

<script setup>
import { computed } from 'vue'
import { formatMoney } from '@/utils/format.js'

const props = defineProps({
  title: {
    type: String,
    required: true
  },
  amount: {
    type: [Number, String],
    default: 0
  },
  type: {
    type: String,
    default: 'default', // default/income/expense
    validator: (value) => ['default', 'income', 'expense'].includes(value)
  },
  icon: {
    type: String,
    default: ''
  }
})

// 格式化金额
const formattedAmount = computed(() => {
  return formatMoney(props.amount)
})

// 类型样式
const typeClass = computed(() => {
  return `stat-card--${props.type}`
})

// 类型符号
const typeSymbol = computed(() => {
  if (props.type === 'income') return '+'
  if (props.type === 'expense') return '-'
  return ''
})
</script>

<style lang="scss" scoped>
.stat-card {
  background: $card-bg;
  border-radius: 16rpx;
  padding: 30rpx;
  box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.05);
  
  &__header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 20rpx;
  }
  
  &__title {
    font-size: 28rpx;
    color: $uni-text-color-grey;
  }
  
  &__icon {
    font-size: 32rpx;
  }
  
  &__amount {
    display: flex;
    align-items: baseline;
  }
  
  &__symbol {
    font-size: 32rpx;
    font-weight: bold;
    margin-right: 8rpx;
  }
  
  &__value {
    font-size: 48rpx;
    font-weight: bold;
  }
  
  // 收入样式
  &--income {
    .stat-card__symbol,
    .stat-card__value {
      color: $uni-color-success;
    }
  }
  
  // 支出样式
  &--expense {
    .stat-card__symbol,
    .stat-card__value {
      color: $uni-color-error;
    }
  }
  
  // 默认样式
  &--default {
    .stat-card__value {
      color: $uni-text-color;
    }
  }
}
</style>

