<template>
  <div class="stat-card" :class="typeClass">
    <div class="stat-card__header">
      <span class="stat-card__title">{{ title }}</span>
      <span v-if="icon" class="stat-card__icon">{{ icon }}</span>
    </div>
    <div class="stat-card__amount">
      <span class="stat-card__symbol">{{ typeSymbol }}</span>
      <span class="stat-card__value">{{ formattedAmount }}</span>
    </div>
  </div>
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
    default: 'default',
    validator: (value) => ['default', 'income', 'expense'].includes(value)
  },
  icon: {
    type: String,
    default: ''
  }
})

const formattedAmount = computed(() => formatMoney(props.amount))
const typeClass = computed(() => `stat-card--${props.type}`)
const typeSymbol = computed(() => {
  if (props.type === 'income') return '+'
  if (props.type === 'expense') return '-'
  return ''
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.stat-card {
  background: $card-bg;
  border-radius: 8px;
  padding: 15px;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.05);
  
  &__header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
  }
  
  &__title {
    font-size: 14px;
    color: $text-color-grey;
  }
  
  &__icon {
    font-size: 16px;
  }
  
  &__amount {
    display: flex;
    align-items: baseline;
  }
  
  &__symbol {
    font-size: 16px;
    font-weight: bold;
    margin-right: 4px;
  }
  
  &__value {
    font-size: 24px;
    font-weight: bold;
  }
  
  &--income {
    .stat-card__symbol,
    .stat-card__value {
      color: $color-success;
    }
  }
  
  &--expense {
    .stat-card__symbol,
    .stat-card__value {
      color: $color-error;
    }
  }
  
  &--default {
    .stat-card__value {
      color: $text-color;
    }
  }
}
</style>

