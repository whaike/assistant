<template>
  <div class="add-page">
    <div v-if="pageLoading" class="page-loading">
      <span>加载中...</span>
    </div>

    <template v-else>
    <!-- 类型选择 -->
    <div class="type-tabs">
      <div
        class="type-tab"
        :class="{ 'type-tab--active': transactionType === 'expense' }"
        @click="switchType('expense')"
      >
        <span>支出</span>
      </div>
      <div
        class="type-tab"
        :class="{ 'type-tab--active': transactionType === 'income' }"
        @click="switchType('income')"
      >
        <span>收入</span>
      </div>
    </div>

    <!-- 金额显示 -->
    <div class="amount-display">
      <span class="amount-symbol">¥</span>
      <span class="amount-value">{{ displayAmount }}</span>
      <button v-if="amount !== '0'" class="amount-clear" @click="clearAmount">清空</button>
    </div>

    <!-- 输入方式选择 -->
    <div class="input-method-tabs">
      <div
        class="input-method-tab"
        :class="{ 'input-method-tab--active': inputMethod === 'description' }"
        @click="switchInputMethod('description')"
      >
        <span>📝 文字描述</span>
      </div>
      <div
        class="input-method-tab"
        :class="{ 'input-method-tab--active': inputMethod === 'voice' }"
        @click="switchInputMethod('voice')"
      >
        <span>🎤 语音输入</span>
      </div>
      <div
        class="input-method-tab"
        :class="{ 'input-method-tab--active': inputMethod === 'manual' }"
        @click="switchInputMethod('manual')"
      >
        <span>🔢 手动输入</span>
      </div>
    </div>

    <!-- 文字描述输入 -->
    <div v-if="inputMethod === 'description'" class="description-input-section">
      <div class="input-group">
        <label class="input-label">描述您的交易</label>
        <textarea
          class="description-input"
          v-model="descriptionText"
          placeholder="例如：午餐花了25元，在麦当劳"
          @input="onDescriptionChange"
          rows="3"
        ></textarea>
      </div>
      <div v-if="extractedAmount" class="extracted-info">
        <span class="extracted-amount">检测到金额：¥{{ extractedAmount }}</span>
        <button class="confirm-amount-btn" @click="confirmExtractedAmount">确认</button>
      </div>
    </div>

    <!-- 语音输入 -->
    <div v-if="inputMethod === 'voice'" class="voice-input-section">
      <div class="voice-input-group">
        <button 
          class="voice-btn" 
          :class="{ 'voice-btn--recording': isRecording }"
          @click="toggleVoiceRecording"
        >
          <span v-if="!isRecording">🎤 点击开始录音</span>
          <span v-else>⏹️ 点击停止录音</span>
        </button>
        <div v-if="voiceText" class="voice-result">
          <span class="voice-label">识别结果：</span>
          <span class="voice-text">{{ voiceText }}</span>
          <button class="confirm-voice-btn" @click="confirmVoiceText">确认</button>
        </div>
      </div>
    </div>

    <!-- 手动输入（数字键盘） -->
    <div v-if="inputMethod === 'manual'" class="manual-input-section">
      <div class="keyboard">
        <div class="keyboard-row" v-for="(row, rowIndex) in keyboard" :key="rowIndex">
          <div
            v-for="key in row"
            :key="key.value"
            class="keyboard-key"
            :class="key.class"
            @click="handleKeyPress(key.value)"
          >
            <span>{{ key.label }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 分类选择 -->
    <div class="category-section">
      <div class="section-title">
        <span>选择分类</span>
        <button 
          v-if="formData.description && !selectedCategory" 
          class="ai-classify-btn" 
          @click="getAIClassification"
          :disabled="aiClassifying"
        >
          {{ aiClassifying ? '🤖 AI分类中...' : '🤖 AI推荐分类' }}
        </button>
      </div>
      
      <!-- AI分类建议 -->
      <div v-if="aiSuggestion" class="ai-suggestion">
        <div class="ai-suggestion-header">
          <span class="ai-label">🤖 AI建议：</span>
          <span class="ai-category">{{ aiSuggestion.category_name }}</span>
          <span class="ai-confidence">(置信度: {{ Math.round(aiSuggestion.confidence * 100) }}%)</span>
        </div>
        <div class="ai-suggestion-actions">
          <button class="ai-accept-btn" @click="acceptAISuggestion">接受建议</button>
          <button class="ai-dismiss-btn" @click="dismissAISuggestion">忽略</button>
        </div>
      </div>
      
      <CategoryGrid
        :categories="currentCategories"
        :selected="selectedCategory"
        :type="transactionType"
        @select="handleCategorySelect"
      />
    </div>

    <!-- 表单信息 -->
    <div class="form-section">
      <div class="form-item">
        <span class="form-label">备注</span>
        <input
          class="form-input"
          type="text"
          v-model="formData.description"
          placeholder="添加备注（可选）"
          maxlength="50"
        />
      </div>

      <div class="form-item">
        <span class="form-label">时间</span>
        <input
          class="form-input"
          type="datetime-local"
          v-model="formData.datetime"
        />
      </div>
    </div>

    <!-- 状态显示 -->
    <div class="status-section" v-if="!canSubmit">
      <div class="status-info">
        <span v-if="!validateAmount(amount)">❌ 请输入有效金额</span>
        <span v-else-if="!selectedCategory">❌ 请选择分类</span>
        <span v-else>❌ 请完成所有必填项</span>
      </div>
    </div>

    <!-- 提交按钮 -->
    <div class="submit-section">
      <button class="submit-btn" :disabled="loading || !canSubmit" @click="handleSubmit">
        {{ loading ? '提交中...' : '提交记账' }}
      </button>
    </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTransactionStore } from '@/store'
import CategoryGrid from '@/components/CategoryGrid.vue'
import { validateAmount } from '@/utils/validate.js'
import { showToast } from '@/utils/toast.js'
import { getToken } from '@/utils/storage.js'
import { getAIClassification as getAIClassificationApi } from '@/api/transaction.js'

const router = useRouter()
const route = useRoute()
const transactionStore = useTransactionStore()

const transactionType = ref('expense')
const amount = ref('0')
const selectedCategory = ref(null)
const formData = ref({
  description: '',
  datetime: new Date().toISOString().slice(0, 16)
})
const loading = ref(false)
const pageLoading = ref(true)

// 新增的输入方式相关状态
const inputMethod = ref('description') // 默认使用文字描述
const descriptionText = ref('')
const extractedAmount = ref(null)
const voiceText = ref('')
const isRecording = ref(false)
const recognition = ref(null)

// AI分类相关状态
const aiClassifying = ref(false)
const aiSuggestion = ref(null)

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

const currentCategories = computed(() => {
  const categories = transactionType.value === 'expense' 
    ? transactionStore.expenseCategories 
    : transactionStore.incomeCategories
  return categories || []
})

const displayAmount = computed(() => {
  return amount.value === '0' ? '0.00' : amount.value
})

// 新增的computed属性
const canSubmit = computed(() => {
  const amountValid = validateAmount(amount.value)
  const categoryValid = !!selectedCategory.value
  
  console.log('canSubmit检查:', {
    amount: amount.value,
    amountValid,
    selectedCategory: selectedCategory.value,
    categoryValid,
    canSubmit: amountValid && categoryValid
  })
  
  return amountValid && categoryValid
})

const switchType = (type) => {
  transactionType.value = type
  selectedCategory.value = null
}

// 新增的方法
const switchInputMethod = (method) => {
  inputMethod.value = method
  
  // 清除其他输入方式的数据
  if (method !== 'description') {
    descriptionText.value = ''
    extractedAmount.value = null
  }
  if (method !== 'voice') {
    voiceText.value = ''
    if (isRecording.value) {
      stopRecording()
    }
    // 重置语音识别对象，避免状态问题
    recognition.value = null
  }
  if (method !== 'manual') {
    amount.value = '0'
  }
}

const clearAmount = () => {
  amount.value = '0'
}

// 文字描述相关方法
const onDescriptionChange = () => {
  // 从描述中提取金额
  const amountMatch = descriptionText.value.match(/(\d+(?:\.\d{1,2})?)\s*元/)
  if (amountMatch) {
    extractedAmount.value = parseFloat(amountMatch[1])
  } else {
    extractedAmount.value = null
  }
}

const confirmExtractedAmount = () => {
  if (extractedAmount.value) {
    amount.value = extractedAmount.value.toString()
    formData.value.description = descriptionText.value
    extractedAmount.value = null
    descriptionText.value = ''
    showToast('金额已确认', 'success')
  }
}

// 语音输入相关方法
const initSpeechRecognition = () => {
  if ('webkitSpeechRecognition' in window || 'SpeechRecognition' in window) {
    const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition
    
    // 如果已存在，先停止并重置
    if (recognition.value) {
      try {
        recognition.value.stop()
      } catch (e) {
        // 忽略错误
      }
    }
    
    recognition.value = new SpeechRecognition()
    recognition.value.lang = 'zh-CN'
    recognition.value.continuous = false
    recognition.value.interimResults = false
    
    recognition.value.onresult = (event) => {
      const transcript = event.results[0][0].transcript
      voiceText.value = transcript
      console.log('语音识别结果:', transcript)
      
      // 自动提取金额 - 支持多种格式
      const amountPatterns = [
        /(\d+(?:\.\d{1,2})?)\s*元/,           // "25元"
        /(\d+(?:\.\d{1,2})?)\s*块/,           // "25块"
        /花了(\d+(?:\.\d{1,2})?)/,           // "花了25"
        /(\d+(?:\.\d{1,2})?)\s*块钱/,         // "25块钱"
        /消费(\d+(?:\.\d{1,2})?)/,           // "消费25"
        /支付(\d+(?:\.\d{1,2})?)/,           // "支付25"
        /吃了(\d+(?:\.\d{1,2})?)/,           // "吃了25"
        /(\d+(?:\.\d{1,2})?)/,               // 纯数字
        // 中文数字支持
        /(一|二|三|四|五|六|七|八|九|十)\s*元/,  // "八元"
        /(一|二|三|四|五|六|七|八|九|十)\s*块/,  // "八块"
        /吃了(一|二|三|四|五|六|七|八|九|十)/,  // "吃了八"
        /花了(一|二|三|四|五|六|七|八|九|十)/,  // "花了八"
        /(一|二|三|四|五|六|七|八|九|十)/      // 纯中文数字
      ]
      
      for (const pattern of amountPatterns) {
        const match = transcript.match(pattern)
        if (match) {
          let amountStr = match[1] || match[0]
          
          // 转换中文数字为阿拉伯数字
          const chineseNumbers = {
            '一': 1, '二': 2, '三': 3, '四': 4, '五': 5,
            '六': 6, '七': 7, '八': 8, '九': 9, '十': 10
          }
          
          if (chineseNumbers[amountStr]) {
            extractedAmount.value = chineseNumbers[amountStr]
          } else {
            extractedAmount.value = parseFloat(amountStr)
          }
          
          console.log('提取到金额:', extractedAmount.value, '(原文:', amountStr, ')')
          break
        }
      }
    }
    
    recognition.value.onerror = (event) => {
      console.error('语音识别错误:', event.error)
      showToast('语音识别失败', 'error')
      isRecording.value = false
    }
    
    recognition.value.onend = () => {
      isRecording.value = false
    }
  } else {
    showToast('您的浏览器不支持语音识别', 'error')
  }
}

const toggleVoiceRecording = () => {
  if (!recognition.value) {
    initSpeechRecognition()
  }
  
  if (isRecording.value) {
    stopRecording()
  } else {
    startRecording()
  }
}

const startRecording = () => {
  if (!recognition.value) {
    showToast('语音识别未初始化', 'error')
    return
  }
  
  // 确保之前的录音已停止
  if (recognition.value.state === 'running' || recognition.value.state === 'starting') {
    try {
      recognition.value.stop()
    } catch (e) {
      // 忽略停止时的错误
    }
  }
  
  // 重置状态
  isRecording.value = false
  
  // 延迟启动，确保状态重置
  setTimeout(() => {
    try {
      isRecording.value = true
      recognition.value.start()
      showToast('开始录音...', 'info')
    } catch (error) {
      console.error('启动录音失败:', error)
      isRecording.value = false
      if (error.name === 'InvalidStateError') {
        showToast('语音识别忙，请稍后再试', 'error')
      } else {
        showToast('录音启动失败，请重试', 'error')
      }
    }
  }, 100)
}

const stopRecording = () => {
  if (recognition.value && isRecording.value) {
    try {
      recognition.value.stop()
      isRecording.value = false
      showToast('录音已停止', 'info')
    } catch (error) {
      console.error('停止录音失败:', error)
      isRecording.value = false
    }
  }
}

const confirmVoiceText = () => {
  if (voiceText.value) {
    formData.value.description = voiceText.value
    if (extractedAmount.value) {
      amount.value = extractedAmount.value.toString()
      console.log('语音确认 - 设置金额:', amount.value)
      showToast(`语音内容已确认，金额: ${extractedAmount.value}元`, 'success')
    } else {
      console.log('语音确认 - 未提取到金额')
      showToast('语音内容已确认，未检测到金额', 'info')
    }
    voiceText.value = ''
    extractedAmount.value = null
  }
}

// AI分类相关方法
const getAIClassification = async () => {
  if (!formData.value.description || !formData.value.description.trim()) {
    showToast('请先输入交易描述', 'warning')
    return
  }
  
  aiClassifying.value = true
  aiSuggestion.value = null
  
  try {
    const result = await getAIClassificationApi(formData.value.description, transactionType.value)
    aiSuggestion.value = result
    
    console.log('AI分类结果:', result)
    showToast(`AI建议分类: ${result.category_name}`, 'success')
  } catch (error) {
    console.error('AI分类失败:', error)
    showToast('AI分类失败，请手动选择分类', 'error')
  } finally {
    aiClassifying.value = false
  }
}

const acceptAISuggestion = () => {
  if (aiSuggestion.value) {
    const categoryName = aiSuggestion.value.category_name
    selectedCategory.value = aiSuggestion.value.category_id
    aiSuggestion.value = null
    showToast(`已选择AI建议: ${categoryName}`, 'success')
  }
}

const dismissAISuggestion = () => {
  aiSuggestion.value = null
}

const handleKeyPress = (key) => {
  if (key === 'delete') {
    amount.value = amount.value.slice(0, -1) || '0'
  } else if (key === 'clear') {
    amount.value = '0'
  } else if (key === 'confirm') {
    return
  } else if (key === '.') {
    if (!amount.value.includes('.')) {
      amount.value += '.'
    }
  } else {
    if (amount.value === '0') {
      amount.value = key
    } else {
      if (amount.value.includes('.')) {
        const parts = amount.value.split('.')
        if (parts[1].length >= 2) return
      }
      amount.value += key
    }
  }
}

const handleCategorySelect = (category) => {
  console.log('选择分类:', category)
  selectedCategory.value = category.id
  showToast(`已选择：${category.name}`, 'success')
}

const validate = () => {
  console.log('开始验证...')
  console.log('金额验证:', amount.value, '->', validateAmount(amount.value))
  console.log('分类验证:', selectedCategory.value)
  
  if (!validateAmount(amount.value)) {
    console.log('验证失败：金额无效')
    showToast('请输入正确的金额', 'error')
    return false
  }
  
  if (!selectedCategory.value) {
    console.log('验证失败：未选择分类')
    showToast('请选择分类', 'error')
    return false
  }
  
  console.log('验证通过')
  return true
}

const handleSubmit = async () => {
  console.log('开始提交记账...')
  console.log('提交前状态检查:')
  console.log('- 金额:', amount.value)
  console.log('- 分类ID:', selectedCategory.value)
  console.log('- 类型:', transactionType.value)
  console.log('- 描述:', formData.value.description)
  console.log('- 时间:', formData.value.datetime)
  
  if (!validate()) {
    console.log('验证失败，停止提交')
    return
  }
  
  loading.value = true
  console.log('开始API调用...')
  
  try {
    const data = {
      type: transactionType.value,
      amount: parseFloat(amount.value),
      category_id: selectedCategory.value,
      description: formData.value.description || '',
      transaction_time: new Date(formData.value.datetime).toISOString()
    }
    
    console.log('提交数据:', data)
    const result = await transactionStore.createTransaction(data)
    console.log('提交成功:', result)
    
    showToast('记账成功，AI正在分类中...', 'success', 2000)
    
    setTimeout(() => router.push('/index'), 2000)
  } catch (error) {
    console.error('提交失败:', error)
    showToast(error.message || '提交失败，请重试', 'error')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  console.log('AddTransaction onMounted开始')
  console.log('当前categories:', transactionStore.categories)
  console.log('categories类型:', typeof transactionStore.categories)
  console.log('categories是否为数组:', Array.isArray(transactionStore.categories))
  console.log('categories长度:', transactionStore.categories?.length || 'undefined')
  console.log('Token:', getToken())
  
  try {
    if (route.query.type) {
      transactionType.value = route.query.type
    }
    
    // 确保categories是数组且不为空
    if (!Array.isArray(transactionStore.categories) || transactionStore.categories.length === 0) {
      console.log('开始获取分类...')
      const result = await transactionStore.fetchCategories()
      console.log('分类获取成功:', result)
      console.log('获取后categories:', transactionStore.categories)
    } else {
      console.log('使用缓存的分类数据:', transactionStore.categories.length, '个')
    }
  } catch (error) {
    console.error('加载分类失败:', error)
    showToast(error.message || '加载分类失败', 'error')
  } finally {
    console.log('设置pageLoading = false')
    pageLoading.value = false
  }
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.add-page {
  min-height: 100vh;
  background: $bg-color-grey;
  display: flex;
  flex-direction: column;
}

.page-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  font-size: 14px;
  color: $text-color-grey;
}

.type-tabs {
  display: flex;
  background: #ffffff;
  padding: 10px 15px;
  
  .type-tab {
    flex: 1;
    text-align: center;
    padding: 10px 0;
    font-size: 16px;
    color: #999999;
    border-radius: 6px;
    cursor: pointer;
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
  padding: 30px 15px;
  text-align: center;
  border-bottom: 1px solid #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
  
  .amount-symbol {
    font-size: 24px;
    color: $text-color-grey;
    margin-right: 5px;
  }
  
  .amount-value {
    font-size: 40px;
    font-weight: bold;
    color: $text-color;
  }
  
  .amount-clear {
    margin-left: 15px;
    padding: 5px 10px;
    background: $danger-color;
    color: white;
    border: none;
    border-radius: 4px;
    font-size: 12px;
    cursor: pointer;
  }
}

// 输入方式选择
.input-method-tabs {
  display: flex;
  background: white;
  margin-bottom: 10px;
  
  .input-method-tab {
    flex: 1;
    padding: 12px 8px;
    text-align: center;
    font-size: 14px;
    color: $text-color-grey;
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.3s;
    margin: 0 5px;
    
    &--active {
      color: $primary-color;
      background: rgba($primary-color, 0.1);
      font-weight: bold;
    }
  }
}

// 文字描述输入
.description-input-section {
  background: white;
  padding: 20px;
  margin-bottom: 10px;
  
  .input-group {
    .input-label {
      display: block;
      font-size: 14px;
      color: $text-color;
      margin-bottom: 8px;
    }
    
    .description-input {
      width: 100%;
      min-height: 80px;
      padding: 12px;
      border: 1px solid $border-color;
      border-radius: 8px;
      font-size: 16px;
      resize: vertical;
      box-sizing: border-box;
    }
  }
  
  .extracted-info {
    margin-top: 15px;
    padding: 12px;
    background: rgba($primary-color, 0.1);
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    
    .extracted-amount {
      font-weight: bold;
      color: $primary-color;
    }
    
    .confirm-amount-btn {
      padding: 6px 12px;
      background: $primary-color;
      color: white;
      border: none;
      border-radius: 4px;
      cursor: pointer;
    }
  }
}

// 语音输入
.voice-input-section {
  background: white;
  padding: 20px;
  margin-bottom: 10px;
  
  .voice-input-group {
    .voice-btn {
      width: 100%;
      padding: 15px;
      background: $primary-color;
      color: white;
      border: none;
      border-radius: 8px;
      font-size: 16px;
      cursor: pointer;
      transition: all 0.3s;
      
      &--recording {
        background: $danger-color;
        animation: pulse 1s infinite;
      }
    }
    
    .voice-result {
      margin-top: 15px;
      padding: 12px;
      background: rgba($info-color, 0.1);
      border-radius: 6px;
      
      .voice-label {
        display: block;
        font-size: 12px;
        color: $text-color-grey;
        margin-bottom: 5px;
      }
      
      .voice-text {
        display: block;
        font-size: 14px;
        color: $text-color;
        margin-bottom: 10px;
      }
      
      .confirm-voice-btn {
        padding: 6px 12px;
        background: $info-color;
        color: white;
        border: none;
        border-radius: 4px;
        cursor: pointer;
      }
    }
  }
}

@keyframes pulse {
  0% { opacity: 1; }
  50% { opacity: 0.7; }
  100% { opacity: 1; }
}

.category-section {
  background: #ffffff;
  padding: 15px;
  margin-top: 10px;
  
  .section-title {
    font-size: 14px;
    color: $text-color;
    margin-bottom: 10px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    
    .ai-classify-btn {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: white;
      border: none;
      border-radius: 20px;
      padding: 8px 16px;
      font-size: 12px;
      cursor: pointer;
      transition: all 0.3s;
      
      &:hover:not(:disabled) {
        transform: translateY(-2px);
        box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
      }
      
      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
      }
    }
  }
  
  .ai-suggestion {
    background: linear-gradient(135deg, #f8f9ff 0%, #e8f2ff 100%);
    border: 1px solid #e1e8ff;
    border-radius: 12px;
    padding: 15px;
    margin-bottom: 15px;
    
    .ai-suggestion-header {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 10px;
      
      .ai-label {
        font-weight: bold;
        color: #667eea;
      }
      
      .ai-category {
        font-weight: bold;
        color: white;
        background: #667eea;
        padding: 4px 8px;
        border-radius: 6px;
        font-size: 12px;
      }
      
      .ai-confidence {
        color: #999;
        font-size: 12px;
      }
    }
    
    .ai-suggestion-actions {
      display: flex;
      gap: 10px;
      
      .ai-accept-btn {
        background: #28a745;
        color: white;
        border: none;
        border-radius: 6px;
        padding: 6px 12px;
        font-size: 12px;
        cursor: pointer;
        
        &:hover {
          background: #218838;
        }
      }
      
      .ai-dismiss-btn {
        background: #6c757d;
        color: white;
        border: none;
        border-radius: 6px;
        padding: 6px 12px;
        font-size: 12px;
        cursor: pointer;
        
        &:hover {
          background: #5a6268;
        }
      }
    }
  }
}

.form-section {
  background: #ffffff;
  padding: 15px;
  margin-top: 10px;
  
  .form-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #f5f5f5;
    
    &:last-child {
      border-bottom: none;
    }
    
    .form-label {
      font-size: 14px;
      color: $text-color;
      width: 60px;
    }
    
    .form-input {
      flex: 1;
      font-size: 14px;
      color: $text-color;
      background: transparent;
    }
  }
}

.keyboard {
  background: #ffffff;
  padding: 10px;
  margin-top: auto;
  
  .keyboard-row {
    display: flex;
    gap: 6px;
    margin-bottom: 6px;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
  
  .keyboard-key {
    flex: 1;
    height: 45px;
    background: #f5f5f5;
    border-radius: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 16px;
    color: $text-color;
    cursor: pointer;
    transition: all 0.2s;
    user-select: none;
    
    &:active {
      opacity: 0.7;
      transform: scale(0.95);
    }
    
    &--function {
      background: #e5e5e5;
      font-size: 13px;
    }
    
    &--confirm {
      flex: 2;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: #ffffff;
      font-weight: bold;
    }
  }
}

.status-section {
  padding: 15px 20px;
  background: #fff3cd;
  border: 1px solid #ffeaa7;
  margin: 10px 0;
  
  .status-info {
    color: #856404;
    font-size: 14px;
    text-align: center;
  }
}

.submit-section {
  background: #ffffff;
  padding: 10px 15px 20px;
  
  .submit-btn {
    width: 100%;
    height: 44px;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: #ffffff;
    border-radius: 6px;
    font-size: 16px;
    font-weight: bold;
    
    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }
}
</style>

