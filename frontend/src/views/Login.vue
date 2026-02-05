<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { authApi } from '../api'

const router = useRouter()

const form = ref({
  username: '',
  password: ''
})

const loading = ref(false)

// 表单校验规则
const rules = {
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }]
}

async function handleLogin({ validateResult }: any) {
  if (!validateResult) return

  loading.value = true
  try {
    const res = await authApi.login(form.value)
    if (res.data.code === 0) {
      // 存储 token 和用户信息
      localStorage.setItem('token', res.data.data.token)
      localStorage.setItem('user', JSON.stringify(res.data.data.user))

      // 触发自定义事件通知 App.vue 更新
      window.dispatchEvent(new Event('user-changed'))

      MessagePlugin.success('登录成功')

      // 根据角色跳转
      if (res.data.data.user.role === 'admin') {
        router.push('/admin')
      } else {
        router.push('/home')
      }
    }
  } catch (error: any) {
    const message = error.response?.data?.message || '登录失败'
    MessagePlugin.error(message)
  } finally {
    loading.value = false
  }
}

function goToRegister() {
  router.push('/register')
}
</script>

<template>
  <div class="login-container">
    <div class="login-card">
      <h1 class="login-title">投票系统</h1>
      <p class="login-subtitle">请登录您的账户</p>

      <t-form ref="formRef" :data="form" :rules="rules" @submit="handleLogin" colon>
        <t-form-item label="用户名" name="username">
          <t-input
            v-model="form.username"
            placeholder="请输入用户名"
            size="large"
            :clearable="true"
          />
        </t-form-item>

        <t-form-item label="密码" name="password">
          <t-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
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
            登录
          </t-button>
        </t-form-item>
      </t-form>

      <div class="login-footer">
        <span>还没有账户？</span>
        <t-link theme="primary" @click="goToRegister">立即注册</t-link>
      </div>

      <div class="admin-tip">
        <t-tag theme="default" size="small">管理员账户: admin / admin123</t-tag>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-container {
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

.login-card {
  width: 100%;
  max-width: 400px;
  background: #fff;
  border-radius: 16px;
  padding: 2rem;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

.login-title {
  font-size: 1.75rem;
  font-weight: 700;
  text-align: center;
  margin: 0 0 0.5rem 0;
  color: #111;
}

.login-subtitle {
  text-align: center;
  color: #666;
  margin: 0 0 2rem 0;
  font-size: 0.95rem;
}

.login-footer {
  text-align: center;
  margin-top: 1.5rem;
  color: #666;
  font-size: 0.9rem;
}

.admin-tip {
  margin-top: 2rem;
  text-align: center;
}
</style>
