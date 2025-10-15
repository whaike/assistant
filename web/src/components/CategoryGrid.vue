<template>
  <div class="category-grid">
    <div
      v-for="category in categories"
      :key="category.id"
      class="category-item"
      :class="{ 'category-item--selected': selected === category.id }"
      @click="handleSelect(category)"
    >
      <div class="category-item__icon">{{ getCategoryIcon(category.name) }}</div>
      <span class="category-item__name">{{ category.name }}</span>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  categories: {
    type: Array,
    default: () => []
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

const getCategoryIcon = (name) => {
  const iconMap = {
    '餐饮': '🍜', '交通': '🚗', '购物': '🛒', '娱乐': '🎮',
    '医疗': '💊', '教育': '📚', '住房': '🏠', '通讯': '📱',
    '服饰': '👔', '其他支出': '📦',
    '工资': '💰', '奖金': '🎁', '投资': '📈', '其他收入': '💵'
  }
  return iconMap[name] || '📝'
}

const handleSelect = (category) => {
  console.log('CategoryGrid: 点击分类', category)
  emit('select', category)
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.category-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
  padding: 10px 0;
}

.category-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 12px 8px;
  background: $card-bg;
  border-radius: 6px;
  border: 1px solid transparent;
  cursor: pointer;
  transition: all 0.3s;
  
  &__icon {
    font-size: 24px;
    margin-bottom: 6px;
  }
  
  &__name {
    font-size: 12px;
    color: $text-color;
    text-align: center;
  }
  
  &--selected {
    border-color: $color-primary;
    background: rgba($color-primary, 0.05);
    
    .category-item__name {
      color: $color-primary;
      font-weight: bold;
    }
  }
  
  &:hover {
    transform: translateY(-2px);
    box-shadow: $shadow-sm;
  }
  
  &:active {
    opacity: 0.7;
    transform: scale(0.95);
  }
}
</style>

