<template>
  <div class="trend-chart">
    <div class="chart-header">
      <h3>消费趋势</h3>
      <div class="chart-controls">
        <select v-model="selectedPeriod" @change="handlePeriodChange">
          <option value="6">最近6个月</option>
          <option value="12">最近12个月</option>
        </select>
      </div>
    </div>
    <div ref="chartContainer" class="chart-container"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getTrends } from '@/api/analytics.js'

const chartContainer = ref(null)
const chartInstance = ref(null)
const selectedPeriod = ref(6)
const loading = ref(false)

const props = defineProps({
  familyId: {
    type: Number,
    default: null
  }
})

const emit = defineEmits(['period-change'])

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

// 加载趋势数据
const loadTrendData = async () => {
  loading.value = true
  try {
    const params = {
      months: selectedPeriod.value,
      family_id: props.familyId
    }
    
    const data = await getTrends(params)
    updateChart(data)
  } catch (error) {
    console.error('加载趋势数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 更新图表
const updateChart = (data) => {
  if (!chartInstance.value || !data) return
  
  const option = {
    title: {
      text: '消费趋势分析',
      left: 'center',
      textStyle: {
        fontSize: 16,
        color: '#333'
      }
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross'
      },
      formatter: function(params) {
        let result = params[0].axisValue + '<br/>'
        params.forEach(param => {
          result += `${param.marker} ${param.seriesName}: ¥${param.value}<br/>`
        })
        return result
      }
    },
    legend: {
      data: ['支出', '收入'],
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
      data: data.months || [],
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
        name: '支出',
        type: 'line',
        data: data.expenses || [],
        itemStyle: {
          color: '#ff6b6b'
        },
        smooth: true,
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [{
              offset: 0, color: 'rgba(255, 107, 107, 0.3)'
            }, {
              offset: 1, color: 'rgba(255, 107, 107, 0.1)'
            }]
          }
        }
      },
      {
        name: '收入',
        type: 'line',
        data: data.incomes || [],
        itemStyle: {
          color: '#07c160'
        },
        smooth: true,
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [{
              offset: 0, color: 'rgba(7, 193, 96, 0.3)'
            }, {
              offset: 1, color: 'rgba(7, 193, 96, 0.1)'
            }]
          }
        }
      }
    ]
  }
  
  chartInstance.value.setOption(option)
}

// 处理时间段变化
const handlePeriodChange = () => {
  emit('period-change', selectedPeriod.value)
  loadTrendData()
}

onMounted(async () => {
  await nextTick()
  // 延迟初始化，确保DOM完全渲染
  setTimeout(async () => {
    initChart()
    await loadTrendData()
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

.trend-chart {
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
  }
}
</style>
