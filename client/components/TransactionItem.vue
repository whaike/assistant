<template>
  <view class="transaction-item" @click="handleClick">
    <view class="transaction-item__left">
      <view class="transaction-item__icon">{{ categoryIcon }}</view>
      <view class="transaction-item__info">
        <text class="transaction-item__category">{{ item.category?.name || '未分类' }}</text>
        <text v-if="item.description" class="transaction-item__desc">{{ item.description }}</text>
        <text class="transaction-item__time">{{ formattedTime }}</text>
      </view>
    </view>
    <view class="transaction-item__right">
      <text class="transaction-item__amount" :class="amountClass">
        {{ amountText }}
      </text>
    </view>
  </view>
</template>

<script setup>
import { computed } from 'vue'
import { formatTime } from '@/utils/format.js'

const props = defineProps({
  item: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['click'])

// 分类图标（简单使用emoji）
const categoryIcon = computed(() => {
  const iconMap = {
    '餐饮': '🍜',
    '交通': '🚗',
    '购物': '🛒',
    '娱乐': '🎮',
    '医疗': '💊',
    '教育': '📚',
    '住房': '🏠',
    '通讯': '📱',
    '服饰': '👔',
    '其他支出': '📦',
    '工资': '💰',
    '奖金': '🎁',
    '投资': '📈',
    '其他收入': '💵'
  }
  return iconMap[props.item.category?.name] || '📝'
})

// 格式化时间
const formattedTime = computed(() => {
  return formatTime(props.item.transaction_time)
})

// 金额文本
const amountText = computed(() => {
  const amount = parseFloat(props.item.amount).toFixed(2)
  return props.item.type === 'expense' ? `-${amount}` : `+${amount}`
})

// 金额样式
const amountClass = computed(() => {
  return props.item.type === 'expense' ? 'transaction-item__amount--expense' : 'transaction-item__amount--income'
})

// 点击事件
const handleClick = () => {
  emit('click', props.item)
}
</script>

<style lang="scss" scoped>
.transaction-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 30rpx;
  background: $card-bg;
  border-radius: 12rpx;
  margin-bottom: 16rpx;
  
  &__left {
    display: flex;
    align-items: center;
    flex: 1;
  }
  
  &__icon {
    font-size: 44rpx;
    margin-right: 20rpx;
  }
  
  &__info {
    display: flex;
    flex-direction: column;
    flex: 1;
  }
  
  &__category {
    font-size: 30rpx;
    color: $uni-text-color;
    font-weight: 500;
    margin-bottom: 8rpx;
  }
  
  &__desc {
    font-size: 24rpx;
    color: $uni-text-color-grey;
    margin-bottom: 6rpx;
  }
  
  &__time {
    font-size: 22rpx;
    color: $uni-text-color-grey;
  }
  
  &__right {
    margin-left: 20rpx;
  }
  
  &__amount {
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
</style>

