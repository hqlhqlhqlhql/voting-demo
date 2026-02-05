<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { authApi } from '../api'

const router = useRouter()

const form = ref({
  username: '',
  password: '',
  confirmPassword: ''
})

const loading = ref(false)

// 表单校验规则
const rules = {
  username: [
    { required: true, message: '请输入用户名' },
    { min: 3, message: '用户名至少 3 个字符', type: 'warning' },
    { max: 20, message: '用户名最多 20 个字符', type: 'warning' }
  ],
  password: [
    { required: true, message: '请输入密码' },
    { min: 6, message: '密码至少 6 个字符', type: 'warning' }
  ]
}

async function handleRegister({ validateResult }: any) {
  if (!validateResult) return

  // 二次确认密码
  if (form.value.password !== form.value.confirmPassword) {
    MessagePlugin.warning('两次输入的密码不一致')
    return
  }

  loading.value = true
  try {
    const res = await authApi.register({
      username: form.value.username,
      password: form.value.password
    })

    if (res.data.code === 0) {
      // 存储 token 和用户信息
      localStorage.setItem('token', res.data.data.token)
      localStorage.setItem('user', JSON.stringify(res.data.data.user))

      // 触发自定义事件通知 App.vue 更新
      window.dispatchEvent(new Event('user-changed'))

      MessagePlugin.success('注册成功')
      router.push('/home')
    }
  } catch (error: any) {
    const message = error.response?.data?.message || '注册失败'
    MessagePlugin.error(message)
  } finally {
    loading.value = false
  }
}

function goToLogin() {
  router.push('/login')
}
</script>

<template>
  <div class="register-container">
    <div class="register-card">
      <h1 class="register-title">创建账户</h1>
      <p class="register-subtitle">加入投票系统</p>

      <t-form ref="formRef" :data="form" :rules="rules" @submit="handleRegister" colon>
        <t-form-item label="用户名" name="username">
          <t-input
            v-model="form.username"
            placeholder="3-20 个字符"
            size="large"
            :clearable="true"
            maxlength="20"
          />
        </t-form-item>

        <t-form-item label="密码" name="password">
          <t-input
            v-model="form.password"
            type="password"
            placeholder="至少 6 个字符"
            size="large"
            :clearable="true"
          />
        </t-form-item>

        <t-form-item label="确认密码" name="confirmPassword">
          <t-input
            v-model="form.confirmPassword"
            type="password"
            placeholder="再次输入密码"
            size="large"
            :clearable="true"
          />
        </t-form-item>

        <t-form-item>
          <t-button
            theme="primary"
            type="submit"
            size="large"
            :loading="loading"
            block
          >
            注册
          </t-button>
        </t-form-item>
      </t-form>

      <div class="register-footer">
        <span>已有账户？</span>
        <t-link theme="primary" @click="goToLogin">立即登录</t-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.register-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
  background: linear-gradient(-45deg, #667eea, #764ba2, #f093fb, #4facfe);
  background-size: 400% 400%;
  animation: gradientShift 15s ease infinite;
}

@keyframes gradientShift {
  0% {
    background-position: 0% 50%;
  }
  50% {
    background-position: 100% 50%;
  }
  100% {
    background-position: 0% 50%;
  }
}

.register-card {
  width: 100%;
  max-width: 400px;
  background: #fff;
  border-radius: 16px;
  padding: 2rem;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

.register-title {
  font-size: 1.75rem;
  font-weight: 700;
  text-align: center;
  margin: 0 0 0.5rem 0;
  color: #111;
}

.register-subtitle {
  text-align: center;
  color: #666;
  margin: 0 0 2rem 0;
  font-size: 0.95rem;
}

.register-footer {
  text-align: center;
  margin-top: 1.5rem;
  color: #666;
  font-size: 0.9rem;
}
</style>
