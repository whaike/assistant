<template>
  <div class="category-pie-chart">
    <div class="chart-header">
      <h3>分类占比</h3>
      <div class="chart-controls">
        <select v-model="selectedType" @change="handleTypeChange">
          <option value="expense">支出分类</option>
          <option value="income">收入分类</option>
        </select>
      </div>
    </div>
    <div class="chart-content">
      <div ref="chartContainer" class="chart-container"></div>
      <div class="chart-legend">
        <div 
          v-for="item in legendData" 
          :key="item.name"
          class="legend-item"
        >
          <span 
            class="legend-color" 
            :style="{ backgroundColor: item.color }"
          ></span>
          <span class="legend-text">{{ item.name }}</span>
          <span class="legend-percentage">{{ item.percentage }}%</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getCategoryAnalysis } from '@/api/analytics.js'

const chartContainer = ref(null)
const chartInstance = ref(null)
const selectedType = ref('expense')
const legendData = ref([])
const loading = ref(false)

const props = defineProps({
  familyId: {
    type: Number,
    default: null
  }
})

const emit = defineEmits(['type-change'])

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

// 加载分类数据
const loadCategoryData = async () => {
  loading.value = true
  try {
    const params = {
      type: selectedType.value,
      family_id: props.familyId
    }
    
    const data = await getCategoryAnalysis(params)
    updateChart(data)
  } catch (error) {
    console.error('加载分类数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 更新图表
const updateChart = (data) => {
  if (!chartInstance.value || !data) return
  
  const chartData = data.categories || []
  const total = chartData.reduce((sum, item) => sum + item.value, 0)
  
  // 更新图例数据
  legendData.value = chartData.map(item => ({
    name: item.name,
    color: item.color,
    percentage: total > 0 ? ((item.value / total) * 100).toFixed(1) : '0.0'
  }))
  
  const option = {
    title: {
      text: `${selectedType.value === 'expense' ? '支出' : '收入'}分类占比`,
      left: 'center',
      textStyle: {
        fontSize: 16,
        color: '#333'
      }
    },
    tooltip: {
      trigger: 'item',
      formatter: function(params) {
        const percentage = total > 0 ? ((params.value / total) * 100).toFixed(1) : '0.0'
        return `${params.marker} ${params.name}<br/>金额: ¥${params.value}<br/>占比: ${percentage}%`
      }
    },
    series: [
      {
        name: '分类占比',
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['50%', '60%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 8,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 16,
            fontWeight: 'bold',
            formatter: function(params) {
              const percentage = total > 0 ? ((params.value / total) * 100).toFixed(1) : '0.0'
              return `${params.name}\n${percentage}%`
            }
          }
        },
        labelLine: {
          show: false
        },
        data: chartData.map(item => ({
          value: item.value,
          name: item.name,
          itemStyle: {
            color: item.color
          }
        }))
      }
    ]
  }
  
  chartInstance.value.setOption(option)
}

// 处理类型变化
const handleTypeChange = () => {
  emit('type-change', selectedType.value)
  loadCategoryData()
}

onMounted(async () => {
  await nextTick()
  // 延迟初始化，确保DOM完全渲染
  setTimeout(async () => {
    initChart()
    await loadCategoryData()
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

.category-pie-chart {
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

  .chart-content {
    display: flex;
    gap: 20px;

    .chart-container {
      flex: 1;
      height: 280px;
    }

    .chart-legend {
      width: 200px;
      display: flex;
      flex-direction: column;
      gap: 8px;

      .legend-item {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 4px 0;

        .legend-color {
          width: 12px;
          height: 12px;
          border-radius: 2px;
          flex-shrink: 0;
        }

        .legend-text {
          flex: 1;
          font-size: $font-medium;
          color: $text-color;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
        }

        .legend-percentage {
          font-size: $font-small;
          color: $text-color-grey;
          font-weight: bold;
        }
      }
    }
  }

  // 移动端适配
  @media (max-width: 768px) {
    .chart-content {
      flex-direction: column;

      .chart-container {
        height: 250px;
      }

      .chart-legend {
        width: 100%;
        max-height: 150px;
        overflow-y: auto;
      }
    }
  }
}
</style>
