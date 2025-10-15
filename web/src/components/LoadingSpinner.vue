<template>
  <div class="loading-spinner" :class="[`loading-${size}`, `loading-${type}`]">
    <!-- 圆形加载器 -->
    <div v-if="type === 'circle'" class="spinner-circle">
      <div class="spinner-circle-path"></div>
    </div>

    <!-- 点加载器 -->
    <div v-else-if="type === 'dots'" class="spinner-dots">
      <span class="dot"></span>
      <span class="dot"></span>
      <span class="dot"></span>
    </div>

    <!-- 波浪加载器 -->
    <div v-else-if="type === 'wave'" class="spinner-wave">
      <span class="wave-bar"></span>
      <span class="wave-bar"></span>
      <span class="wave-bar"></span>
      <span class="wave-bar"></span>
      <span class="wave-bar"></span>
    </div>

    <!-- 脉冲加载器 -->
    <div v-else-if="type === 'pulse'" class="spinner-pulse"></div>

    <!-- 旋转方块 -->
    <div v-else-if="type === 'cube'" class="spinner-cube">
      <div class="cube1"></div>
      <div class="cube2"></div>
    </div>

    <!-- 默认加载器 -->
    <div v-else class="spinner-default"></div>

    <!-- 加载文本 -->
    <p v-if="text" class="loading-text">{{ text }}</p>
  </div>
</template>

<script setup>
const props = defineProps({
  // 加载器类型：circle, dots, wave, pulse, cube, default
  type: {
    type: String,
    default: 'circle'
  },
  // 尺寸：small, medium, large
  size: {
    type: String,
    default: 'medium'
  },
  // 加载文本
  text: {
    type: String,
    default: ''
  },
  // 颜色
  color: {
    type: String,
    default: '#07c160'
  }
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.loading-spinner {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: $spacing-sm;

  // 尺寸
  &.loading-small {
    .spinner-circle { width: 20px; height: 20px; }
    .spinner-dots .dot { width: 6px; height: 6px; }
    .spinner-wave .wave-bar { width: 3px; height: 20px; }
    .spinner-pulse { width: 20px; height: 20px; }
    .spinner-cube { width: 20px; height: 20px; }
    .spinner-default { width: 20px; height: 20px; }
  }

  &.loading-medium {
    .spinner-circle { width: 32px; height: 32px; }
    .spinner-dots .dot { width: 8px; height: 8px; }
    .spinner-wave .wave-bar { width: 4px; height: 32px; }
    .spinner-pulse { width: 32px; height: 32px; }
    .spinner-cube { width: 32px; height: 32px; }
    .spinner-default { width: 32px; height: 32px; }
  }

  &.loading-large {
    .spinner-circle { width: 48px; height: 48px; }
    .spinner-dots .dot { width: 12px; height: 12px; }
    .spinner-wave .wave-bar { width: 6px; height: 48px; }
    .spinner-pulse { width: 48px; height: 48px; }
    .spinner-cube { width: 48px; height: 48px; }
    .spinner-default { width: 48px; height: 48px; }
  }

  .loading-text {
    color: $text-color-grey;
    font-size: $font-size-sm;
    margin: 0;
  }
}

// 圆形加载器
.spinner-circle {
  position: relative;
  
  .spinner-circle-path {
    width: 100%;
    height: 100%;
    border: 3px solid $border-color;
    border-top: 3px solid $primary-color;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }
}

// 点加载器
.spinner-dots {
  display: flex;
  gap: 6px;
  
  .dot {
    border-radius: 50%;
    background-color: $primary-color;
    animation: dotPulse 1.4s infinite ease-in-out both;

    &:nth-child(1) { animation-delay: -0.32s; }
    &:nth-child(2) { animation-delay: -0.16s; }
  }
}

// 波浪加载器
.spinner-wave {
  display: flex;
  gap: 4px;
  align-items: center;
  
  .wave-bar {
    background-color: $primary-color;
    border-radius: 2px;
    animation: waveStretch 1.2s infinite ease-in-out;

    &:nth-child(1) { animation-delay: -1.2s; }
    &:nth-child(2) { animation-delay: -1.1s; }
    &:nth-child(3) { animation-delay: -1.0s; }
    &:nth-child(4) { animation-delay: -0.9s; }
    &:nth-child(5) { animation-delay: -0.8s; }
  }
}

// 脉冲加载器
.spinner-pulse {
  background-color: $primary-color;
  border-radius: 50%;
  animation: pulse 1.2s infinite ease-in-out;
}

// 旋转方块
.spinner-cube {
  position: relative;
  transform: rotateZ(45deg);

  .cube1,
  .cube2 {
    position: absolute;
    width: 50%;
    height: 50%;
    background-color: $primary-color;
    animation: cubeFold 2.4s infinite linear both;
  }

  .cube2 {
    transform: scale(1.1) rotateZ(90deg);
    animation-delay: -1.2s;
  }
}

// 默认加载器
.spinner-default {
  border: 3px solid rgba($primary-color, 0.2);
  border-radius: 50%;
  border-top: 3px solid $primary-color;
  animation: spin 1s linear infinite;
}

// 动画定义
@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

@keyframes dotPulse {
  0%, 80%, 100% {
    transform: scale(0);
    opacity: 0.5;
  }
  40% {
    transform: scale(1);
    opacity: 1;
  }
}

@keyframes waveStretch {
  0%, 40%, 100% {
    transform: scaleY(0.4);
  }
  20% {
    transform: scaleY(1);
  }
}

@keyframes pulse {
  0%, 100% {
    transform: scale(0);
    opacity: 0.5;
  }
  50% {
    transform: scale(1);
    opacity: 1;
  }
}

@keyframes cubeFold {
  0%, 10% {
    transform: perspective(140px) rotateX(-180deg);
    opacity: 0;
  }
  25%, 75% {
    transform: perspective(140px) rotateX(0deg);
    opacity: 1;
  }
  90%, 100% {
    transform: perspective(140px) rotateY(180deg);
    opacity: 0;
  }
}
</style>
