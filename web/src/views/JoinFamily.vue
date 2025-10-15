<template>
  <div class="join-family-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <button class="back-btn" @click="goBack">
        <span class="back-icon">←</span>
      </button>
      <h2>加入家庭</h2>
      <div class="header-space"></div>
    </div>

    <!-- 加入表单 -->
    <div class="content-container">
      <div class="join-card">
        <div class="join-icon">🏠</div>
        <h3>输入邀请码加入家庭账本</h3>
        <p class="join-tip">向家庭创建者获取邀请码，即可加入家庭账本，共同管理财务</p>

        <div class="form-group">
          <label for="invite-code">邀请码</label>
          <input
            id="invite-code"
            v-model="inviteCode"
            type="text"
            placeholder="请输入6位邀请码"
            maxlength="6"
            class="form-input invite-code-input"
            @input="handleInput"
          />
        </div>

        <button
          class="btn btn-primary btn-block btn-large"
          @click="handleJoin"
          :disabled="joining || inviteCode.length !== 6"
        >
          {{ joining ? '加入中...' : '加入家庭' }}
        </button>
      </div>

      <!-- 说明 -->
      <div class="info-section">
        <h4>💡 加入家庭后您可以：</h4>
        <ul class="info-list">
          <li>✅ 查看家庭的所有账单记录</li>
          <li>✅ 添加收入和支出记录</li>
          <li>✅ 查看家庭的预算和统计</li>
          <li>✅ 参与家庭财务管理</li>
        </ul>
      </div>

      <div class="info-section">
        <h4>🔒 隐私说明：</h4>
        <ul class="info-list">
          <li>• 加入家庭后，家庭成员可以查看您的记账记录</li>
          <li>• 您的个人家庭账本仍然独立存在</li>
          <li>• 可以随时在多个家庭之间切换</li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store'
import { joinFamily } from '@/api/family.js'
import { showToast } from '@/utils/toast.js'

const router = useRouter()
const userStore = useUserStore()

const inviteCode = ref('')
const joining = ref(false)

// 返回
const goBack = () => {
  router.back()
}

// 处理输入（转大写）
const handleInput = (e) => {
  inviteCode.value = e.target.value.toUpperCase()
}

// 加入家庭
const handleJoin = async () => {
  if (inviteCode.value.length !== 6) {
    showToast('请输入6位邀请码', 'warning')
    return
  }

  joining.value = true
  try {
    const result = await joinFamily(inviteCode.value)
    showToast('加入家庭成功！', 'success')
    
    // 延迟跳转，让用户看到成功提示
    setTimeout(() => {
      // 跳转到家庭列表或首页
      router.push('/mine')
    }, 1500)
  } catch (error) {
    console.error('加入家庭失败:', error)
    showToast(error.message || '加入失败，请检查邀请码', 'error')
  } finally {
    joining.value = false
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.join-family-page {
  min-height: 100vh;
  background-color: $bg-color-grey;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: $spacing-md;
  background-color: $card-bg;
  box-shadow: $shadow-sm;

  h2 {
    flex: 1;
    text-align: center;
    font-size: $font-size-lg;
    color: $text-color;
    margin: 0;
  }

  .back-btn {
    background: none;
    border: none;
    font-size: $font-size-xl;
    color: $text-color;
    cursor: pointer;
    padding: $spacing-xs;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: $border-radius-circle;
    transition: background-color 0.2s ease;

    &:hover {
      background-color: $bg-color-grey;
    }

    .back-icon {
      font-size: 20px;
    }
  }

  .header-space {
    width: 32px;
  }
}

.content-container {
  padding: $spacing-md;
}

.join-card {
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-sm;
  padding: $spacing-xl;
  text-align: center;
  margin-bottom: $spacing-md;

  .join-icon {
    font-size: 64px;
    margin-bottom: $spacing-md;
  }

  h3 {
    font-size: $font-size-lg;
    color: $text-color;
    margin: 0 0 $spacing-sm 0;
  }

  .join-tip {
    font-size: $font-size-xs;
    color: $text-color-grey;
    margin: 0 0 $spacing-xl 0;
    line-height: 1.6;
  }

  .form-group {
    margin-bottom: $spacing-lg;
    text-align: left;

    label {
      display: block;
      font-size: $font-size-sm;
      color: $text-color;
      margin-bottom: $spacing-xs;
      font-weight: 500;
    }

    .invite-code-input {
      text-align: center;
      font-size: $font-size-xl;
      font-weight: 600;
      letter-spacing: 4px;
      font-family: monospace;
      text-transform: uppercase;
    }
  }

  .form-input {
    width: 100%;
    padding: $spacing-md;
    border: 2px solid $border-color;
    border-radius: $border-radius-base;
    font-size: $font-size-base;
    background-color: $bg-color;
    color: $text-color;
    transition: all 0.2s ease;

    &:focus {
      outline: none;
      border-color: $primary-color;
      box-shadow: 0 0 0 3px rgba($primary-color, 0.2);
    }

    &::placeholder {
      color: $text-color-placeholder;
    }
  }

  .btn {
    padding: $spacing-md $spacing-lg;
    border: none;
    border-radius: $border-radius-base;
    font-size: $font-size-base;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;

    &.btn-block {
      width: 100%;
    }

    &.btn-large {
      padding: $spacing-md $spacing-lg;
      font-size: $font-size-base;
    }

    &.btn-primary {
      background-color: $primary-color;
      color: white;

      &:hover:not(:disabled) {
        background-color: darken($primary-color, 5%);
        transform: translateY(-2px);
        box-shadow: $shadow-base;
      }

      &:active:not(:disabled) {
        transform: translateY(0);
      }

      &:disabled {
        background-color: $text-color-grey;
        cursor: not-allowed;
        opacity: 0.6;
      }
    }
  }
}

.info-section {
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-sm;
  padding: $spacing-md;
  margin-bottom: $spacing-md;

  h4 {
    font-size: $font-size-sm;
    color: $text-color;
    margin: 0 0 $spacing-sm 0;
  }

  .info-list {
    list-style: none;
    padding: 0;
    margin: 0;

    li {
      font-size: $font-size-xs;
      color: $text-color-grey;
      padding: $spacing-xs 0;
      line-height: 1.6;

      &:not(:last-child) {
        border-bottom: 1px solid $bg-color-grey;
      }
    }
  }
}
</style>

