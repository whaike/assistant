<template>
  <div class="family-list-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <button class="back-btn" @click="goBack">
        <span class="back-icon">←</span>
      </button>
      <h2>我的家庭</h2>
      <button class="add-btn" @click="showJoinModal">
        <span>➕</span>
      </button>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <!-- 家庭列表 -->
    <div v-else class="content-container">
      <div class="current-family-card" v-if="currentFamily">
        <div class="card-header">
          <span class="header-label">当前家庭</span>
          <span class="current-badge">当前</span>
        </div>
        <div class="family-item">
          <div class="family-icon">🏠</div>
          <div class="family-info">
            <h3>{{ currentFamily.family_name }}</h3>
            <div class="family-meta">
              <span class="role-badge" :class="`role-${currentFamily.my_role}`">
                {{ getRoleText(currentFamily.my_role) }}
              </span>
              <span class="member-count">{{ currentFamily.member_count }}位成员</span>
            </div>
          </div>
          <button class="info-btn" @click="goToFamilyInfo">
            ℹ️
          </button>
        </div>
      </div>

      <div class="other-families" v-if="otherFamilies.length > 0">
        <div class="section-header">
          <h3>其他家庭</h3>
        </div>
        <div
          v-for="family in otherFamilies"
          :key="family.family_id"
          class="family-card"
          @click="handleSwitchFamily(family)"
        >
          <div class="family-item">
            <div class="family-icon">🏠</div>
            <div class="family-info">
              <h3>{{ family.family_name }}</h3>
              <div class="family-meta">
                <span class="role-badge" :class="`role-${family.my_role}`">
                  {{ getRoleText(family.my_role) }}
                </span>
                <span class="member-count">{{ family.member_count }}位成员</span>
              </div>
            </div>
            <span class="switch-arrow">→</span>
          </div>
        </div>
      </div>

      <div class="empty-state" v-if="families.length === 1">
        <span class="empty-icon">👥</span>
        <p>您还没有加入其他家庭</p>
        <p class="empty-tip">使用邀请码加入家人的账本</p>
      </div>

      <!-- 操作按钮 -->
      <div class="action-buttons">
        <button class="btn btn-outline btn-block" @click="showCreateFamilyModal">
          <span>➕</span>
          创建新家庭
        </button>
        <button class="btn btn-primary btn-block" @click="goToJoinFamily">
          <span>🎫</span>
          使用邀请码加入家庭
        </button>
      </div>
    </div>

    <!-- 创建家庭弹窗 -->
    <div v-if="createModalVisible" class="modal-overlay" @click="closeCreateModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>创建新家庭</h3>
          <button class="close-btn" @click="closeCreateModal">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label for="family-name">家庭名称</label>
            <input
              id="family-name"
              v-model="newFamilyName"
              type="text"
              placeholder="如：我们的小家"
              class="form-input"
              maxlength="20"
            />
            <p class="form-hint">创建后，您将成为该家庭的创建者，拥有完全管理权限</p>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeCreateModal">取消</button>
          <button
            class="btn btn-primary"
            @click="handleCreateFamily"
            :disabled="creating || !newFamilyName.trim()"
          >
            {{ creating ? '创建中...' : '创建' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 加入家庭快速弹窗 -->
    <div v-if="joinModalVisible" class="modal-overlay" @click="closeJoinModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>加入家庭</h3>
          <button class="close-btn" @click="closeJoinModal">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label for="quick-invite-code">邀请码</label>
            <input
              id="quick-invite-code"
              v-model="quickInviteCode"
              type="text"
              placeholder="请输入6位邀请码"
              maxlength="6"
              class="form-input"
              style="text-align: center; font-size: 18px; letter-spacing: 2px; text-transform: uppercase;"
            />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeJoinModal">取消</button>
          <button
            class="btn btn-primary"
            @click="handleQuickJoin"
            :disabled="quickJoining || quickInviteCode.length !== 6"
          >
            {{ quickJoining ? '加入中...' : '加入' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store'
import { joinFamily } from '@/api/family.js'
import { showToast } from '@/utils/toast.js'

const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const families = ref([])
const joining = ref(false)
const inviteCode = ref('')
const joinModalVisible = ref(false)
const quickInviteCode = ref('')
const quickJoining = ref(false)
const createModalVisible = ref(false)
const newFamilyName = ref('')
const creating = ref(false)

// 当前家庭
const currentFamily = computed(() => {
  return families.value.find(f => f.is_current) || null
})

// 其他家庭
const otherFamilies = computed(() => {
  return families.value.filter(f => !f.is_current)
})

// 获取角色文本
const getRoleText = (role) => {
  const roleMap = {
    owner: '创建者',
    admin: '管理员',
    adult: '成员',
    child: '子女'
  }
  return roleMap[role] || role
}

// 返回
const goBack = () => {
  router.back()
}

// 跳转到加入页面
const goToJoinFamily = () => {
  router.push('/join-family')
}

// 跳转到家庭信息
const goToFamilyInfo = () => {
  router.push('/family-info')
}

// 加载家庭列表
const loadFamilies = async () => {
  loading.value = true
  try {
    const result = await userStore.fetchFamilies()
    families.value = result.families || []
  } catch (error) {
    console.error('加载家庭列表失败:', error)
    showToast('加载失败', 'error')
  } finally {
    loading.value = false
  }
}

// 切换家庭
const handleSwitchFamily = async (family) => {
  if (confirm(`确定切换到"${family.family_name}"吗？`)) {
    try {
      await userStore.switchFamily(family.family_id)
      showToast('切换成功', 'success')
      // 刷新页面数据
      setTimeout(() => {
        router.push('/index')
      }, 500)
    } catch (error) {
      console.error('切换家庭失败:', error)
      showToast(error.message || '切换失败', 'error')
    }
  }
}

// 显示快速加入弹窗
const showJoinModal = () => {
  quickInviteCode.value = ''
  joinModalVisible.value = true
}

// 关闭快速加入弹窗
const closeJoinModal = () => {
  joinModalVisible.value = false
}

// 快速加入
const handleQuickJoin = async () => {
  if (quickInviteCode.value.length !== 6) {
    showToast('请输入6位邀请码', 'warning')
    return
  }

  quickJoining.value = true
  try {
    await joinFamily(quickInviteCode.value.toUpperCase())
    showToast('加入成功！', 'success')
    closeJoinModal()
    // 重新加载家庭列表
    loadFamilies()
  } catch (error) {
    console.error('加入失败:', error)
    showToast(error.message || '加入失败，请检查邀请码', 'error')
  } finally {
    quickJoining.value = false
  }
}

// 处理输入
const handleInput = (e) => {
  inviteCode.value = e.target.value.toUpperCase()
}

// 显示创建家庭弹窗
const showCreateFamilyModal = () => {
  newFamilyName.value = ''
  createModalVisible.value = true
}

// 关闭创建家庭弹窗
const closeCreateModal = () => {
  createModalVisible.value = false
  newFamilyName.value = ''
}

// 创建家庭
const handleCreateFamily = async () => {
  if (!newFamilyName.value.trim()) {
    showToast('请输入家庭名称', 'warning')
    return
  }

  creating.value = true
  try {
    // 注意：后端可能没有单独的创建家庭接口
    // 目前的设计是注册时自动创建
    // 这里我们模拟一个提示
    showToast('创建家庭功能暂未开放，每个用户注册时会自动创建一个家庭', 'info')
    closeCreateModal()
    
    // TODO: 如果后端添加了创建家庭接口，在这里调用
    // const result = await createFamily({ name: newFamilyName.value })
    // showToast('创建成功！', 'success')
    // loadFamilies()
  } catch (error) {
    console.error('创建家庭失败:', error)
    showToast(error.message || '创建失败', 'error')
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadFamilies()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.family-list-page {
  min-height: 100vh;
  background-color: $bg-color-grey;
  padding-bottom: $spacing-lg;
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

  .back-btn,
  .add-btn {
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
  }

  .back-icon {
    font-size: 20px;
  }
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: $spacing-xl;
  color: $text-color-grey;

  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid $border-color;
    border-top: 3px solid $primary-color;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: $spacing-sm;
  }
}

.content-container {
  padding: $spacing-md;
}

.current-family-card {
  margin-bottom: $spacing-md;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: $spacing-xs;

    .header-label {
      font-size: $font-size-xs;
      color: $text-color-grey;
      font-weight: 600;
    }

    .current-badge {
      background-color: $primary-color;
      color: white;
      padding: 2px 8px;
      border-radius: 10px;
      font-size: $font-size-xs;
      font-weight: 600;
    }
  }
}

.family-card {
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-sm;
  margin-bottom: $spacing-xs;
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    box-shadow: $shadow-base;
    transform: translateY(-2px);
  }

  &:active {
    transform: translateY(0);
  }
}

.family-item {
  display: flex;
  align-items: center;
  gap: $spacing-sm;
  padding: $spacing-md;

  .family-icon {
    font-size: 40px;
    flex-shrink: 0;
  }

  .family-info {
    flex: 1;

    h3 {
      font-size: $font-size-base;
      color: $text-color;
      margin: 0 0 $spacing-xs 0;
    }

    .family-meta {
      display: flex;
      align-items: center;
      gap: $spacing-xs;

      .role-badge {
        font-size: $font-size-xs;
        padding: 2px 8px;
        border-radius: 10px;
        font-weight: 600;

        &.role-owner {
          background-color: rgba(255, 193, 7, 0.2);
          color: #f57c00;
        }

        &.role-admin {
          background-color: rgba(33, 150, 243, 0.2);
          color: #1976d2;
        }

        &.role-adult, &.role-member {
          background-color: rgba(76, 175, 80, 0.2);
          color: #388e3c;
        }
      }

      .member-count {
        font-size: $font-size-xs;
        color: $text-color-grey;
      }
    }
  }

  .info-btn,
  .switch-arrow {
    font-size: 20px;
    color: $text-color-grey;
    flex-shrink: 0;
  }

  .info-btn {
    background: none;
    border: none;
    cursor: pointer;
    padding: $spacing-xs;
    border-radius: $border-radius-circle;
    transition: background-color 0.2s ease;

    &:hover {
      background-color: $bg-color-grey;
    }
  }
}

.other-families {
  .section-header {
    margin-bottom: $spacing-sm;

    h3 {
      font-size: $font-size-sm;
      color: $text-color-grey;
      margin: 0;
      font-weight: 600;
    }
  }
}

.empty-state {
  text-align: center;
  padding: $spacing-xl;
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-sm;
  margin-bottom: $spacing-md;

  .empty-icon {
    font-size: 64px;
    display: block;
    margin-bottom: $spacing-sm;
    opacity: 0.5;
  }

  p {
    font-size: $font-size-sm;
    color: $text-color;
    margin: $spacing-xs 0;

    &.empty-tip {
      font-size: $font-size-xs;
      color: $text-color-grey;
    }
  }
}

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: $spacing-sm;
  
  .btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: $spacing-xs;
    padding: $spacing-md $spacing-lg;
    border: none;
    border-radius: $border-radius-base;
    font-size: $font-size-sm;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;

    &.btn-block {
      width: 100%;
    }

    &.btn-primary {
      background-color: $primary-color;
      color: white;

      &:hover {
        background-color: darken($primary-color, 5%);
        transform: translateY(-2px);
        box-shadow: $shadow-base;
      }

      &:active {
        transform: translateY(0);
      }
    }
    
    &.btn-outline {
      background-color: transparent;
      color: $primary-color;
      border: 2px solid $primary-color;

      &:hover {
        background-color: rgba($primary-color, 0.1);
        transform: translateY(-2px);
        box-shadow: $shadow-base;
      }

      &:active {
        transform: translateY(0);
      }
    }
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
  padding: $spacing-md;

  .modal-content {
    background-color: $card-bg;
    border-radius: $border-radius-base;
    box-shadow: $shadow-lg;
    max-width: 500px;
    width: 100%;
  }
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: $spacing-md;
  border-bottom: 1px solid $border-color;

  h3 {
    font-size: $font-size-base;
    color: $text-color;
    margin: 0;
  }

  .close-btn {
    background: none;
    border: none;
    font-size: 24px;
    color: $text-color-grey;
    cursor: pointer;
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

.modal-body {
  padding: $spacing-md;

  .form-group {
    margin-bottom: 0;

    label {
      display: block;
      font-size: $font-size-sm;
      color: $text-color;
      margin-bottom: $spacing-xs;
      font-weight: 500;
    }

    .form-input {
      width: 100%;
      padding: $spacing-sm;
      border: 1px solid $border-color;
      border-radius: $border-radius-sm;
      font-size: $font-size-sm;
      background-color: $bg-color;
      color: $text-color;
      transition: border-color 0.2s ease;

      &:focus {
        outline: none;
        border-color: $primary-color;
        box-shadow: 0 0 0 2px rgba($primary-color, 0.2);
      }
    }
    
    .form-hint {
      font-size: $font-size-xs;
      color: $text-color-grey;
      margin-top: $spacing-xs;
      margin-bottom: 0;
    }
  }
}

.modal-footer {
  display: flex;
  gap: $spacing-sm;
  justify-content: flex-end;
  padding: $spacing-md;
  border-top: 1px solid $border-color;

  .btn {
    padding: $spacing-sm $spacing-md;
    border: none;
    border-radius: $border-radius-sm;
    font-size: $font-size-sm;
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

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}
</style>
