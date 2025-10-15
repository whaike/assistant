<template>
  <div class="budget-form">
    <div class="form-header">
      <h3>{{ isEdit ? '编辑预算' : '新增预算' }}</h3>
      <button class="close-btn" @click="close">×</button>
    </div>

    <form @submit.prevent="handleSubmit">
      <div class="form-group">
        <label for="category">分类 *</label>
        <select
          id="category"
          v-model="formData.categoryId"
          required
          :disabled="isEdit"
          class="form-select"
        >
          <option value="0">💰 全部预算（总预算）</option>
          <option disabled>──────────</option>
          <option
            v-for="category in expenseCategories"
            :key="category.id"
            :value="category.id"
          >
            {{ category.name }}
          </option>
        </select>
      </div>

      <div class="form-group">
        <label for="period">周期 *</label>
        <select
          id="period"
          v-model="formData.periodType"
          required
          :disabled="isEdit"
          class="form-select"
        >
          <option value="">请选择周期</option>
          <option value="month">月度预算</option>
          <option value="half_year">半年预算</option>
          <option value="year">年度预算</option>
        </select>
      </div>

      <div class="form-group">
        <label for="amount">预算金额 *</label>
        <div class="amount-input">
          <span class="currency">¥</span>
          <input
            id="amount"
            v-model.number="formData.amount"
            type="number"
            step="0.01"
            min="0.01"
            required
            placeholder="0.00"
            class="form-input"
          />
        </div>
      </div>

      <div class="form-group">
        <label for="alertThreshold">预警阈值</label>
        <div class="threshold-input">
          <input
            id="alertThreshold"
            v-model.number="formData.alertThreshold"
            type="number"
            step="0.01"
            min="0"
            max="1"
            placeholder="0.8"
            class="form-input"
          />
          <span class="threshold-unit">(0-1，如0.8表示80%时预警)</span>
        </div>
      </div>

      <div class="form-actions">
        <button type="button" class="btn btn-secondary" @click="close">
          取消
        </button>
        <button type="submit" class="btn btn-primary" :disabled="submitting">
          {{ submitting ? '保存中...' : '保存' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useCategoryStore } from '@/store'
import { createBudget, updateBudget } from '@/api/budget.js'
import { showToast } from '@/utils/toast.js'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  editData: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'success'])

const categoryStore = useCategoryStore()

const isEdit = computed(() => !!props.editData)
const submitting = ref(false)

// 表单数据
const formData = ref({
  categoryId: '0', // 默认选中"全部预算"
  periodType: 'month', // 默认月度预算
  amount: '',
  alertThreshold: 0.8
})

// 支出分类
const expenseCategories = computed(() => {
  const categories = categoryStore.categories || []
  return categories.filter(cat => cat.type === 'expense')
})

// 重置表单
const resetForm = () => {
  formData.value = {
    categoryId: '0', // 默认选中"全部预算"
    periodType: 'month', // 默认月度预算
    amount: '',
    alertThreshold: 0.8
  }
}

// 填充编辑数据
const fillEditData = () => {
  if (props.editData) {
    formData.value = {
      // 如果category_id为null或undefined，表示总预算，设为'0'
      categoryId: props.editData.category_id ? props.editData.category_id.toString() : '0',
      periodType: props.editData.period_type || 'month',
      amount: props.editData.amount || '',
      alertThreshold: props.editData.alert_threshold || 0.8
    }
  }
}

// 关闭表单
const close = () => {
  resetForm()
  emit('close')
}

// 提交表单
const handleSubmit = async () => {
  if (submitting.value) return

  submitting.value = true
  try {
    // 处理分类ID：0表示总预算（null），其他为具体分类
    const categoryId = formData.value.categoryId === '0' || formData.value.categoryId === 0
      ? null
      : parseInt(formData.value.categoryId)
    
    const data = {
      category_id: categoryId,
      period_type: formData.value.periodType,
      amount: parseFloat(formData.value.amount),
      alert_threshold: formData.value.alertThreshold
    }

    if (isEdit.value) {
      await updateBudget(props.editData.id, {
        amount: data.amount,
        alert_threshold: data.alert_threshold
      })
      showToast('预算更新成功', 'success')
    } else {
      await createBudget(data)
      showToast('预算创建成功', 'success')
    }

    emit('success')
    close()
  } catch (error) {
    console.error('保存预算失败:', error)
    showToast(error.message || '保存失败，请重试', 'error')
  } finally {
    submitting.value = false
  }
}

// 监听编辑数据变化
watch(() => props.editData, (newData) => {
  if (newData) {
    fillEditData()
  } else {
    resetForm()
  }
}, { immediate: true })

// 监听弹窗显示状态
watch(() => props.visible, (visible) => {
  if (visible && props.editData) {
    fillEditData()
  } else if (!visible) {
    resetForm()
  }
})

</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.budget-form {
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-lg;
  max-width: 500px;
  margin: 0 auto;

  .form-header {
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

  form {
    padding: $spacing-medium;
  }

  .form-group {
    margin-bottom: $spacing-medium;

    label {
      display: block;
      font-size: $font-medium;
      color: $text-color;
      margin-bottom: $spacing-small;
      font-weight: 500;
    }

    .form-select,
    .form-input {
      width: 100%;
      padding: $spacing-small;
      border: 1px solid $border-color;
      border-radius: $border-radius-sm;
      font-size: $font-medium;
      background-color: $bg-color;
      color: $text-color;
      transition: border-color 0.2s ease;

      &:focus {
        outline: none;
        border-color: $primary-color;
        box-shadow: 0 0 0 2px rgba($primary-color, 0.2);
      }

      &:disabled {
        background-color: $bg-color-grey;
        color: $text-color-grey;
        cursor: not-allowed;
      }
    }

    .amount-input {
      position: relative;
      display: flex;
      align-items: center;

      .currency {
        position: absolute;
        left: $spacing-small;
        font-size: $font-medium;
        color: $text-color-grey;
        z-index: 1;
      }

      .form-input {
        padding-left: 30px;
      }
    }

    .threshold-input {
      display: flex;
      align-items: center;
      gap: $spacing-small;

      .form-input {
        flex: 1;
      }

      .threshold-unit {
        font-size: $font-small;
        color: $text-color-grey;
        white-space: nowrap;
      }
    }
  }

  .form-actions {
    display: flex;
    gap: $spacing-small;
    justify-content: flex-end;
    margin-top: $spacing-large;
    padding-top: $spacing-medium;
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

      &.btn-primary {
        background-color: $primary-color;
        color: white;

        &:hover:not(:disabled) {
          background-color: darken($primary-color, 5%);
        }

        &:disabled {
          background-color: $text-color-grey;
          cursor: not-allowed;
        }
      }
    }
  }
}
</style>
