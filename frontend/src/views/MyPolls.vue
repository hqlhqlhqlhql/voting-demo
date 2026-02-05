<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { pollsApi, type Poll } from '../api'
import CreatePollDialog from '../components/CreatePollDialog.vue'

const router = useRouter()
const polls = ref<Poll[]>([])
const loading = ref(false)
const createDialogVisible = ref(false)

const user = JSON.parse(localStorage.getItem('user') || '{}')
const isAdmin = user.role === 'admin'

async function loadMyPolls() {
  loading.value = true
  try {
    const res = await pollsApi.getMyPolls()
    if (res.data.code === 0) {
      polls.value = res.data.data
    }
  } catch (error) {
    MessagePlugin.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function deletePoll(id: number) {
  try {
    const res = await pollsApi.deletePoll(id)
    if (res.data.code === 0) {
      MessagePlugin.success('删除成功')
      loadMyPolls()
    }
  } catch (error) {
    MessagePlugin.error('删除失败')
  }
}

function canDeletePoll(poll: Poll) {
  // 管理员或创建者可以删除
  return isAdmin || poll.owner_id === user.id
}

function getPollOwnerLabel(poll: Poll) {
  if (!isAdmin) return ''
  if (poll.owner_id === user.id) return '我'
  return poll.owner?.username || '未知'
}

function goToPoll(token: string) {
  router.push(`/poll/${token}`)
}

function copyToken(token: string) {
  navigator.clipboard.writeText(token)
  MessagePlugin.success('Token 已复制到剪贴板')
}

function handleCreateSuccess() {
  loadMyPolls()
}

onMounted(() => {
  loadMyPolls()
})
</script>

<template>
  <div class="mypolls-container">
    <div class="mypolls-header">
      <h1>{{ isAdmin ? '所有投票' : '我的投票' }}</h1>
      <t-button theme="primary" @click="createDialogVisible = true">
        + 创建投票
      </t-button>
    </div>

    <t-loading :loading="loading" size="large">
      <div v-if="polls.length === 0" class="empty-state">
        <t-empty :description="isAdmin ? '暂无投票' : '您还没有创建任何投票'">
          <t-button theme="primary" @click="createDialogVisible = true">
            创建第一个投票
          </t-button>
        </t-empty>
      </div>

      <div v-else class="polls-list">
        <div v-for="poll in polls" :key="poll.id" class="poll-item">
          <div class="poll-main">
            <div class="poll-title-row">
              <h3 class="poll-title">{{ poll.title }}</h3>
              <t-tag v-if="isAdmin && poll.owner_id !== user.id" theme="default" size="small" variant="light">
                {{ getPollOwnerLabel(poll) }}
              </t-tag>
            </div>
            <p class="poll-token">
              <span>Token: </span>
              <code class="token-code">{{ poll.token }}</code>
              <t-button size="small" variant="outline" @click="copyToken(poll.token)">
                复制
              </t-button>
            </p>
          </div>
          <div class="poll-actions">
            <t-button size="small" variant="outline" @click="goToPoll(poll.token)">
              查看
            </t-button>
            <t-popconfirm
              v-if="canDeletePoll(poll)"
              content="确认删除该投票？"
              @confirm="deletePoll(poll.id)"
            >
              <t-button size="small" theme="danger" variant="outline">
                删除
              </t-button>
            </t-popconfirm>
          </div>
        </div>
      </div>
    </t-loading>

    <CreatePollDialog
      v-model:visible="createDialogVisible"
      @success="handleCreateSuccess"
    />
  </div>
</template>

<style scoped>
.mypolls-container {
  max-width: 900px;
  margin: 0 auto;
  padding: 0 1rem 2rem;
}

.mypolls-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.mypolls-header h1 {
  margin: 0;
  font-size: 1.75rem;
  font-weight: 700;
}

.empty-state {
  padding: 4rem 2rem;
  text-align: center;
}

.polls-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.poll-item {
  background: #fff;
  border: 1px solid #e6e6e6;
  border-radius: 12px;
  padding: 1.25rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: box-shadow 0.15s;
}

.poll-item:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.poll-main {
  flex: 1;
}

.poll-title-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}

.poll-title {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #111;
}

.poll-token {
  margin: 0;
  font-size: 0.9rem;
  color: #666;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.token-code {
  background: #f5f5f5;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-family: monospace;
  font-size: 0.85rem;
}

.poll-actions {
  display: flex;
  gap: 0.5rem;
}
</style>
