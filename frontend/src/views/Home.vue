<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import CreatePollDialog from '../components/CreatePollDialog.vue'

const router = useRouter()

const tokenInput = ref('')
const loading = ref(false)
const createDialogVisible = ref(false)

function handleSearch() {
  const token = tokenInput.value.trim()
  if (!token) {
    MessagePlugin.warning('请输入投票 Token')
    return
  }

  loading.value = true
  router.push(`/poll/${token}`)
}

function handleCreateSuccess() {
  // 创建成功后刷新或跳转
  MessagePlugin.success('创建成功，请到"我的投票"查看')
}
</script>

<template>
  <div class="home-container">
    <div class="home-card">
      <h1 class="home-title">欢迎来到投票系统</h1>
      <p class="home-subtitle">输入投票 Token 即可参与投票</p>

      <div class="token-section">
        <t-input
          v-model="tokenInput"
          placeholder="请输入 32 位投票 Token"
          size="large"
          :clearable="true"
          @keyup.enter="handleSearch"
        >
          <template #suffix>
            <t-button @click="handleSearch" :loading="loading">
              进入投票
            </t-button>
          </template>
        </t-input>
      </div>

      <div class="home-actions">
        <t-divider />

        <t-space direction="vertical" style="width: 100%" size="large">
          <t-button theme="primary" size="large" variant="outline" block @click="router.push('/my-polls')">
            我的投票
          </t-button>

          <t-button size="large" variant="dashed" block @click="createDialogVisible = true">
            + 创建新投票
          </t-button>
        </t-space>
      </div>

      <div class="home-tip">
        <t-tag theme="default" variant="light">提示</t-tag>
        <p>投票 Token 是一个 32 位的随机字符串，由投票创建者分享给您</p>
      </div>
    </div>

    <CreatePollDialog
      v-model:visible="createDialogVisible"
      @success="handleCreateSuccess"
    />
  </div>
</template>

<style scoped>
.home-container {
  min-height: calc(100vh - 64px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem 1rem;
}

.home-card {
  width: 100%;
  max-width: 500px;
  background: #fff;
  border-radius: 16px;
  padding: 2.5rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.home-title {
  font-size: 1.75rem;
  font-weight: 700;
  text-align: center;
  margin: 0 0 0.5rem 0;
  color: #111;
}

.home-subtitle {
  text-align: center;
  color: #666;
  margin: 0 0 2rem 0;
  font-size: 0.95rem;
}

.token-section {
  margin-bottom: 2rem;
}

.home-actions {
  margin-top: 2rem;
}

.home-tip {
  margin-top: 2rem;
  padding: 1rem;
  background: #f9f9f9;
  border-radius: 8px;
  text-align: center;
}

.home-tip p {
  margin: 0.5rem 0 0 0;
  font-size: 0.85rem;
  color: #666;
}

.home-tip .t-tag {
  margin-bottom: 0.25rem;
}
</style>
