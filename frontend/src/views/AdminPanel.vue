<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { adminApi, type User } from '../api'

const stats = ref({
  poll_count: 0,
  user_count: 0,
  vote_count: 0
})
const users = ref<User[]>([])
const loading = ref(false)
const usersLoading = ref(false)

async function loadStats() {
  loading.value = true
  try {
    const res = await adminApi.getStats()
    if (res.data.code === 0) {
      stats.value = res.data.data
    }
  } catch (error) {
    MessagePlugin.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadUsers() {
  usersLoading.value = true
  try {
    const res = await adminApi.getUsers()
    if (res.data.code === 0) {
      users.value = res.data.data
    }
  } catch (error) {
    MessagePlugin.error('加载失败')
  } finally {
    usersLoading.value = false
  }
}

async function deleteUser(user: User) {
  const dialog = DialogPlugin({
    header: '确认删除',
    body: `确定要删除用户 "${user.username}" 吗？删除后无法恢复。`,
    confirmBtn: '删除',
    cancelBtn: '取消',
    onConfirm: async () => {
      try {
        const res = await adminApi.deleteUser(user.id)
        if (res.data.code === 0) {
          MessagePlugin.success('删除成功')
          loadUsers()
          loadStats()
        }
      } catch (error) {
        MessagePlugin.error('删除失败')
      }
      dialog.hide()
    }
  })
}

async function deleteAllPolls() {
  const dialog = DialogPlugin({
    header: '确认删除所有投票',
    body: '确定要删除所有投票吗？此操作不可恢复！',
    confirmBtn: {
      content: '删除',
      theme: 'danger'
    },
    cancelBtn: '取消',
    onConfirm: async () => {
      try {
        const res = await adminApi.deleteAllPolls()
        if (res.data.code === 0) {
          MessagePlugin.success('删除成功')
          loadStats()
        }
      } catch (error) {
        MessagePlugin.error('删除失败')
      }
      dialog.hide()
    }
  })
}

function formatDate(timestamp: number) {
  const date = new Date(timestamp)
  return date.toLocaleString('zh-CN')
}

function copyPassword(password: string) {
  navigator.clipboard.writeText(password)
  MessagePlugin.success('密码已复制（仅用于测试环境）')
}

onMounted(() => {
  loadStats()
  loadUsers()
})
</script>

<template>
  <div class="admin-container">
    <h1 class="admin-title">管理员面板</h1>

    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon"><t-icon name="chart-line" size="3rem" /></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.poll_count }}</div>
          <div class="stat-label">总投票数</div>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon"><t-icon name="user" size="3rem" /></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.user_count }}</div>
          <div class="stat-label">总用户数</div>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon"><t-icon name="check-circle" size="3rem" /></div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.vote_count }}</div>
          <div class="stat-label">总投票人次</div>
        </div>
      </div>
    </div>

    <!-- 批量操作区 -->
    <div class="admin-section">
      <div class="section-header">
        <h2>批量操作</h2>
      </div>
      <div class="bulk-actions">
        <t-popconfirm content="此操作将删除所有投票，不可恢复" @confirm="deleteAllPolls">
          <t-button theme="danger" variant="outline">删除所有投票</t-button>
        </t-popconfirm>
      </div>
    </div>

    <!-- 用户管理区 -->
    <div class="admin-section">
      <div class="section-header">
        <h2>用户管理</h2>
        <t-button @click="loadUsers" :loading="usersLoading">刷新</t-button>
      </div>

      <t-loading :loading="usersLoading" size="large">
        <t-table
          :data="users"
          :columns="[
            { colKey: 'id', title: 'ID', width: 80 },
            { colKey: 'username', title: '用户名' },
            { colKey: 'role', title: '角色' },
            { colKey: 'created_at', title: '创建时间' },
            { colKey: 'actions', title: '操作', width: 200 }
          ]"
          :pagination="{ pageSize: 10 }"
          row-key="id"
          size="large"
          bordered
        >
          <template #role="{ row }">
            <t-tag v-if="row.role === 'admin'" theme="primary" size="small">管理员</t-tag>
            <t-tag v-else theme="default" size="small">用户</t-tag>
          </template>

          <template #created_at="{ row }">
            {{ formatDate(row.created_at) }}
          </template>

          <template #actions="{ row }">
            <t-space size="small">
              <t-button
                v-if="row.role !== 'admin'"
                size="small"
                theme="danger"
                variant="outline"
                @click="deleteUser(row)"
              >
                删除
              </t-button>
              <t-tag v-else theme="primary" variant="light">不可删除</t-tag>
            </t-space>
          </template>
        </t-table>
      </t-loading>
    </div>

    <!-- 密码提示区 -->
    <t-alert theme="warning" message="注意" class="security-notice">
      <template #default>
        出于安全考虑，实际生产环境中不应显示用户密码。当前显示密码仅用于测试环境。
      </template>
    </t-alert>
  </div>
</template>

<style scoped>
.admin-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem 2rem;
}

.admin-title {
  font-size: 1.75rem;
  font-weight: 700;
  margin-bottom: 2rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  display: flex;
  align-items: center;
  gap: 1rem;
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #0052d9;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 2rem;
  font-weight: 700;
  color: #0052d9;
  line-height: 1;
}

.stat-label {
  font-size: 0.9rem;
  color: #666;
  margin-top: 0.25rem;
}

.admin-placeholder {
  background: #fff;
  border-radius: 12px;
  padding: 3rem;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.admin-section {
  background: #fff;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  margin-bottom: 1.5rem;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.section-header h2 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 600;
}

.bulk-actions {
  display: flex;
  gap: 1rem;
  flex-wrap: wrap;
}

.security-notice {
  margin-top: 1.5rem;
}
</style>
