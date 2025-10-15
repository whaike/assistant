<template>
  <view class="category-grid">
    <view
      v-for="category in categories"
      :key="category.id"
      class="category-item"
      :class="{ 'category-item--selected': selected === category.id }"
      @click="handleSelect(category)"
    >
      <view class="category-item__icon">{{ getCategoryIcon(category.name) }}</view>
      <text class="category-item__name">{{ category.name }}</text>
    </view>
  </view>
</template>

<script setup>
const props = defineProps({
  categories: {
    type: Array,
    required: true
  },
  selected: {
    type: Number,
    default: null
  },
  type: {
    type: String,
    default: 'expense',
    validator: (value) => ['income', 'expense'].includes(value)
  }
})

const emit = defineEmits(['select'])

// 分类图标映射
const getCategoryIcon = (name) => {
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
  return iconMap[name] || '📝'
}

// 选择分类
const handleSelect = (category) => {
  emit('select', category)
}
</script>

<style lang="scss" scoped>
.category-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20rpx;
  padding: 20rpx 0;
}

.category-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 24rpx 16rpx;
  background: $card-bg;
  border-radius: 12rpx;
  border: 2rpx solid transparent;
  transition: all 0.3s;
  
  &__icon {
    font-size: 48rpx;
    margin-bottom: 12rpx;
  }
  
  &__name {
    font-size: 24rpx;
    color: $uni-text-color;
    text-align: center;
  }
  
  // 选中状态
  &--selected {
    border-color: $uni-color-primary;
    background: rgba($uni-color-primary, 0.05);
    
    .category-item__name {
      color: $uni-color-primary;
      font-weight: bold;
    }
  }
  
  // 点击效果
  &:active {
    opacity: 0.7;
    transform: scale(0.95);
  }
}
</style>

