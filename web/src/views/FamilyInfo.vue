<template>
  <div class="family-info-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <button class="back-btn" @click="goBack">
        <span class="back-icon">←</span>
      </button>
      <h2>家庭信息</h2>
      <div class="header-space"></div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <!-- 家庭信息卡片 -->
    <div v-else-if="familyInfo" class="content-container">
      <div class="family-card">
        <div class="family-header">
          <div class="family-icon">🏠</div>
          <div class="family-details">
            <h3>{{ familyInfo.name }}</h3>
            <p class="family-created">创建于 {{ formatDate(familyInfo.created_at) }}</p>
          </div>
          <button class="edit-btn" @click="showEditModal" v-if="isCreator">
            ✏️
          </button>
        </div>

        <div class="family-stats">
          <div class="stat-item">
            <span class="stat-label">成员数</span>
            <span class="stat-value">{{ members.length }}</span>
          </div>
          <div class="stat-item">
            <span class="stat-label">本月支出</span>
            <span class="stat-value">¥0</span>
          </div>
        </div>
      </div>

      <!-- 成员列表 -->
      <div class="members-section">
        <div class="section-header">
          <h3>家庭成员</h3>
          <button class="invite-btn" @click="showInviteModal" v-if="isCreator">
            <span>➕</span>
            邀请成员
          </button>
        </div>

        <div class="members-list">
          <div
            v-for="member in members"
            :key="member.user_id"
            class="member-item"
          >
            <div class="member-avatar">
              <span class="avatar-icon">👤</span>
            </div>
            <div class="member-info">
              <span class="member-name">{{ member.nickname || member.username }}</span>
              <span class="member-role" :class="`role-${member.role}`">
                {{ getRoleText(member.role) }}
              </span>
            </div>
            <div class="member-actions" v-if="isCreator && member.user_id !== userStore.id">
              <button class="action-btn" @click="showRoleModal(member)">
                角色
              </button>
              <button class="action-btn danger" @click="handleRemoveMember(member)">
                移除
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 编辑家庭信息弹窗 -->
    <div v-if="editModalVisible" class="modal-overlay" @click="closeEditModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>编辑家庭信息</h3>
          <button class="close-btn" @click="closeEditModal">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>家庭名称</label>
            <input
              v-model="editForm.name"
              type="text"
              placeholder="请输入家庭名称"
              class="form-input"
            />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeEditModal">取消</button>
          <button class="btn btn-primary" @click="handleUpdateFamily" :disabled="updating">
            {{ updating ? '保存中...' : '保存' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 邀请成员弹窗 -->
    <div v-if="inviteModalVisible" class="modal-overlay" @click="closeInviteModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>邀请成员</h3>
          <button class="close-btn" @click="closeInviteModal">×</button>
        </div>
        <div class="modal-body">
          <div class="invite-code-container">
            <p class="invite-tip">分享以下邀请码给家人：</p>
            <div class="invite-code">
              <span class="code-text">{{ inviteCode }}</span>
              <button class="copy-btn" @click="copyInviteCode">
                {{ copied ? '✅ 已复制' : '📋 复制' }}
              </button>
            </div>
            <p class="invite-hint">家人注册后，在"我的 → 加入家庭"中输入此邀请码即可加入</p>
            
            <!-- 分享方式 -->
            <div class="share-options">
              <h4>分享方式：</h4>
              <button class="share-btn" @click="shareViaMessage">
                <span class="share-icon">💬</span>
                <span>短信/微信分享</span>
              </button>
              <button class="share-btn" @click="shareViaText">
                <span class="share-icon">📝</span>
                <span>复制分享文案</span>
              </button>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-primary btn-block" @click="closeInviteModal">
            完成
          </button>
        </div>
      </div>
    </div>

    <!-- 修改角色弹窗 -->
    <div v-if="roleModalVisible" class="modal-overlay" @click="closeRoleModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>修改成员角色</h3>
          <button class="close-btn" @click="closeRoleModal">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>成员：{{ currentMember?.nickname || currentMember?.username }}</label>
            <select v-model="selectedRole" class="form-select">
              <option value="admin">管理员</option>
              <option value="member">普通成员</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-secondary" @click="closeRoleModal">取消</button>
          <button class="btn btn-primary" @click="handleUpdateRole" :disabled="updating">
            {{ updating ? '保存中...' : '保存' }}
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
import {
  getFamilyInfo,
  updateFamilyInfo,
  getFamilyMembers,
  generateInviteCode,
  removeFamilyMember,
  updateMemberRole
} from '@/api/family.js'
import { showToast } from '@/utils/toast.js'

const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const updating = ref(false)
const familyInfo = ref(null)
const members = ref([])
const editModalVisible = ref(false)
const inviteModalVisible = ref(false)
const roleModalVisible = ref(false)
const inviteCode = ref('')
const copied = ref(false)
const currentMember = ref(null)
const selectedRole = ref('')

const editForm = ref({
  name: ''
})

// 是否是创建者
const isCreator = computed(() => {
  if (!familyInfo.value || !userStore.id) return false
  return familyInfo.value.creator_id === userStore.id
})

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN')
}

// 获取角色文本
const getRoleText = (role) => {
  const roleMap = {
    creator: '创建者',
    admin: '管理员',
    member: '成员'
  }
  return roleMap[role] || role
}

// 返回
const goBack = () => {
  router.back()
}

// 加载数据
const loadData = async () => {
  loading.value = true
  try {
    const [family, memberList] = await Promise.all([
      getFamilyInfo(),
      getFamilyMembers()
    ])
    familyInfo.value = family
    members.value = memberList || []
  } catch (error) {
    console.error('加载家庭信息失败:', error)
    showToast('加载失败', 'error')
  } finally {
    loading.value = false
  }
}

// 显示编辑弹窗
const showEditModal = () => {
  editForm.value.name = familyInfo.value.name
  editModalVisible.value = true
}

// 关闭编辑弹窗
const closeEditModal = () => {
  editModalVisible.value = false
}

// 更新家庭信息
const handleUpdateFamily = async () => {
  if (!editForm.value.name.trim()) {
    showToast('请输入家庭名称', 'warning')
    return
  }

  updating.value = true
  try {
    await updateFamilyInfo({ name: editForm.value.name })
    showToast('更新成功', 'success')
    familyInfo.value.name = editForm.value.name
    closeEditModal()
  } catch (error) {
    console.error('更新失败:', error)
    showToast(error.message || '更新失败', 'error')
  } finally {
    updating.value = false
  }
}

// 显示邀请弹窗
const showInviteModal = async () => {
  try {
    const result = await generateInviteCode()
    inviteCode.value = result.invite_code
    inviteModalVisible.value = true
    copied.value = false
  } catch (error) {
    console.error('生成邀请码失败:', error)
    showToast(error.message || '生成邀请码失败', 'error')
  }
}

// 关闭邀请弹窗
const closeInviteModal = () => {
  inviteModalVisible.value = false
  inviteCode.value = ''
}

// 复制邀请码
const copyInviteCode = async () => {
  try {
    await navigator.clipboard.writeText(inviteCode.value)
    copied.value = true
    showToast('✅ 已复制邀请码', 'success')
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (error) {
    // 降级方案：使用传统方法复制
    const textArea = document.createElement('textarea')
    textArea.value = inviteCode.value
    document.body.appendChild(textArea)
    textArea.select()
    try {
      document.execCommand('copy')
      copied.value = true
      showToast('✅ 已复制邀请码', 'success')
    } catch (err) {
      showToast('❌ 复制失败，请手动复制', 'error')
    }
    document.body.removeChild(textArea)
  }
}

// 通过短信/微信分享
const shareViaMessage = () => {
  const shareText = `【生活助手邀请】\n\n我邀请你加入我的家庭账本！\n\n邀请码：${inviteCode.value}\n\n使用方法：\n1. 注册/登录生活助手\n2. 我的 → 加入家庭\n3. 输入邀请码：${inviteCode.value}\n\n一起管理家庭财务吧！`
  
  // 尝试使用Web Share API
  if (navigator.share) {
    navigator.share({
      title: '加入我的家庭账本',
      text: shareText
    }).then(() => {
      showToast('分享成功', 'success')
    }).catch((error) => {
      console.log('分享取消或失败:', error)
      // 如果分享失败，降级为复制文案
      copyShareText(shareText)
    })
  } else {
    // 不支持Web Share API，直接复制文案
    copyShareText(shareText)
  }
}

// 复制分享文案
const shareViaText = () => {
  const shareText = `【生活助手邀请】\n\n我邀请你加入我的家庭账本！\n\n邀请码：${inviteCode.value}\n\n使用方法：\n1. 注册/登录生活助手\n2. 我的 → 加入家庭\n3. 输入邀请码：${inviteCode.value}\n\n一起管理家庭财务吧！`
  copyShareText(shareText)
}

// 复制文案到剪贴板
const copyShareText = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    showToast('✅ 已复制分享文案，快去发给家人吧！', 'success')
  } catch (error) {
    const textArea = document.createElement('textarea')
    textArea.value = text
    document.body.appendChild(textArea)
    textArea.select()
    try {
      document.execCommand('copy')
      showToast('✅ 已复制分享文案', 'success')
    } catch (err) {
      showToast('❌ 复制失败', 'error')
    }
    document.body.removeChild(textArea)
  }
}

// 显示角色弹窗
const showRoleModal = (member) => {
  currentMember.value = member
  selectedRole.value = member.role
  roleModalVisible.value = true
}

// 关闭角色弹窗
const closeRoleModal = () => {
  roleModalVisible.value = false
  currentMember.value = null
}

// 更新角色
const handleUpdateRole = async () => {
  if (!currentMember.value || !selectedRole.value) return

  updating.value = true
  try {
    await updateMemberRole(currentMember.value.user_id, selectedRole.value)
    showToast('更新成功', 'success')
    // 更新本地数据
    const member = members.value.find(m => m.user_id === currentMember.value.user_id)
    if (member) {
      member.role = selectedRole.value
    }
    closeRoleModal()
  } catch (error) {
    console.error('更新角色失败:', error)
    showToast(error.message || '更新失败', 'error')
  } finally {
    updating.value = false
  }
}

// 移除成员
const handleRemoveMember = async (member) => {
  if (!confirm(`确定要移除成员 ${member.nickname || member.username} 吗？`)) {
    return
  }

  try {
    await removeFamilyMember(member.user_id)
    showToast('移除成功', 'success')
    // 重新加载成员列表
    loadData()
  } catch (error) {
    console.error('移除成员失败:', error)
    showToast(error.message || '移除失败', 'error')
  }
}

onMounted(() => {
  loadData()
})
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.family-info-page {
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

.family-card {
  background-color: $card-bg;
  border-radius: $border-radius-base;
  box-shadow: $shadow-sm;
  padding: $spacing-md;
  margin-bottom: $spacing-md;

  .family-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-md;
    padding-bottom: $spacing-md;
    border-bottom: 1px solid $border-color;

    .family-icon {
      font-size: 48px;
    }

    .family-details {
      flex: 1;

      h3 {
        font-size: $font-size-lg;
        color: $text-color;
        margin: 0 0 $spacing-xs 0;
      }

      .family-created {
        font-size: $font-size-xs;
        color: $text-color-grey;
        margin: 0;
      }
    }

    .edit-btn {
      background: none;
      border: none;
      font-size: 20px;
      cursor: pointer;
      padding: $spacing-xs;
      border-radius: $border-radius-sm;
      transition: background-color 0.2s ease;

      &:hover {
        background-color: $bg-color-grey;
      }
    }
  }

  .family-stats {
    display: flex;
    gap: $spacing-md;

    .stat-item {
      flex: 1;
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: $spacing-xs;
      padding: $spacing-sm;
      background-color: $bg-color-grey;
      border-radius: $border-radius-sm;

      .stat-label {
        font-size: $font-size-xs;
        color: $text-color-grey;
      }

      .stat-value {
        font-size: $font-size-lg;
        font-weight: 600;
        color: $text-color;
      }
    }
  }
}

.members-section {
  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: $spacing-sm;

    h3 {
      font-size: $font-size-base;
      color: $text-color;
      margin: 0;
    }

    .invite-btn {
      display: flex;
      align-items: center;
      gap: $spacing-xs;
      padding: $spacing-xs $spacing-sm;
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

  .members-list {
    display: flex;
    flex-direction: column;
    gap: $spacing-xs;
  }

  .member-item {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    padding: $spacing-sm;
    background-color: $card-bg;
    border-radius: $border-radius-base;
    box-shadow: $shadow-sm;

    .member-avatar {
      width: 40px;
      height: 40px;
      border-radius: $border-radius-circle;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      display: flex;
      align-items: center;
      justify-content: center;

      .avatar-icon {
        font-size: 24px;
        filter: brightness(2);
      }
    }

    .member-info {
      flex: 1;
      display: flex;
      flex-direction: column;
      gap: 4px;

      .member-name {
        font-size: $font-size-sm;
        color: $text-color;
        font-weight: 500;
      }

      .member-role {
        font-size: $font-size-xs;
        padding: 2px 8px;
        border-radius: 10px;
        width: fit-content;
        font-weight: 600;

        &.role-creator {
          background-color: rgba(255, 193, 7, 0.2);
          color: #f57c00;
        }

        &.role-admin {
          background-color: rgba(33, 150, 243, 0.2);
          color: #1976d2;
        }

        &.role-member {
          background-color: rgba(76, 175, 80, 0.2);
          color: #388e3c;
        }
      }
    }

    .member-actions {
      display: flex;
      gap: $spacing-xs;

      .action-btn {
        padding: 4px 12px;
        border: none;
        border-radius: $border-radius-sm;
        font-size: $font-size-xs;
        cursor: pointer;
        background-color: $bg-color-grey;
        color: $text-color;
        transition: all 0.2s ease;

        &:hover {
          background-color: darken($bg-color-grey, 5%);
        }

        &.danger {
          background-color: rgba(244, 67, 54, 0.1);
          color: #f44336;

          &:hover {
            background-color: rgba(244, 67, 54, 0.2);
          }
        }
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
    max-height: 90vh;
    overflow-y: auto;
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
    margin-bottom: $spacing-md;

    label {
      display: block;
      font-size: $font-size-sm;
      color: $text-color;
      margin-bottom: $spacing-xs;
      font-weight: 500;
    }

    .form-input,
    .form-select {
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
  }

  .invite-code-container {
    .invite-tip {
      font-size: $font-size-sm;
      color: $text-color;
      margin-bottom: $spacing-sm;
    }

    .invite-code {
      display: flex;
      align-items: center;
      gap: $spacing-sm;
      padding: $spacing-md;
      background-color: $bg-color-grey;
      border-radius: $border-radius-base;
      margin-bottom: $spacing-sm;

      .code-text {
        flex: 1;
        font-size: $font-size-lg;
        font-weight: 600;
        color: $primary-color;
        font-family: monospace;
        letter-spacing: 2px;
      }

      .copy-btn {
        padding: $spacing-xs $spacing-sm;
        background-color: $primary-color;
        color: white;
        border: none;
        border-radius: $border-radius-sm;
        font-size: $font-size-xs;
        cursor: pointer;
        transition: background-color 0.2s ease;
        min-width: 60px;

        &:hover {
          background-color: darken($primary-color, 5%);
        }
      }
    }

    .invite-hint {
      font-size: $font-size-xs;
      color: $text-color-grey;
      margin: 0 0 $spacing-md 0;
      line-height: 1.6;
    }
    
    .share-options {
      h4 {
        font-size: $font-size-xs;
        color: $text-color;
        margin: 0 0 $spacing-xs 0;
        font-weight: 600;
      }
      
      .share-btn {
        display: flex;
        align-items: center;
        gap: $spacing-sm;
        width: 100%;
        padding: $spacing-sm;
        margin-bottom: $spacing-xs;
        background-color: $bg-color;
        border: 1px solid $border-color;
        border-radius: $border-radius-sm;
        font-size: $font-size-sm;
        color: $text-color;
        cursor: pointer;
        transition: all 0.2s ease;
        
        .share-icon {
          font-size: $font-size-lg;
        }
        
        &:hover {
          background-color: $bg-color-grey;
          border-color: $primary-color;
        }
        
        &:last-child {
          margin-bottom: 0;
        }
      }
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

    &.btn-block {
      width: 100%;
    }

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

