<template>
  <div class="analytics-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1>数据分析</h1>
      <p class="page-subtitle">深入了解您的消费习惯和财务趋势</p>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <div class="loading-spinner"></div>
      <p>正在加载数据...</p>
    </div>

    <!-- 数据展示区域 -->
    <div v-else class="analytics-content">
      <!-- 趋势图表 -->
      <TrendChart 
        :family-id="userStore.familyId"
        @period-change="handleTrendPeriodChange"
      />

      <!-- 分类饼图 -->
      <CategoryPieChart 
        :family-id="userStore.familyId"
        @type-change="handleCategoryTypeChange"
      />

      <!-- 对比分析 -->
      <ComparisonChart 
        :family-id="userStore.familyId"
        @comparison-change="handleComparisonChange"
      />

      <!-- 数据洞察 -->
      <div class="insights-section">
        <h3>💡 数据洞察</h3>
        <div class="insights-grid">
          <div class="insight-card">
            <div class="insight-icon">📊</div>
            <div class="insight-content">
              <h4>消费趋势</h4>
              <p>{{ insights.trend }}</p>
            </div>
          </div>
          <div class="insight-card">
            <div class="insight-icon">🏆</div>
            <div class="insight-content">
              <h4>主要分类</h4>
              <p>{{ insights.topCategory }}</p>
            </div>
          </div>
          <div class="insight-card">
            <div class="insight-icon">📈</div>
            <div class="insight-content">
              <h4>变化率</h4>
              <p>{{ insights.changeRate }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 错误状态 -->
    <div v-if="error" class="error-container">
      <div class="error-icon">⚠️</div>
      <h3>数据加载失败</h3>
      <p>{{ error }}</p>
      <button @click="retry" class="retry-btn">重试</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useUserStore } from '@/store'
import TrendChart from '@/components/TrendChart.vue'
import CategoryPieChart from '@/components/CategoryPieChart.vue'
import ComparisonChart from '@/components/ComparisonChart.vue'

const userStore = useUserStore()

const loading = ref(true)
const error = ref('')
const currentPeriod = ref(6)
const currentType = ref('expense')
const currentComparison = ref('monthly')

// 计算洞察数据
const insights = computed(() => {
  return {
    trend: '本月消费较上月有所上升',
    topCategory: '餐饮是您的主要支出分类',
    changeRate: '环比增长12.5%'
  }
})

// 处理趋势时间段变化
const handleTrendPeriodChange = (period) => {
  currentPeriod.value = period
  console.log('趋势时间段变化:', period)
}

// 处理分类类型变化
const handleCategoryTypeChange = (type) => {
  currentType.value = type
  console.log('分类类型变化:', type)
}

// 处理对比类型变化
const handleComparisonChange = (comparison) => {
  currentComparison.value = comparison
  console.log('对比类型变化:', comparison)
}

// 重试加载
const retry = () => {
  error.value = ''
  loading.value = true
  // 重新加载数据
  setTimeout(() => {
    loading.value = false
  }, 1000)
}

onMounted(async () => {
  try {
    // 模拟数据加载
    await new Promise(resolve => setTimeout(resolve, 500))
    loading.value = false
  } catch (err) {
    console.error('数据加载失败:', err)
    error.value = '数据加载失败，请稍后重试'
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.analytics-page {
  min-height: 100vh;
  background: $bg-color-grey;
  padding: 20px;
  padding-bottom: calc(#{$tabbar-height} + 20px);

  .page-header {
    text-align: center;
    margin-bottom: 30px;

    h1 {
      font-size: 28px;
      font-weight: bold;
      color: $text-color;
      margin: 0 0 8px 0;
    }

    .page-subtitle {
      font-size: $font-medium;
      color: $text-color-grey;
      margin: 0;
    }
  }

  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    gap: 20px;

    .loading-spinner {
      width: 40px;
      height: 40px;
      border: 4px solid $border-color;
      border-top: 4px solid $primary-color;
      border-radius: 50%;
      animation: spin 1s linear infinite;
    }

    p {
      color: $text-color-grey;
      font-size: $font-medium;
    }
  }

  .analytics-content {
    max-width: 1200px;
    margin: 0 auto;
  }

  .insights-section {
    background: #ffffff;
    border-radius: 12px;
    padding: 25px;
    box-shadow: $shadow-sm;
    margin-top: 20px;

    h3 {
      font-size: $font-xl;
      font-weight: bold;
      color: $text-color;
      margin: 0 0 20px 0;
      text-align: center;
    }

    .insights-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
      gap: 20px;

      .insight-card {
        display: flex;
        align-items: center;
        gap: 15px;
        padding: 20px;
        background: linear-gradient(135deg, #f8f9ff 0%, #e8f2ff 100%);
        border-radius: 12px;
        border: 1px solid #e1e8ff;

        .insight-icon {
          font-size: 32px;
          flex-shrink: 0;
        }

        .insight-content {
          flex: 1;

          h4 {
            font-size: $font-large;
            font-weight: bold;
            color: $text-color;
            margin: 0 0 5px 0;
          }

          p {
            font-size: $font-medium;
            color: $text-color-grey;
            margin: 0;
            line-height: 1.4;
          }
        }
      }
    }
  }

  .error-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    gap: 20px;
    text-align: center;

    .error-icon {
      font-size: 48px;
    }

    h3 {
      font-size: $font-xl;
      color: $text-color;
      margin: 0;
    }

    p {
      color: $text-color-grey;
      font-size: $font-medium;
      margin: 0;
    }

    .retry-btn {
      background: $primary-color;
      color: white;
      border: none;
      border-radius: 8px;
      padding: 12px 24px;
      font-size: $font-medium;
      cursor: pointer;
      transition: background-color 0.3s;

      &:hover {
        background: darken($primary-color, 10%);
      }
    }
  }

  // 移动端适配
  @media (max-width: 768px) {
    padding: 15px;
    padding-bottom: calc(#{$tabbar-height} + 15px);

    .page-header {
      margin-bottom: 20px;

      h1 {
        font-size: 24px;
      }
    }

    .insights-section {
      padding: 20px;

      .insights-grid {
        grid-template-columns: 1fr;
        gap: 15px;

        .insight-card {
          padding: 15px;

          .insight-icon {
            font-size: 28px;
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
