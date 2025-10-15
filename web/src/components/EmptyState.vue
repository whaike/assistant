<template>
  <div class="empty-state" :class="{ 'empty-state-small': size === 'small' }">
    <div class="empty-icon">
      <slot name="icon">
        <span class="default-icon">{{ getDefaultIcon() }}</span>
      </slot>
    </div>

    <div class="empty-content">
      <h3 v-if="title" class="empty-title">{{ title }}</h3>
      <p v-if="description" class="empty-description">{{ description }}</p>
    </div>

    <div v-if="$slots.action || actionText" class="empty-action">
      <slot name="action">
        <button
          v-if="actionText"
          class="btn btn-primary"
          @click="$emit('action')"
        >
          {{ actionText }}
        </button>
      </slot>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  // 空状态类型：default, search, network, error, nodata
  type: {
    type: String,
    default: 'default'
  },
  // 标题
  title: {
    type: String,
    default: ''
  },
  // 描述
  description: {
    type: String,
    default: ''
  },
  // 操作按钮文本
  actionText: {
    type: String,
    default: ''
  },
  // 尺寸：normal, small
  size: {
    type: String,
    default: 'normal'
  }
})

const emit = defineEmits(['action'])

const getDefaultIcon = () => {
  const iconMap = {
    default: '📭',
    search: '🔍',
    network: '📡',
    error: '⚠️',
    nodata: '📊',
    nocontent: '📄',
    notfound: '🔎'
  }
  return iconMap[props.type] || '📭'
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: $spacing-xl $spacing-md;
  text-align: center;
  min-height: 300px;

  &.empty-state-small {
    min-height: 200px;
    padding: $spacing-lg $spacing-md;

    .empty-icon {
      font-size: 48px;
      margin-bottom: $spacing-sm;
    }

    .empty-title {
      font-size: $font-size-base;
    }

    .empty-description {
      font-size: $font-size-xs;
    }
  }

  .empty-icon {
    font-size: 64px;
    margin-bottom: $spacing-md;
    animation: fadeInDown 0.5s ease-out;

    .default-icon {
      display: inline-block;
      filter: grayscale(30%);
      opacity: 0.8;
    }
  }

  .empty-content {
    max-width: 400px;
    margin-bottom: $spacing-md;
    animation: fadeInUp 0.5s ease-out 0.1s backwards;

    .empty-title {
      font-size: $font-size-lg;
      color: $text-color;
      margin: 0 0 $spacing-xs 0;
      font-weight: 600;
    }

    .empty-description {
      font-size: $font-size-sm;
      color: $text-color-grey;
      margin: 0;
      line-height: 1.6;
    }
  }

  .empty-action {
    animation: fadeInUp 0.5s ease-out 0.2s backwards;

    .btn {
      padding: $spacing-sm $spacing-lg;
      border: none;
      border-radius: $border-radius-base;
      font-size: $font-size-sm;
      cursor: pointer;
      transition: all 0.2s ease;
      box-shadow: $shadow-sm;

      &.btn-primary {
        background-color: $primary-color;
        color: white;

        &:hover {
          background-color: darken($primary-color, 5%);
          box-shadow: $shadow-base;
          transform: translateY(-1px);
        }

        &:active {
          transform: translateY(0);
        }
      }
    }
  }
}

@keyframes fadeInDown {
  from {
    opacity: 0;
    transform: translateY(-20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
