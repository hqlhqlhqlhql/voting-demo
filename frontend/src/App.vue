<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'

const router = useRouter()

// 使用 ref 以便响应式更新
const user = ref<any>(null)

// 初始化用户状态
function loadUser() {
  const userStr = localStorage.getItem('user')
  user.value = userStr ? JSON.parse(userStr) : null
}

// 监听自定义登录事件
window.addEventListener('user-changed', loadUser)

// 初始加载
loadUser()

function handleLogout() {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  user.value = null
  MessagePlugin.success('已退出登录')
  router.push('/login')
}

function navigateTo(path: string) {
  router.push(path)
}
</script>

<template>
  <div class="app">
    <!-- 导航栏 -->
    <header v-if="user" class="navbar">
      <div class="nav-container">
        <h1 class="nav-title" @click="navigateTo('/home')">投票系统</h1>
        <nav class="nav-menu">
          <t-button variant="text" @click="navigateTo('/home')">主页</t-button>
          <t-button variant="text" @click="navigateTo('/my-polls')">我的投票</t-button>
          <t-button v-if="user.role === 'admin'" variant="text" @click="navigateTo('/admin')">
            管理员面板
          </t-button>
          <div class="nav-user">
            <span class="user-name">{{ user.username }}</span>
            <t-tag v-if="user.role === 'admin'" theme="primary" size="small" variant="light">管理员</t-tag>
          </div>
          <t-button theme="danger" variant="text" @click="handleLogout">退出</t-button>
        </nav>
      </div>
    </header>

    <!-- 路由视图 -->
    <main class="main-content" :class="{ 'with-navbar': user }">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.app {
  min-height: 100vh;
  background: #f5f5f5;
}

.navbar {
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  position: sticky;
  top: 0;
  z-index: 100;
}

.nav-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.nav-title {
  font-size: 1.25rem;
  font-weight: 700;
  margin: 0;
  cursor: pointer;
  color: #0052d9;
}

.nav-menu {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.nav-user {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 0.75rem;
  border-left: 1px solid #e6e6e6;
  border-right: 1px solid #e6e6e6;
}

.user-name {
  font-size: 0.9rem;
  font-weight: 500;
  color: #333;
}

.main-content {
  min-height: calc(100vh - 64px);
  padding: 0;
}

.main-content.with-navbar {
  padding-top: 1rem;
}

@media (max-width: 768px) {
  .nav-container {
    padding: 0 0.5rem;
  }

  .nav-menu {
    gap: 0.25rem;
  }

  .nav-menu .t-button {
    font-size: 14px;
    padding: 0 0.5rem;
  }
}
</style>
