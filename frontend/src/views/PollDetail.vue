<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { pollsApi, type Poll, type VoteRecord } from '../api'

const route = useRoute()
const router = useRouter()
const poll = ref<Poll | null>(null)
const loading = ref(false)
const selectedOptionIds = ref<number[]>([]) // 改为数组支持多选
const isOwner = ref(false)
const voteRecords = ref<VoteRecord[]>([])
const showRecords = ref(false)
const hasVoted = ref(false)
const userVotedOptionIds = ref<number[]>([]) // 改为数组
const sortOrder = ref<'original' | 'votes'>('original') // 排序方式

const user = JSON.parse(localStorage.getItem('user') || '{}')

// 是否显示结果（主人 or 已投票 or 公开结果）
const showResults = computed(() => {
  if (!poll.value) return false
  if (isOwner.value) return true
  if (poll.value.show_result) return true
  return hasVoted.value
})

// 排序后的选项列表
const sortedOptions = computed(() => {
  if (!poll.value) return []
  if (sortOrder.value === 'original') {
    return poll.value.options
  }
  // 按票数排序（从高到低）
  return [...poll.value.options].sort((a, b) => b.vote_count - a.vote_count)
})

async function loadPoll() {
  const token = route.params.token as string
  loading.value = true

  try {
    const res = await pollsApi.getPollByToken(token)
    if (res.data.code === 0) {
      poll.value = res.data.data
      isOwner.value = poll.value.owner_id === user.id

      // 检查是否已投票
      if (poll.value.vote_records) {
        const myVotes = poll.value.vote_records.filter(r => r.user_id === user.id)
        if (myVotes.length > 0) {
          hasVoted.value = true
          userVotedOptionIds.value = myVotes.map(v => v.option_id)
          selectedOptionIds.value = myVotes.map(v => v.option_id)
        }
      }

      // 如果是主人，加载投票记录
      if (isOwner.value) {
        await loadVoteRecords()
      }
    }
  } catch (error) {
    MessagePlugin.error('投票不存在或已失效')
  } finally {
    loading.value = false
  }
}

async function loadVoteRecords() {
  if (!poll.value) return

  try {
    const res = await pollsApi.getPollRecords(poll.value.id)
    if (res.data.code === 0) {
      voteRecords.value = res.data.data
    }
  } catch (error) {
    console.error('Failed to load vote records:', error)
  }
}

async function handleVote() {
  if (!poll.value) return

  const maxChoices = poll.value.max_choices || 1
  if (selectedOptionIds.value.length === 0) {
    MessagePlugin.warning('请至少选择一个选项')
    return
  }

  if (selectedOptionIds.value.length > maxChoices) {
    MessagePlugin.warning(`最多只能选择 ${maxChoices} 项`)
    return
  }

  if (!user.id) {
    MessagePlugin.warning('请先登录')
    return
  }

  loading.value = true
  try {
    const res = await pollsApi.vote(poll.value.id, { optionIds: selectedOptionIds.value })
    if (res.data.code === 0) {
      MessagePlugin.success('投票成功')
      poll.value = res.data.data
      hasVoted.value = true
      userVotedOptionIds.value = selectedOptionIds.value
      if (isOwner.value) {
        await loadVoteRecords()
      }
    }
  } catch (error: any) {
    const message = error.response?.data?.message || '投票失败'
    MessagePlugin.error(message)
  } finally {
    loading.value = false
  }
}

async function handleDeletePoll() {
  if (!poll.value) return

  try {
    const res = await pollsApi.deletePoll(poll.value.id)
    if (res.data.code === 0) {
      MessagePlugin.success('删除成功')
      router.push('/my-polls')
    }
  } catch (error) {
    MessagePlugin.error('删除失败')
  }
}

function getTotalVotes() {
  if (!poll.value) return 0
  return poll.value.options.reduce((sum, opt) => sum + opt.vote_count, 0)
}

function formatTime(timestamp: number) {
  const date = new Date(timestamp)
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function toggleOption(optionId: number) {
  if (!poll.value) return

  const maxChoices = poll.value.max_choices || 1
  const index = selectedOptionIds.value.indexOf(optionId)

  if (index > -1) {
    // 已选中，取消选择
    selectedOptionIds.value.splice(index, 1)
  } else {
    // 未选中，添加选择
    if (selectedOptionIds.value.length >= maxChoices) {
      MessagePlugin.warning(`最多只能选择 ${maxChoices} 项`)
      return
    }
    selectedOptionIds.value.push(optionId)
  }
}

onMounted(() => {
  loadPoll()
})
</script>

<template>
  <div class="poll-detail-container">
    <t-loading :loading="loading" size="large">
      <div v-if="poll" class="poll-detail">
        <div class="poll-header">
          <h1>{{ poll.title }}</h1>
          <div class="poll-meta">
            <span v-if="poll.owner">创建者: {{ poll.owner.username }}</span>
            <span class="poll-meta-divider">·</span>
            <span>{{ getTotalVotes() }} 人参与</span>
            <t-tag v-if="isOwner" theme="primary" size="small" variant="light">主人</t-tag>
          </div>
          <div v-if="!poll.show_result && !isOwner" class="poll-notice">
            <t-tag theme="warning" variant="light">此投票不公开结果</t-tag>
          </div>
        </div>

        <!-- 排序切换 -->
        <div v-if="showResults" class="sort-control">
          <t-radio-group v-model="sortOrder" variant="default-filled" size="small">
            <t-radio-button value="original">原顺序</t-radio-button>
            <t-radio-button value="votes">按票数</t-radio-button>
          </t-radio-group>
        </div>

        <!-- 投票说明（多选时显示） -->
        <div v-if="!hasVoted && poll.max_choices > 1" class="vote-tip">
          <t-tag theme="info" variant="light">最多可选 {{ poll.max_choices }} 项</t-tag>
        </div>

        <!-- 投票选项区域 -->
        <div class="poll-options">
          <div
            v-for="option in sortedOptions"
            :key="option.id"
            class="poll-option"
            :class="{
              selected: selectedOptionIds.includes(option.id),
              voted: hasVoted && userVotedOptionIds.includes(option.id),
              'show-results': showResults
            }"
            @click="!hasVoted && toggleOption(option.id)"
          >
            <div class="option-header">
              <div class="option-left">
                <t-checkbox v-if="!hasVoted" :checked="selectedOptionIds.includes(option.id)" />
                <t-icon v-else :name="userVotedOptionIds.includes(option.id) ? 'check-circle' : 'circle'" :size="24" />
                <span class="option-content">{{ option.content }}</span>
              </div>
              <span class="option-votes">
                {{ showResults ? `${option.vote_count} 票` : '' }}
              </span>
            </div>
            <t-progress
              v-if="showResults"
              :percentage="getTotalVotes() > 0 ? (option.vote_count / getTotalVotes() * 100).toFixed(1) : 0"
              :label="true"
              size="large"
              theme="plump"
            />
          </div>
        </div>

        <!-- 投票按钮 -->
        <div class="poll-actions" v-if="!hasVoted">
          <t-button
            theme="primary"
            size="large"
            :disabled="selectedOptionIds.length === 0"
            @click="handleVote"
          >
            提交投票 ({{ selectedOptionIds.length }}/{{ poll.max_choices || 1 }})
          </t-button>
        </div>

        <!-- 已投票提示 -->
        <div class="poll-voted-tip" v-else>
          <t-icon name="check-circle" size="20px" />
          <span>您已投票</span>
        </div>

        <!-- 主人操作区 -->
        <div v-if="isOwner" class="owner-section">
          <t-divider />
          <div class="owner-actions">
            <t-button
              variant="outline"
              @click="showRecords = !showRecords"
            >
              {{ showRecords ? '隐藏' : '查看' }}投票记录 ({{ voteRecords.length }})
            </t-button>
            <t-popconfirm content="确认删除该投票？删除后无法恢复" @confirm="handleDeletePoll">
              <t-button theme="danger" variant="outline">删除投票</t-button>
            </t-popconfirm>
          </div>

          <!-- 投票记录列表 -->
          <div v-if="showRecords" class="vote-records">
            <h3>投票记录</h3>
            <t-list :split="true">
              <t-list-item v-for="record in voteRecords" :key="record.id">
                <t-list-item-meta>
                  <template #title>
                    {{ record.user?.username || '未知用户' }}
                  </template>
                  <template #description>
                    投给了: {{ poll.options.find(o => o.id === record.option_id)?.content }}
                    · {{ formatTime(record.created_at) }}
                  </template>
                </t-list-item-meta>
              </t-list-item>
            </t-list>
          </div>
        </div>

        <!-- 未登录提示 -->
        <div class="poll-tip" v-if="!user.id">
          <t-tag theme="warning">登录后才能投票</t-tag>
        </div>
      </div>

      <div v-else class="empty-state">
        <t-empty description="投票不存在或已失效" />
      </div>
    </t-loading>
  </div>
</template>

<style scoped>
.poll-detail-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 0 1rem 2rem;
}

.poll-detail {
  background: #fff;
  border-radius: 16px;
  padding: 2rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.poll-header {
  margin-bottom: 2rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #f0f0f0;
}

.poll-header h1 {
  margin: 0 0 0.75rem 0;
  font-size: 1.5rem;
  font-weight: 700;
}

.poll-meta {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  font-size: 0.9rem;
  color: #666;
  flex-wrap: wrap;
}

.poll-meta-divider {
  color: #ddd;
}

.poll-notice {
  margin-top: 0.5rem;
}

.sort-control {
  margin-bottom: 1.5rem;
  display: flex;
  justify-content: center;
}

.vote-tip {
  margin-bottom: 1rem;
  text-align: center;
}

.poll-options {
  margin-bottom: 2rem;
}

.poll-option {
  margin-bottom: 1rem;
  padding: 1rem;
  background: #fafafa;
  border: 2px solid transparent;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.15s;
}

.poll-option:not(.show-results):hover {
  background: #f5f5f5;
}

.poll-option.selected {
  border-color: #0052d9;
  background: #e6f0ff;
}

.poll-option.voted {
  border-color: #00a870;
  background: #e8f8f2;
}

.option-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.75rem;
}

.option-left {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: 1;
}

.option-content {
  font-weight: 600;
  font-size: 1rem;
  color: #333;
}

.option-votes {
  font-size: 0.9rem;
  color: #666;
  flex-shrink: 0;
}

.poll-actions {
  display: flex;
  justify-content: flex-end;
  padding-top: 1rem;
  border-top: 1px solid #f0f0f0;
}

.poll-voted-tip {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 1rem;
  color: #00a870;
  font-weight: 600;
  background: #e8f8f2;
  border-radius: 8px;
  margin-top: 1rem;
}

.owner-section {
  margin-top: 2rem;
}

.owner-actions {
  display: flex;
  gap: 1rem;
  flex-wrap: wrap;
}

.vote-records {
  margin-top: 1.5rem;
  padding: 1.5rem;
  background: #fafafa;
  border-radius: 12px;
}

.vote-records h3 {
  margin: 0 0 1rem 0;
  font-size: 1.1rem;
  font-weight: 600;
}

.poll-tip {
  margin-top: 1rem;
  text-align: center;
}

.empty-state {
  padding: 4rem 2rem;
  text-align: center;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}
</style>
