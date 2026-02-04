<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { pollsApi, type Poll } from './api'

const polls = ref<Poll[]>([])
const loading = ref(false)

// 每个投票的显示模式：original=原顺序, ranked=排名模式
const pollViewModes = ref<Map<number, 'original' | 'ranked'>>(new Map())

// 创建投票相关
const showCreateModal = ref(false)
const newPollTitle = ref('')
const newPollOptions = ref(['', ''])

// 投票相关
const showVoteModal = ref(false)
const currentPoll = ref<Poll | null>(null)
const username = ref('')
const selectedOptionId = ref<number | null>(null)

// 加载投票列表
async function loadPolls() {
  loading.value = true
  try {
    const res = await pollsApi.getPolls()
    if (res.data.code === 0) {
      polls.value = res.data.data
    }
  } catch (error) {
    MessagePlugin.error('加载失败')
  } finally {
    loading.value = false
  }
}

// 打开创建投票弹窗
function openCreateModal() {
  newPollTitle.value = ''
  newPollOptions.value = ['', '']
  showCreateModal.value = true
}

// 添加选项
function addOption() {
  if (newPollOptions.value.length < 4) {
    newPollOptions.value.push('')
  }
}

// 删除选项
function removeOption(index: number) {
  if (newPollOptions.value.length > 2) {
    newPollOptions.value.splice(index, 1)
  }
}

// 创建投票
async function createPoll() {
  if (!newPollTitle.value.trim()) {
    MessagePlugin.warning('请输入投票标题')
    return
  }

  const validOptions = newPollOptions.value.filter(o => o.trim())
  if (validOptions.length < 2) {
    MessagePlugin.warning('至少需要2个有效选项')
    return
  }

  try {
    const res = await pollsApi.createPoll({
      title: newPollTitle.value,
      options: validOptions
    })
    if (res.data.code === 0) {
      MessagePlugin.success('创建成功')
      showCreateModal.value = false
      loadPolls()
    }
  } catch (error) {
    MessagePlugin.error('创建失败')
  }
}

// 打开投票弹窗
function openVoteModal(poll: Poll) {
  currentPoll.value = poll
  username.value = ''
  selectedOptionId.value = null
  showVoteModal.value = true
}

// 投票
async function vote() {
  if (!username.value.trim()) {
    MessagePlugin.warning('请输入用户名')
    return
  }
  if (!selectedOptionId.value) {
    MessagePlugin.warning('请选择选项')
    return
  }
  if (!currentPoll.value) return

  try {
    const res = await pollsApi.vote(currentPoll.value.id, {
      username: username.value,
      optionId: selectedOptionId.value
    })
    if (res.data.code === 0) {
      MessagePlugin.success('投票成功')
      showVoteModal.value = false
      loadPolls()
    }
  } catch (error) {
    MessagePlugin.error('投票失败')
  }
}

// 删除投票
async function deletePoll(id: number) {
  try {
    const res = await pollsApi.deletePoll(id)
    if (res.data.code === 0) {
      MessagePlugin.success('删除成功')
      loadPolls()
    }
  } catch (error) {
    MessagePlugin.error('删除失败')
  }
}

// 计算总票数
function getTotalVotes(poll: Poll) {
  return poll.options.reduce((sum, opt) => sum + opt.vote_count, 0)
}

// 获取某个 poll 的显示模式
function getPollViewMode(pollId: number): 'original' | 'ranked' {
  return pollViewModes.value.get(pollId) || 'original'
}

// 设置某个 poll 的显示模式
function setPollViewMode(pollId: number, mode: 'original' | 'ranked') {
  pollViewModes.value.set(pollId, mode)
}

// 获取排序后的选项列表
function getSortedOptions(poll: Poll) {
  const mode = getPollViewMode(poll.id)
  if (mode === 'ranked') {
    return [...poll.options].sort((a, b) => b.vote_count - a.vote_count)
  }
  return poll.options
}

onMounted(() => {
  loadPolls()
})
</script>

<template>
  <div class="container">
    <header>
      <h1>简易投票系统</h1>
      <t-button theme="primary" size="large" @click="openCreateModal">
        + 创建投票
      </t-button>
    </header>

    <t-loading :loading="loading" size="large">
      <div v-if="polls.length === 0" class="empty-state">
        <t-empty description="暂无投票，快来创建一个吧！" />
      </div>

      <div v-else class="layout">
        <!-- 主内容区：投票列表 -->
        <main class="polls-list">
          <div
            v-for="poll in polls"
            :key="poll.id"
            class="card poll-card"
          >
            <div class="poll-header">
              <h2 class="poll-title">{{ poll.title }}</h2>
              <div class="header-actions">
                <t-radio-group
                  :value="getPollViewMode(poll.id)"
                  @change="(value) => setPollViewMode(poll.id, value)"
                  size="small"
                  variant="default-filled"
                >
                  <t-radio-button value="original">原顺序</t-radio-button>
                  <t-radio-button value="ranked">排名</t-radio-button>
                </t-radio-group>
                <t-popconfirm content="确认删除该投票？" @confirm="deletePoll(poll.id)">
                  <t-button variant="text" theme="danger" size="small">删除</t-button>
                </t-popconfirm>
              </div>
            </div>

            <div class="poll-options">
              <div
                v-for="(option, index) in getSortedOptions(poll)"
                :key="option.id"
                class="poll-option"
              >
                <div class="option-header">
                  <div class="option-left">
                    <span v-if="getPollViewMode(poll.id) === 'ranked'" class="rank-badge">
                      {{ index + 1 }}
                    </span>
                    <span class="option-content">{{ option.content }}</span>
                  </div>
                  <span class="option-votes">{{ option.vote_count }} 票</span>
                </div>
                <t-progress
                  :percentage="getTotalVotes(poll) > 0 ? (option.vote_count / getTotalVotes(poll) * 100) : 0"
                  :label="true"
                  size="large"
                  theme="plump"
                />
              </div>
            </div>

            <div class="poll-actions">
              <t-button theme="primary" variant="outline" @click="openVoteModal(poll)">
                参与投票
              </t-button>
            </div>
          </div>
        </main>

        <!-- 侧边栏：统计信息 -->
        <aside class="sidebar">
          <div class="card stats-card">
            <h3 class="section-title">统计信息</h3>
            <div class="stat-item">
              <span class="stat-label">总投票数</span>
              <span class="stat-value">{{ polls.length }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-label">总参与人次</span>
              <span class="stat-value">
                {{ polls.reduce((sum, poll) => sum + getTotalVotes(poll), 0) }}
              </span>
            </div>
          </div>
        </aside>
      </div>
    </t-loading>
  </div>

  <!-- 创建投票弹窗 -->
  <t-dialog
    v-model:visible="showCreateModal"
    header="创建投票"
    width="500px"
    @confirm="createPoll"
  >
    <t-form>
      <t-form-item label="投票标题" name="title">
        <t-input v-model="newPollTitle" placeholder="请输入投票标题" size="large" />
      </t-form-item>
      <t-form-item label="投票选项" name="options">
        <div class="options-input">
          <t-input
            v-for="(_, index) in newPollOptions"
            :key="index"
            v-model="newPollOptions[index]"
            :placeholder="`选项 ${index + 1}`"
            class="option-input"
            size="large"
          >
            <template #suffix>
              <t-button
                v-if="newPollOptions.length > 2"
                variant="text"
                theme="danger"
                size="small"
                @click="removeOption(index)"
              >
                删除
              </t-button>
            </template>
          </t-input>
          <t-button v-if="newPollOptions.length < 4" variant="dashed" style="width: 100%" @click="addOption">
            + 添加选项
          </t-button>
        </div>
      </t-form-item>
    </t-form>
  </t-dialog>

  <!-- 投票弹窗 -->
  <t-dialog
    v-model:visible="showVoteModal"
    header="参与投票"
    width="450px"
    @confirm="vote"
  >
    <t-form v-if="currentPoll">
      <t-form-item label="用户名" name="username">
        <t-input v-model="username" placeholder="请输入您的用户名" size="large" />
      </t-form-item>
      <t-form-item label="选择选项" name="option">
        <t-radio-group v-model="selectedOptionId">
          <div class="vote-options">
            <t-radio
              v-for="option in currentPoll.options"
              :key="option.id"
              :value="option.id"
              class="vote-option"
            >
              {{ option.content }}
            </t-radio>
          </div>
        </t-radio-group>
      </t-form-item>
    </t-form>
  </t-dialog>
</template>

<style scoped>
header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #e6e6e6;
}

.empty-state {
  padding: 4rem 2rem;
  text-align: center;
}

/* 投票列表 */
.polls-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.poll-card {
  transition: box-shadow 0.15s;
}

.poll-card:hover {
  box-shadow: 0 4px 12px rgba(0,0,0,.08);
}

.poll-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.25rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid #f0f0f0;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 1rem;
  flex-shrink: 0;
}

.poll-title {
  margin: 0;
  font-size: clamp(1.1rem, 2vw, 1.3rem);
  font-weight: 600;
  color: #111;
  flex: 1;
}

.poll-options {
  margin-bottom: 1.25rem;
}

.poll-option {
  margin-bottom: 1rem;
  padding: 0.75rem;
  background: #fafafa;
  border-radius: 8px;
  transition: background 0.15s;
}

.poll-option:hover {
  background: #f5f5f5;
}

.option-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.option-left {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: 1;
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 28px;
  height: 28px;
  padding: 0 8px;
  background: #f6f343;
  color: #7c44449d;
  font-size: 14px;
  font-weight: 700;
  border-radius: 6px;
  flex-shrink: 0;
}

.option-content {
  font-weight: 500;
  font-size: 15px;
  color: #333;
}

.option-votes {
  color: #666;
  font-size: 13px;
}

.poll-actions {
  display: flex;
  justify-content: flex-end;
  padding-top: 1rem;
  border-top: 1px solid #f0f0f0;
}

/* 侧边栏 */
.sidebar {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.stats-card {
  position: sticky;
  top: 1rem;
}

.stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 0;
  border-bottom: 1px solid #f0f0f0;
}

.stat-item:last-child {
  border-bottom: none;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.stat-value {
  font-size: 18px;
  font-weight: 600;
  color: #111;
}

/* 表单 */
.options-input {
  width: 100%;
}

.option-input {
  margin-bottom: 0.75rem;
}

.vote-options {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.vote-option {
  padding: 0.75rem;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
  transition: all 0.15s;
}

.vote-option:hover {
  background: #fafafa;
  border-color: #0052d9;
}
</style>
