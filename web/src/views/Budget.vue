<template>
  <div class="budget-page">
    <div class="page-header">
      <h2>预算管理</h2>
      <button class="btn btn-primary" @click="showCreateForm">
        <span class="btn-icon">+</span>
        新增预算
      </button>
    </div>

    <div class="budget-tabs">
      <div
        v-for="tab in tabs"
        :key="tab.key"
        class="tab-item"
        :class="{ 'tab-active': activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        <span class="tab-icon">{{ tab.icon }}</span>
        <span class="tab-text">{{ tab.text }}</span>
        <span v-if="tab.badge" class="tab-badge">{{ tab.badge }}</span>
      </div>
    </div>

    <div class="budget-content">
      <!-- 预算进度 -->
      <div v-if="activeTab === 'progress'" class="tab-content">
        <BudgetProgress
          :period-type="selectedPeriod"
          @period-change="handlePeriodChange"
          @create-budget="showCreateForm"
          @edit-budget="showEditForm"
          @delete-budget="handleDeleteBudget"
        />
      </div>

      <!-- 预算预警 -->
      <div v-if="activeTab === 'alerts'" class="tab-content">
        <BudgetAlerts
          @view-budget="handleViewBudget"
          @edit-budget="showEditForm"
        />
      </div>
    </div>

    <!-- 预算表单弹窗 -->
    <div v-if="formVisible" class="modal-overlay" @click="closeForm">
      <div class="modal-content" @click.stop>
        <BudgetForm
          :visible="formVisible"
          :edit-data="editData"
          @close="closeForm"
          @success="handleFormSuccess"
        />
      </div>
    </div>

    <!-- 确认删除弹窗 -->
    <div v-if="deleteConfirmVisible" class="modal-overlay" @click="closeDeleteConfirm">
      <div class="modal-content delete-modal" @click.stop>
        <div class="delete-header">
          <h3>确认删除</h3>
          <button class="close-btn" @click="closeDeleteConfirm">×</button>
        </div>
        <div class="delete-content">
          <p>确定要删除这个预算吗？</p>
          <div class="budget-info">
            <span class="category">{{ deleteTarget?.category_name || '总预算' }}</span>
            <span class="amount">¥{{ formatAmount(deleteTarget?.amount) }}</span>
          </div>
          <p class="warning-text">删除后无法恢复</p>
        </div>
        <div class="delete-actions">
          <button class="btn btn-secondary" @click="closeDeleteConfirm">
            取消
          </button>
          <button class="btn btn-danger" @click="confirmDelete" :disabled="deleting">
            {{ deleting ? '删除中...' : '确认删除' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useCategoryStore } from '@/store'
import { deleteBudget } from '@/api/budget.js'
import BudgetForm from '@/components/BudgetForm.vue'
import BudgetProgress from '@/components/BudgetProgress.vue'
import BudgetAlerts from '@/components/BudgetAlerts.vue'
import { showToast } from '@/utils/toast.js'

const categoryStore = useCategoryStore()

// 页面状态
const activeTab = ref('progress')
const formVisible = ref(false)
const editData = ref(null)
const deleteConfirmVisible = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)
const selectedPeriod = ref('')

// 标签页配置
const tabs = ref([
  {
    key: 'progress',
    text: '预算进度',
    icon: '📊',
    badge: null
  },
  {
    key: 'alerts',
    text: '预算预警',
    icon: '⚠️',
    badge: null
  }
])

// 格式化金额
const formatAmount = (amount) => {
  if (!amount) return '0.00'
  return parseFloat(amount).toFixed(2)
}

// 显示创建表单
const showCreateForm = async () => {
  editData.value = null
  // 确保分类数据已加载
  if (categoryStore.categories.length === 0) {
    try {
      await categoryStore.fetchCategories()
    } catch (error) {
      console.error('加载分类失败:', error)
      showToast('加载分类失败', 'error')
      return // 加载失败就不显示表单
    }
  }
  formVisible.value = true
}

// 显示编辑表单
const showEditForm = (budget) => {
  editData.value = budget
  formVisible.value = true
}

// 关闭表单
const closeForm = () => {
  formVisible.value = false
  editData.value = null
}

// 表单提交成功
const handleFormSuccess = () => {
  // 刷新数据
  // 这里可以通过事件总线或状态管理来通知子组件刷新
  showToast('操作成功', 'success')
}

// 处理周期变化
const handlePeriodChange = (period) => {
  selectedPeriod.value = period
}

// 处理查看预算
const handleViewBudget = (budget) => {
  showEditForm(budget)
}

// 处理删除预算
const handleDeleteBudget = (budget) => {
  deleteTarget.value = budget
  deleteConfirmVisible.value = true
}

// 关闭删除确认
const closeDeleteConfirm = () => {
  deleteConfirmVisible.value = false
  deleteTarget.value = null
}

// 确认删除
const confirmDelete = async () => {
  if (!deleteTarget.value || deleting.value) return

  deleting.value = true
  try {
    await deleteBudget(deleteTarget.value.id)
    showToast('删除成功', 'success')
    closeDeleteConfirm()
    // 刷新数据
    handleFormSuccess()
  } catch (error) {
    console.error('删除预算失败:', error)
    showToast(error.message || '删除失败，请重试', 'error')
  } finally {
    deleting.value = false
  }
}

// 页面初始化
onMounted(async () => {
  // 加载分类数据
  try {
    await categoryStore.fetchCategories()
  } catch (error) {
    console.error('加载分类失败:', error)
    // 即使失败也继续，使用空数组
  }
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.budget-page {
  padding: $spacing-medium;
  background-color: $bg-color-grey;
  min-height: 100vh;
  padding-bottom: calc(#{$tabbar-height} + 10px);

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: $spacing-medium;
    background-color: $card-bg;
    padding: $spacing-medium;
    border-radius: $border-radius-base;
    box-shadow: $shadow-sm;

    h2 {
      font-size: $font-xlarge;
      color: $text-color;
      margin: 0;
    }

    .btn {
      display: flex;
      align-items: center;
      gap: $spacing-xs;
      padding: $spacing-small $spacing-medium;
      background-color: $primary-color;
      color: white;
      border: none;
      border-radius: $border-radius-sm;
      font-size: $font-medium;
      cursor: pointer;
      transition: background-color 0.2s ease;

      &:hover {
        background-color: darken($primary-color, 5%);
      }

      .btn-icon {
        font-size: $font-large;
        font-weight: bold;
      }
    }
  }

  .budget-tabs {
    display: flex;
    background-color: $card-bg;
    border-radius: $border-radius-base;
    box-shadow: $shadow-sm;
    margin-bottom: $spacing-medium;
    overflow: hidden;

    .tab-item {
      flex: 1;
      display: flex;
      align-items: center;
      justify-content: center;
      gap: $spacing-xs;
      padding: $spacing-medium;
      cursor: pointer;
      transition: all 0.2s ease;
      position: relative;
      border-bottom: 3px solid transparent;

      &:hover {
        background-color: $bg-color-grey;
      }

      &.tab-active {
        background-color: $primary-color;
        color: white;
        border-bottom-color: darken($primary-color, 10%);

        .tab-icon,
        .tab-text {
          color: white;
        }

        .tab-badge {
          background-color: rgba(255, 255, 255, 0.2);
          color: white;
        }
      }

      .tab-icon {
        font-size: $font-large;
      }

      .tab-text {
        font-size: $font-medium;
        font-weight: 500;
        color: $text-color;
      }

      .tab-badge {
        background-color: #e74c3c;
        color: white;
        font-size: $font-xs;
        padding: 2px 6px;
        border-radius: 8px;
        min-width: 18px;
        text-align: center;
        font-weight: 600;
      }
    }
  }

  .budget-content {
    .tab-content {
      animation: fadeIn 0.3s ease;
    }
  }

  // 模态框样式
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: $spacing-medium;

    .modal-content {
      background-color: $card-bg;
      border-radius: $border-radius-base;
      box-shadow: $shadow-lg;
      max-width: 90vw;
      max-height: 90vh;
      overflow-y: auto;

      &.delete-modal {
        max-width: 400px;
      }
    }
  }

  .delete-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: $spacing-medium;
    border-bottom: 1px solid $border-color;

    h3 {
      font-size: $font-large;
      color: $text-color;
      margin: 0;
    }

    .close-btn {
      background: none;
      border: none;
      font-size: 24px;
      color: $text-color-grey;
      cursor: pointer;
      padding: 0;
      width: 30px;
      height: 30px;
      display: flex;
      align-items: center;
      justify-content: center;
      border-radius: 50%;
      transition: all 0.2s ease;

      &:hover {
        background-color: $bg-color-grey;
        color: $text-color;
      }
    }
  }

  .delete-content {
    padding: $spacing-medium;

    p {
      margin: 0 0 $spacing-medium 0;
      color: $text-color;
    }

    .budget-info {
      display: flex;
      justify-content: space-between;
      align-items: center;
      background-color: $bg-color-grey;
      padding: $spacing-small $spacing-medium;
      border-radius: $border-radius-sm;
      margin-bottom: $spacing-small;

      .category {
        font-size: $font-medium;
        color: $text-color;
      }

      .amount {
        font-size: $font-large;
        font-weight: 600;
        color: $primary-color;
      }
    }

    .warning-text {
      font-size: $font-small;
      color: #e74c3c;
      margin: 0;
    }
  }

  .delete-actions {
    display: flex;
    gap: $spacing-small;
    justify-content: flex-end;
    padding: $spacing-medium;
    border-top: 1px solid $border-color;

    .btn {
      padding: $spacing-small $spacing-medium;
      border: none;
      border-radius: $border-radius-sm;
      font-size: $font-medium;
      cursor: pointer;
      transition: all 0.2s ease;
      min-width: 80px;

      &.btn-secondary {
        background-color: $bg-color-grey;
        color: $text-color;

        &:hover {
          background-color: darken($bg-color-grey, 5%);
        }
      }

      &.btn-danger {
        background-color: #e74c3c;
        color: white;

        &:hover:not(:disabled) {
          background-color: darken(#e74c3c, 5%);
        }

        &:disabled {
          background-color: $text-color-grey;
          cursor: not-allowed;
        }
      }
    }
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
