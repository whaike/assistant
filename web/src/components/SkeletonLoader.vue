<template>
  <div class="skeleton-loader" :class="`skeleton-${type}`">
    <!-- 文本骨架 -->
    <div v-if="type === 'text'" class="skeleton-text" :style="textStyle"></div>

    <!-- 标题骨架 -->
    <div v-else-if="type === 'title'" class="skeleton-title"></div>

    <!-- 段落骨架 -->
    <div v-else-if="type === 'paragraph'" class="skeleton-paragraph">
      <div v-for="i in rows" :key="i" class="skeleton-text" :style="getRowStyle(i)"></div>
    </div>

    <!-- 头像骨架 -->
    <div v-else-if="type === 'avatar'" class="skeleton-avatar" :class="`skeleton-avatar-${avatarSize}`"></div>

    <!-- 卡片骨架 -->
    <div v-else-if="type === 'card'" class="skeleton-card">
      <div class="skeleton-card-header">
        <div class="skeleton-avatar skeleton-avatar-md"></div>
        <div class="skeleton-card-info">
          <div class="skeleton-text" style="width: 60%;"></div>
          <div class="skeleton-text skeleton-text-sm" style="width: 40%; margin-top: 8px;"></div>
        </div>
      </div>
      <div class="skeleton-card-content">
        <div class="skeleton-text" style="width: 100%;"></div>
        <div class="skeleton-text" style="width: 90%; margin-top: 8px;"></div>
        <div class="skeleton-text" style="width: 70%; margin-top: 8px;"></div>
      </div>
    </div>

    <!-- 列表项骨架 -->
    <div v-else-if="type === 'list-item'" class="skeleton-list-item">
      <div class="skeleton-avatar skeleton-avatar-sm"></div>
      <div class="skeleton-list-content">
        <div class="skeleton-text" style="width: 70%;"></div>
        <div class="skeleton-text skeleton-text-sm" style="width: 50%; margin-top: 8px;"></div>
      </div>
    </div>

    <!-- 图片骨架 -->
    <div v-else-if="type === 'image'" class="skeleton-image" :style="imageStyle"></div>

    <!-- 按钮骨架 -->
    <div v-else-if="type === 'button'" class="skeleton-button" :class="`skeleton-button-${buttonSize}`"></div>

    <!-- 自定义骨架 -->
    <div v-else class="skeleton-custom">
      <slot></slot>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  // 骨架类型：text, title, paragraph, avatar, card, list-item, image, button, custom
  type: {
    type: String,
    default: 'text'
  },
  // 段落行数
  rows: {
    type: Number,
    default: 3
  },
  // 文本宽度
  width: {
    type: [String, Number],
    default: '100%'
  },
  // 文本高度
  height: {
    type: [String, Number],
    default: '16px'
  },
  // 头像大小：sm, md, lg
  avatarSize: {
    type: String,
    default: 'md'
  },
  // 按钮大小：sm, md, lg
  buttonSize: {
    type: String,
    default: 'md'
  },
  // 是否显示动画
  animated: {
    type: Boolean,
    default: true
  }
})

const textStyle = computed(() => ({
  width: typeof props.width === 'number' ? `${props.width}px` : props.width,
  height: typeof props.height === 'number' ? `${props.height}px` : props.height
}))

const imageStyle = computed(() => ({
  width: typeof props.width === 'number' ? `${props.width}px` : props.width,
  height: typeof props.height === 'number' ? `${props.height}px` : props.height
}))

const getRowStyle = (index) => {
  const width = index === props.rows ? '70%' : '100%'
  return { width }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.skeleton-loader {
  pointer-events: none;
  user-select: none;
}

// 基础骨架样式
.skeleton-base {
  background: linear-gradient(
    90deg,
    $bg-color-grey 0%,
    #e0e0e0 20%,
    $bg-color-grey 40%,
    $bg-color-grey 100%
  );
  background-size: 200% 100%;
  animation: skeleton-loading 1.5s ease-in-out infinite;
  border-radius: $border-radius-sm;
}

// 文本骨架
.skeleton-text {
  @extend .skeleton-base;
  height: 16px;
  margin-bottom: 8px;

  &.skeleton-text-sm {
    height: 12px;
  }

  &.skeleton-text-lg {
    height: 20px;
  }
}

// 标题骨架
.skeleton-title {
  @extend .skeleton-base;
  height: 24px;
  width: 40%;
  margin-bottom: 16px;
}

// 段落骨架
.skeleton-paragraph {
  .skeleton-text {
    margin-bottom: 12px;

    &:last-child {
      margin-bottom: 0;
    }
  }
}

// 头像骨架
.skeleton-avatar {
  @extend .skeleton-base;
  border-radius: $border-radius-circle;
  flex-shrink: 0;

  &.skeleton-avatar-sm {
    width: 32px;
    height: 32px;
  }

  &.skeleton-avatar-md {
    width: 48px;
    height: 48px;
  }

  &.skeleton-avatar-lg {
    width: 64px;
    height: 64px;
  }
}

// 卡片骨架
.skeleton-card {
  @extend .skeleton-base;
  padding: $spacing-md;
  border-radius: $border-radius-base;

  .skeleton-card-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-md;
  }

  .skeleton-card-info {
    flex: 1;
  }

  .skeleton-card-content {
    .skeleton-text {
      margin-bottom: 8px;

      &:last-child {
        margin-bottom: 0;
      }
    }
  }
}

// 列表项骨架
.skeleton-list-item {
  display: flex;
  align-items: center;
  gap: $spacing-sm;
  padding: $spacing-sm 0;

  .skeleton-list-content {
    flex: 1;
  }
}

// 图片骨架
.skeleton-image {
  @extend .skeleton-base;
  width: 100%;
  height: 200px;
}

// 按钮骨架
.skeleton-button {
  @extend .skeleton-base;
  display: inline-block;
  border-radius: $border-radius-base;

  &.skeleton-button-sm {
    width: 60px;
    height: 28px;
  }

  &.skeleton-button-md {
    width: 80px;
    height: 36px;
  }

  &.skeleton-button-lg {
    width: 100px;
    height: 44px;
  }
}

// 骨架加载动画
@keyframes skeleton-loading {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}
</style>
