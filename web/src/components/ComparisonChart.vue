<template>
  <div class="comparison-chart">
    <div class="chart-header">
      <h3>对比分析</h3>
      <div class="chart-controls">
        <select v-model="selectedComparison" @change="handleComparisonChange">
          <option value="monthly">本月 vs 上月</option>
          <option value="yearly">本月 vs 去年同月</option>
        </select>
      </div>
    </div>
    <div ref="chartContainer" class="chart-container"></div>
    <div class="comparison-summary">
      <div class="summary-item">
        <div class="summary-label">环比变化</div>
        <div 
          class="summary-value"
          :class="{
            'positive': comparisonData.monthlyChange > 0,
            'negative': comparisonData.monthlyChange < 0,
            'neutral': comparisonData.monthlyChange === 0
          }"
        >
          {{ formatChange(comparisonData.monthlyChange) }}
        </div>
      </div>
      <div class="summary-item">
        <div class="summary-label">同比变化</div>
        <div 
          class="summary-value"
          :class="{
            'positive': comparisonData.yearlyChange > 0,
            'negative': comparisonData.yearlyChange < 0,
            'neutral': comparisonData.yearlyChange === 0
          }"
        >
          {{ formatChange(comparisonData.yearlyChange) }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getComparison } from '@/api/analytics.js'

const chartContainer = ref(null)
const chartInstance = ref(null)
const selectedComparison = ref('monthly')
const comparisonData = ref({
  monthlyChange: 0,
  yearlyChange: 0,
  categories: []
})
const loading = ref(false)

const props = defineProps({
  familyId: {
    type: Number,
    default: null
  }
})

const emit = defineEmits(['comparison-change'])

// 初始化图表
const initChart = () => {
  if (!chartContainer.value) return
  
  chartInstance.value = echarts.init(chartContainer.value)
  
  // 设置响应式
  window.addEventListener('resize', handleResize)
}

// 处理窗口大小变化
const handleResize = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

// 加载对比数据
const loadComparisonData = async () => {
  loading.value = true
  try {
    const params = {
      family_id: props.familyId
    }
    
    const data = await getComparison(params)
    comparisonData.value = data
    updateChart(data)
  } catch (error) {
    console.error('加载对比数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 更新图表
const updateChart = (data) => {
  if (!chartInstance.value || !data || !data.categories) return
  
  const categories = data.categories || []
  const currentData = categories.map(item => item.current || 0)
  const previousData = categories.map(item => item.previous || 0)
  const categoryNames = categories.map(item => item.name || '')
  
  const option = {
    title: {
      text: selectedComparison.value === 'monthly' ? '本月 vs 上月对比' : '本月 vs 去年同月对比',
      left: 'center',
      textStyle: {
        fontSize: 16,
        color: '#333'
      }
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      },
      formatter: function(params) {
        let result = params[0].axisValue + '<br/>'
        params.forEach(param => {
          result += `${param.marker} ${param.seriesName}: ¥${param.value}<br/>`
        })
        
        // 添加变化率
        const current = params[0]?.value || 0
        const previous = params[1]?.value || 0
        if (previous > 0) {
          const change = ((current - previous) / previous * 100).toFixed(1)
          result += `变化率: ${change}%`
        }
        
        return result
      }
    },
    legend: {
      data: selectedComparison.value === 'monthly' ? ['本月', '上月'] : ['本月', '去年同月'],
      top: 30
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '15%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: categoryNames,
      axisLabel: {
        rotate: 45
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: '¥{value}'
      }
    },
    series: [
      {
        name: selectedComparison.value === 'monthly' ? '本月' : '本月',
        type: 'bar',
        data: currentData,
        itemStyle: {
          color: '#07c160'
        }
      },
      {
        name: selectedComparison.value === 'monthly' ? '上月' : '去年同月',
        type: 'bar',
        data: previousData,
        itemStyle: {
          color: '#ff6b6b'
        }
      }
    ]
  }
  
  chartInstance.value.setOption(option)
}

// 处理对比类型变化
const handleComparisonChange = () => {
  emit('comparison-change', selectedComparison.value)
  updateChart(comparisonData.value)
}

// 格式化变化率
const formatChange = (change) => {
  if (change === null || change === undefined || isNaN(change)) return '0%'
  if (change === 0) return '0%'
  const sign = change > 0 ? '+' : ''
  return `${sign}${change.toFixed(1)}%`
}

onMounted(async () => {
  await nextTick()
  // 延迟初始化，确保DOM完全渲染
  setTimeout(async () => {
    initChart()
    await loadComparisonData()
  }, 100)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (chartInstance.value) {
    chartInstance.value.dispose()
  }
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.comparison-chart {
  background: #ffffff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: $shadow-sm;
  margin-bottom: 20px;

  .chart-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;

    h3 {
      font-size: $font-large;
      font-weight: bold;
      color: $text-color;
      margin: 0;
    }

    .chart-controls {
      select {
        padding: 6px 12px;
        border: 1px solid $border-color;
        border-radius: 6px;
        font-size: $font-medium;
        background: #ffffff;
        color: $text-color;

        &:focus {
          outline: none;
          border-color: $primary-color;
        }
      }
    }
  }

  .chart-container {
    width: 100%;
    height: 300px;
    margin-bottom: 20px;
  }

  .comparison-summary {
    display: flex;
    gap: 20px;
    justify-content: center;

    .summary-item {
      text-align: center;
      padding: 15px;
      background: $bg-color-grey;
      border-radius: 8px;
      min-width: 120px;

      .summary-label {
        font-size: $font-medium;
        color: $text-color-grey;
        margin-bottom: 8px;
      }

      .summary-value {
        font-size: $font-xl;
        font-weight: bold;

        &.positive {
          color: $color-success;
        }

        &.negative {
          color: $color-error;
        }

        &.neutral {
          color: $text-color;
        }
      }
    }
  }

  // 移动端适配
  @media (max-width: 768px) {
    .comparison-summary {
      flex-direction: column;
      gap: 10px;

      .summary-item {
        min-width: auto;
      }
    }
  }
}
</style>
