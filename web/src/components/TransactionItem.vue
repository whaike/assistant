<template>
  <div class="transaction-item" @click="handleClick">
    <div class="transaction-item__left">
      <div class="transaction-item__icon">{{ categoryIcon }}</div>
      <div class="transaction-item__info">
        <span class="transaction-item__category">{{ item.category_name || item.category?.name || '未分类' }}</span>
        <span v-if="item.description" class="transaction-item__desc">{{ item.description }}</span>
        <span class="transaction-item__time">{{ formattedTime }}</span>
      </div>
    </div>
    <div class="transaction-item__right">
      <span class="transaction-item__amount" :class="amountClass">
        {{ amountText }}
      </span>
    </div>
  </div>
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

const categoryIcon = computed(() => {
  const iconMap = {
    '餐饮': '🍜', '交通': '🚗', '购物': '🛒', '娱乐': '🎮',
    '医疗': '💊', '教育': '📚', '住房': '🏠', '通讯': '📱',
    '服饰': '👔', '其他支出': '📦',
    '工资': '💰', '奖金': '🎁', '投资': '📈', '其他收入': '💵'
  }
  const categoryName = props.item.category_name || props.item.category?.name
  return iconMap[categoryName] || '📝'
})

const formattedTime = computed(() => formatTime(props.item.transaction_time))

const amountText = computed(() => {
  const amount = parseFloat(props.item.amount).toFixed(2)
  return props.item.type === 'expense' ? `-${amount}` : `+${amount}`
})

const amountClass = computed(() => {
  return props.item.type === 'expense' ? 'transaction-item__amount--expense' : 'transaction-item__amount--income'
})

const handleClick = () => emit('click', props.item)
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.transaction-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 15px;
  background: $card-bg;
  border-radius: 6px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
  
  &:hover {
    background: $bg-color-grey;
  }
  
  &__left {
    display: flex;
    align-items: center;
    flex: 1;
  }
  
  &__icon {
    font-size: 22px;
    margin-right: 10px;
  }
  
  &__info {
    display: flex;
    flex-direction: column;
    flex: 1;
  }
  
  &__category {
    font-size: 15px;
    color: $text-color;
    font-weight: 500;
    margin-bottom: 4px;
  }
  
  &__desc {
    font-size: 12px;
    color: $text-color-grey;
    margin-bottom: 3px;
  }
  
  &__time {
    font-size: 11px;
    color: $text-color-grey;
  }
  
  &__right {
    margin-left: 10px;
  }
  
  &__amount {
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
</style>

