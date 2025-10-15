<template>
  <view class="add-page">
    <!-- 顶部类型切换 -->
    <view class="type-tabs">
      <view
        class="type-tab"
        :class="{ 'type-tab--active': transactionType === 'expense' }"
        @click="switchType('expense')"
      >
        <text>支出</text>
      </view>
      <view
        class="type-tab"
        :class="{ 'type-tab--active': transactionType === 'income' }"
        @click="switchType('income')"
      >
        <text>收入</text>
      </view>
    </view>
    
    <!-- 金额显示 -->
    <view class="amount-display">
      <text class="amount-symbol">¥</text>
      <text class="amount-value">{{ displayAmount }}</text>
    </view>
    
    <!-- 分类选择 -->
    <view class="category-section">
      <view class="section-title">选择分类</view>
      <CategoryGrid
        :categories="currentCategories"
        :selected="selectedCategory"
        :type="transactionType"
        @select="handleCategorySelect"
      />
    </view>
    
    <!-- 备注输入 -->
    <view class="form-section">
      <view class="form-item">
        <text class="form-label">备注</text>
        <input
          class="form-input"
          type="text"
          v-model="formData.description"
          placeholder="添加备注（可选）"
          maxlength="50"
        />
      </view>
      
      <view class="form-item">
        <text class="form-label">时间</text>
        <picker
          mode="date"
          :value="formData.date"
          @change="handleDateChange"
        >
          <view class="form-input form-input--picker">
            {{ formData.date }} {{ formData.time }}
          </view>
        </picker>
      </view>
    </view>
    
    <!-- 数字键盘 -->
    <view class="keyboard">
      <view class="keyboard-row" v-for="(row, rowIndex) in keyboard" :key="rowIndex">
        <view
          v-for="key in row"
          :key="key.value"
          class="keyboard-key"
          :class="key.class"
          @click="handleKeyPress(key.value)"
        >
          <text>{{ key.label }}</text>
        </view>
      </view>
    </view>
    
    <!-- 提交按钮 -->
    <view class="submit-section">
      <button class="submit-btn" :loading="loading" @click="handleSubmit">
        提交记账
      </button>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTransactionStore } from '@/store'
import CategoryGrid from '@/components/CategoryGrid.vue'
import { validateAmount } from '@/utils/validate.js'
import { formatDate, formatTime } from '@/utils/format.js'

const transactionStore = useTransactionStore()

// 交易类型（从路由参数获取）
const transactionType = ref('expense')

// 金额输入
const amount = ref('0')

// 选中的分类
const selectedCategory = ref(null)

// 表单数据
const formData = ref({
  description: '',
  date: formatDate(new Date()),
  time: formatTime(new Date())
})

// 加载状态
const loading = ref(false)

// 数字键盘布局
const keyboard = [
  [
    { label: '1', value: '1' },
    { label: '2', value: '2' },
    { label: '3', value: '3' },
    { label: '删除', value: 'delete', class: 'keyboard-key--function' }
  ],
  [
    { label: '4', value: '4' },
    { label: '5', value: '5' },
    { label: '6', value: '6' },
    { label: '清空', value: 'clear', class: 'keyboard-key--function' }
  ],
  [
    { label: '7', value: '7' },
    { label: '8', value: '8' },
    { label: '9', value: '9' },
    { label: '.', value: '.' }
  ],
  [
    { label: '00', value: '00' },
    { label: '0', value: '0' },
    { label: '确定', value: 'confirm', class: 'keyboard-key--confirm' }
  ]
]

// 当前分类列表
const currentCategories = computed(() => {
  return transactionType.value === 'expense' 
    ? transactionStore.expenseCategories 
    : transactionStore.incomeCategories
})

// 显示金额
const displayAmount = computed(() => {
  return amount.value === '0' ? '0.00' : amount.value
})

// 切换交易类型
const switchType = (type) => {
  transactionType.value = type
  selectedCategory.value = null  // 清空选中分类
}

// 处理键盘输入
const handleKeyPress = (key) => {
  if (key === 'delete') {
    // 删除最后一位
    amount.value = amount.value.slice(0, -1) || '0'
  } else if (key === 'clear') {
    // 清空
    amount.value = '0'
  } else if (key === 'confirm') {
    // 确认（聚焦到备注输入）
    return
  } else if (key === '.') {
    // 添加小数点
    if (!amount.value.includes('.')) {
      amount.value += '.'
    }
  } else {
    // 数字输入
    if (amount.value === '0') {
      amount.value = key
    } else {
      // 限制小数点后两位
      if (amount.value.includes('.')) {
        const parts = amount.value.split('.')
        if (parts[1].length >= 2) return
      }
      amount.value += key
    }
  }
}

// 选择分类
const handleCategorySelect = (category) => {
  selectedCategory.value = category.id
}

// 日期变化
const handleDateChange = (e) => {
  formData.value.date = e.detail.value
}

// 表单验证
const validate = () => {
  if (!validateAmount(amount.value)) {
    uni.showToast({
      title: '请输入正确的金额',
      icon: 'none'
    })
    return false
  }
  
  if (!selectedCategory.value) {
    uni.showToast({
      title: '请选择分类',
      icon: 'none'
    })
    return false
  }
  
  return true
}

// 提交记账
const handleSubmit = async () => {
  if (!validate()) return
  
  loading.value = true
  
  try {
    const data = {
      type: transactionType.value,
      amount: parseFloat(amount.value),
      category_id: selectedCategory.value,
      description: formData.value.description || '',
      transaction_time: `${formData.value.date}T${formData.value.time}:00+08:00`
    }
    
    await transactionStore.createTransaction(data)
    
    uni.showToast({
      title: '记账成功，AI正在分类中...',
      icon: 'success',
      duration: 2000
    })
    
    // 返回首页
    setTimeout(() => {
      uni.switchTab({
        url: '/pages/index/index'
      })
    }, 2000)
  } catch (error) {
    console.error('提交失败:', error)
  } finally {
    loading.value = false
  }
}

// 页面加载
onMounted(() => {
  // 获取路由参数
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1]
  const options = currentPage.options || {}
  
  if (options.type) {
    transactionType.value = options.type
  }
  
  // 如果分类列表为空，加载分类
  if (transactionStore.categories.length === 0) {
    transactionStore.fetchCategories()
  }
})
</script>

<style lang="scss" scoped>
.add-page {
  min-height: 100vh;
  background: $uni-bg-color-grey;
  display: flex;
  flex-direction: column;
}

.type-tabs {
  display: flex;
  background: #ffffff;
  padding: 20rpx 30rpx;
  
  .type-tab {
    flex: 1;
    text-align: center;
    padding: 20rpx 0;
    font-size: 32rpx;
    color: #999999;
    border-radius: 12rpx;
    transition: all 0.3s;
    
    &--active {
      color: #ffffff;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      font-weight: bold;
    }
  }
}

.amount-display {
  background: #ffffff;
  padding: 60rpx 30rpx;
  text-align: center;
  border-bottom: 2rpx solid #f5f5f5;
  
  .amount-symbol {
    font-size: 48rpx;
    color: $uni-text-color-grey;
    margin-right: 10rpx;
  }
  
  .amount-value {
    font-size: 80rpx;
    font-weight: bold;
    color: $uni-text-color;
  }
}

.category-section {
  background: #ffffff;
  padding: 30rpx;
  margin-top: 20rpx;
  
  .section-title {
    font-size: 28rpx;
    color: $uni-text-color;
    margin-bottom: 20rpx;
  }
}

.form-section {
  background: #ffffff;
  padding: 30rpx;
  margin-top: 20rpx;
  
  .form-item {
    display: flex;
    align-items: center;
    padding: 24rpx 0;
    border-bottom: 2rpx solid #f5f5f5;
    
    &:last-child {
      border-bottom: none;
    }
    
    .form-label {
      font-size: 28rpx;
      color: $uni-text-color;
      width: 120rpx;
    }
    
    .form-input {
      flex: 1;
      font-size: 28rpx;
      color: $uni-text-color;
      
      &--picker {
        color: $uni-text-color-grey;
      }
    }
  }
}

.keyboard {
  background: #ffffff;
  padding: 20rpx;
  margin-top: auto;
  
  .keyboard-row {
    display: flex;
    gap: 12rpx;
    margin-bottom: 12rpx;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
  
  .keyboard-key {
    flex: 1;
    height: 90rpx;
    background: #f5f5f5;
    border-radius: 8rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 32rpx;
    color: $uni-text-color;
    transition: all 0.2s;
    
    &:active {
      opacity: 0.7;
      transform: scale(0.95);
    }
    
    &--function {
      background: #e5e5e5;
      font-size: 26rpx;
    }
    
    &--confirm {
      flex: 2;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: #ffffff;
      font-weight: bold;
    }
  }
}

.submit-section {
  background: #ffffff;
  padding: 20rpx 30rpx 40rpx;
  
  .submit-btn {
    width: 100%;
    height: 88rpx;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: #ffffff;
    border-radius: 12rpx;
    font-size: 32rpx;
    font-weight: bold;
    border: none;
    
    &::after {
      border: none;
    }
  }
}
</style>

