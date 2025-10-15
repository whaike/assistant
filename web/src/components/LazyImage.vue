<template>
  <div class="lazy-image" :style="containerStyle">
    <transition name="fade">
      <img
        v-if="loaded"
        :src="currentSrc"
        :alt="alt"
        :class="['lazy-image__img', { 'lazy-image__img--loaded': loaded }]"
        @load="onLoad"
        @error="onError"
      />
    </transition>

    <!-- 占位符 -->
    <div v-if="!loaded && !error" class="lazy-image__placeholder">
      <div v-if="showSkeleton" class="lazy-image__skeleton"></div>
      <img v-else-if="placeholder" :src="placeholder" class="lazy-image__placeholder-img" alt="" />
      <div v-else class="lazy-image__default-placeholder">
        <span class="placeholder-icon">🖼️</span>
      </div>
    </div>

    <!-- 错误状态 -->
    <div v-if="error" class="lazy-image__error">
      <span class="error-icon">⚠️</span>
      <span class="error-text">加载失败</span>
      <button v-if="retryable" class="retry-btn" @click="retry">
        重试
      </button>
    </div>

    <!-- 加载进度 -->
    <div v-if="loading && showProgress" class="lazy-image__progress">
      <div class="progress-ring">
        <svg viewBox="0 0 36 36">
          <circle cx="18" cy="18" r="16" fill="none" stroke="#e5e5e5" stroke-width="2" />
          <circle
            cx="18"
            cy="18"
            r="16"
            fill="none"
            stroke="#07c160"
            stroke-width="2"
            :stroke-dasharray="`${progress}, 100`"
            transform="rotate(-90 18 18)"
          />
        </svg>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'

const props = defineProps({
  // 图片源
  src: {
    type: String,
    required: true
  },
  // 占位图
  placeholder: {
    type: String,
    default: ''
  },
  // 替代文本
  alt: {
    type: String,
    default: ''
  },
  // 宽度
  width: {
    type: [String, Number],
    default: '100%'
  },
  // 高度
  height: {
    type: [String, Number],
    default: 'auto'
  },
  // 是否懒加载
  lazy: {
    type: Boolean,
    default: true
  },
  // 根元素margin（用于IntersectionObserver）
  rootMargin: {
    type: String,
    default: '50px'
  },
  // 是否显示骨架屏
  showSkeleton: {
    type: Boolean,
    default: true
  },
  // 是否显示进度
  showProgress: {
    type: Boolean,
    default: false
  },
  // 是否可重试
  retryable: {
    type: Boolean,
    default: true
  },
  // 最大重试次数
  maxRetries: {
    type: Number,
    default: 3
  }
})

const emit = defineEmits(['load', 'error'])

const loaded = ref(false)
const loading = ref(false)
const error = ref(false)
const progress = ref(0)
const retryCount = ref(0)
const currentSrc = ref('')
const imageRef = ref(null)
let observer = null

const containerStyle = computed(() => ({
  width: typeof props.width === 'number' ? `${props.width}px` : props.width,
  height: typeof props.height === 'number' ? `${props.height}px` : props.height
}))

// 加载图片
const loadImage = () => {
  if (loading.value || loaded.value) return

  loading.value = true
  error.value = false
  currentSrc.value = props.src

  // 如果需要进度，使用XMLHttpRequest
  if (props.showProgress) {
    loadImageWithProgress()
  }
}

// 带进度的图片加载
const loadImageWithProgress = () => {
  const xhr = new XMLHttpRequest()
  xhr.open('GET', props.src, true)
  xhr.responseType = 'blob'

  xhr.onprogress = (e) => {
    if (e.lengthComputable) {
      progress.value = (e.loaded / e.total) * 100
    }
  }

  xhr.onload = () => {
    if (xhr.status === 200) {
      const blob = xhr.response
      currentSrc.value = URL.createObjectURL(blob)
      progress.value = 100
    } else {
      onError()
    }
  }

  xhr.onerror = () => {
    onError()
  }

  xhr.send()
}

// 图片加载成功
const onLoad = () => {
  loaded.value = true
  loading.value = false
  error.value = false
  emit('load')
}

// 图片加载失败
const onError = () => {
  loaded.value = false
  loading.value = false
  error.value = true
  emit('error')
}

// 重试加载
const retry = () => {
  if (retryCount.value < props.maxRetries) {
    retryCount.value++
    loaded.value = false
    error.value = false
    loadImage()
  }
}

// 设置IntersectionObserver
const setupObserver = (el) => {
  if (!props.lazy || !('IntersectionObserver' in window)) {
    loadImage()
    return
  }

  observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          loadImage()
          observer.unobserve(entry.target)
        }
      })
    },
    {
      rootMargin: props.rootMargin
    }
  )

  observer.observe(el)
}

onMounted(() => {
  const el = imageRef.value?.$el || imageRef.value
  if (el) {
    setupObserver(el)
  } else if (!props.lazy) {
    loadImage()
  }
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
  }
  // 释放blob URL
  if (currentSrc.value && currentSrc.value.startsWith('blob:')) {
    URL.revokeObjectURL(currentSrc.value)
  }
})

// 监听src变化
watch(() => props.src, () => {
  loaded.value = false
  error.value = false
  retryCount.value = 0
  loadImage()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.lazy-image {
  position: relative;
  overflow: hidden;
  background-color: $bg-color-grey;
  border-radius: $border-radius-sm;

  &__img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    opacity: 0;
    transition: opacity 0.3s ease;

    &--loaded {
      opacity: 1;
    }
  }

  &__placeholder,
  &__error {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    background-color: $bg-color-grey;
  }

  &__skeleton {
    width: 100%;
    height: 100%;
    background: linear-gradient(
      90deg,
      $bg-color-grey 0%,
      #e0e0e0 20%,
      $bg-color-grey 40%,
      $bg-color-grey 100%
    );
    background-size: 200% 100%;
    animation: skeleton-loading 1.5s ease-in-out infinite;
  }

  &__placeholder-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    opacity: 0.5;
  }

  &__default-placeholder {
    .placeholder-icon {
      font-size: 48px;
      opacity: 0.3;
    }
  }

  &__error {
    background-color: rgba($danger-color, 0.1);

    .error-icon {
      font-size: 32px;
      margin-bottom: $spacing-xs;
    }

    .error-text {
      font-size: $font-size-xs;
      color: $text-color-grey;
      margin-bottom: $spacing-sm;
    }

    .retry-btn {
      padding: 4px 12px;
      background-color: $primary-color;
      color: white;
      border: none;
      border-radius: $border-radius-sm;
      font-size: $font-size-xs;
      cursor: pointer;
      transition: background-color 0.2s ease;

      &:hover {
        background-color: darken($primary-color, 5%);
      }
    }
  }

  &__progress {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 36px;
    height: 36px;

    .progress-ring {
      width: 100%;
      height: 100%;

      svg {
        width: 100%;
        height: 100%;
      }

      circle {
        transition: stroke-dasharray 0.3s ease;
      }
    }
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

@keyframes skeleton-loading {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}
</style>
