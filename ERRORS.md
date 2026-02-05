# 前端开发错误总结与解决方案

**项目**: 投票系统前端（Vue 3 + TDesign Vue Next）
**时间**: 2026-02-04
**开发阶段**: 登录注册功能实现

---

## 错误一：表单提交无响应

### 🔴 错误现象
- 点击"登录"/"注册"按钮没有任何反应
- 没有错误提示，完全没有响应
- 浏览器控制台可能有错误

### 🐛 问题原因
**TDesign Vue Next 的 Form 组件使用方式与标准 HTML form 不同**

```vue
<!-- ❌ 错误写法 -->
<t-form @submit.prevent="handleLogin">
  <t-button type="submit">登录</t-button>
</t-form>

<script>
async function handleLogin() {
  // 永远不会执行
}
</script>
```

**问题分析**：
1. TDesign 的 `@submit` 事件签名是 `(context: SubmitContext) => void`
2. 事件参数 `context` 包含：
   - `e`: FormSubmitEvent
   - `validateResult`: 表单校验结果（boolean 或 ValidateResultObj）
   - `firstError`: 第一个校验错误的提示
3. **如果不提供表单数据和规则，表单无法正常工作**

### ✅ 正确写法

```vue
<script setup>
const form = ref({
  username: '',
  password: ''
})

const rules = {
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }]
}

async function handleLogin({ validateResult }: any) {
  // validateResult 为 true 时表单校验通过
  if (!validateResult) return

  // 执行登录逻辑
}
</script>

<template>
  <t-form :data="form" :rules="rules" @submit="handleLogin" colon>
    <t-form-item name="username" label="用户名">
      <t-input v-model="form.username" />
    </t-form-item>

    <t-form-item>
      <t-button type="submit" :loading="loading">登录</t-button>
    </t-form-item>
  </t-form>
</template>
```

### 📋 关键点

| 项目 | 说明 |
|------|------|
| **`:data` 绑定** | 必须绑定表单数据对象，否则表单无法跟踪字段值 |
| **`:rules` 绑定** | 定义校验规则，否则表单不知道如何验证 |
| **`name` 属性** | `t-form-item` 必须设置 `name` 属性，关联到 `rules` 中的字段 |
| **`@submit` 事件** | 移除 `.prevent`，让 TDesign 处理表单提交和校验 |
| **`validateResult` 参数** | 通过这个参数判断表单是否校验通过 |

### 🔍 调试技巧

1. **打开浏览器控制台**（F12）
2. **查看 Network 标签**，确认是否有 API 请求
3. **查看 Console 标签**，看是否有 JavaScript 错误
4. **在 `handleLogin` 开头加 `console.log('submit triggered')`** 检查事件是否触发

---

## 错误二：端口混淆导致黑屏

### 🔴 错误现象
- 访问 `http://localhost:5173` 显示黑屏
- 实际开发服务器运行在 `http://localhost:5174`

### 🐛 问题原因
**Vite 开发服务器端口冲突**

- 旧项目可能在 5173 端口残留
- 新项目自动分配到 5174 端口
- 浏览器缓存了旧的页面

### ✅ 解决方案
1. 确认当前终端显示的正确端口
2. 使用正确端口访问
3. 如果有问题，清理缓存：`Ctrl+Shift+R`（Windows/Linux）或 `Cmd+Shift+R`（Mac）

---

## 错误三：Route 守卫中的未使用变量

### 🔴 TypeScript 错误
```
error TS6133: 'requireAuth' is declared but its value is never read.
error TS6133: 'from' is declared but its value is never read.
```

### 🐛 问题原因
**定义了路由守卫函数但没有使用，TypeScript 报告未使用变量**

### ✅ 解决方案
直接在 `router.beforeEach` 中实现守卫逻辑，不需要单独定义函数：

```typescript
// ❌ 错误：定义了但没用
const requireAuth = (to: any, from: any, next: any) => {
  // ...
}

// ✅ 正确：直接在 beforeEach 中实现
router.beforeEach((to, _from, next) => {
  // ...
})
```

---

## TDesign Form 组件完整使用指南

### 基础结构

```vue
<script setup lang="ts">
import { ref } from 'vue'

// 1. 定义表单数据
const form = ref({
  username: '',
  password: ''
})

// 2. 定义校验规则
const rules = {
  username: [
    { required: true, message: '必填项' },
    { min: 3, message: '至少3个字符', type: 'warning' },
    { max: 20, message: '最多20个字符', type: 'warning' }
  ],
  password: [
    { required: true, message: '必填项' },
    { min: 6, message: '至少6个字符', type: 'warning' }
  ]
}

// 3. 处理提交
async function handleSubmit({ validateResult }: any) {
  if (!validateResult) return

  // 执行业务逻辑
  console.log('表单数据:', form.value)
}
</script>

<template>
  <!-- 4. 配置表单 -->
  <t-form :data="form" :rules="rules" @submit="handleSubmit" colon>
    <!-- 5. 表单项（必须有 name 属性） -->
    <t-form-item name="username" label="用户名">
      <t-input v-model="form.username" placeholder="请输入用户名" />
    </t-form-item>

    <t-form-item name="password" label="密码">
      <t-input v-model="form.password" type="password" placeholder="请输入密码" />
    </t-form-item>

    <!-- 6. 提交按钮 -->
    <t-button type="submit" :loading="loading">提交</t-button>
  </t-form>
</template>
```

### 校验规则类型

| 类型 | 写法 | 说明 |
|------|------|------|
| **必填** | `{ required: true, message: '必填项' }` |
| **最小长度** | `{ min: 3, message: '至少3个字符', type: 'warning' }` |
| **最大长度** | `{ max: 20, message: '最多20个字符', type: 'warning' }` |
| **正则** | `{ pattern: /regex/, message: '格式不正确' }` |
| **自定义** | `{ validator: customValidator, message: '校验失败' }` |

### 自定义校验器

```typescript
async function customValidator(val: string) {
  if (!val) {
    return { result: false, message: '值不能为空' }
  }
  if (val.length < 3) {
    return { result: false, message: '长度不足' }
  }
  return { result: true }
}

const rules = {
  field: [
    { validator: customValidator, message: '自定义校验' }
  ]
}
```

---

## 调试检查清单

### ✅ 开发前检查
- [ ] 确认后端 API 正常工作（用 curl 测试）
- [ ] 确认前端已安装所需依赖
- [ ] 清理浏览器缓存

### ✅ 代码检查
- [ ] `t-form` 有 `:data` 绑定
- [ ] `t-form` 有 `:rules` 绑定
- [ ] 每个 `t-form-item` 有 `name` 属性
- [ ] `@submit` 事件绑定正确
- [ ] 按钮有 `type="submit"` 属性

### ✅ 运行时检查
- [ ] 打开浏览器控制台（F12）
- [ ] 检查是否有 JS 错误
- [ ] 检查 Network 标签，确认 API 请求是否发送
- [ ] 检查 API 响应状态码和内容

### ✅ TDesign 特殊注意
- [ **不要使用 `.prevent`** - 让 TDesign 处理表单提交
- [ **必须使用 `validateResult`** - 判断表单校验是否通过
- [ **`name` 属性必须唯一** - 关联到 `rules` 中的字段
- [ **校验规则必须与字段对应** - `rules.username` 对应 `name="username"`

---

## 常见错误速查

### ❌ 错误：按钮点击无反应
```vue
<!-- 可能原因 -->
<t-form @submit="handleLogin">
  <t-button @click="handleLogin">登录</t-button>  <!-- 会被 form submit 覆盖 -->
</t-form>
```

**解决**：移除按钮上的 `@click`，使用 `type="submit"`

### ❌ 错误：validateResult 总是 false
```vue
<t-form @submit="handleLogin">
  <!-- 缺少 :data 和 :rules -->
</t-form>
```

**解决**：必须添加 `:data="form"` 和 `:rules="rules"`

### ❌ 错误：校验规则不生效
```vue
<t-form-item label="用户名">
  <t-input v-model="form.username" />
</t-form-item>
<!-- 缺少 name="username" -->
```

**解决**：必须添加 `name="username"`

---

## 最佳实践

### 1. 表单结构模板
```vue
<script setup lang="ts">
import { ref } from 'vue'

// 表单数据
const formData = ref({})

// 校验规则
const rules = {
  field1: [/* ... */],
  field2: [/* ... */]
}

// 提交处理
function handleSubmit({ validateResult }: any) {
  if (!validateResult) return
  // 业务逻辑
}

// 重置表单
const formRef = ref()
function resetForm() {
  formRef.value?.reset()
}
</script>

<template>
  <t-form
    ref="formRef"
    :data="formData"
    :rules="rules"
    @submit="handleSubmit"
    @reset="handleReset"
  >
    <!-- 表单项 -->
  </t-form>
</template>
```

### 2. 错误处理
```typescript
try {
  const res = await api.xxx(data)
  if (res.data.code === 0) {
    // 成功
  } else {
    // 业务错误
    MessagePlugin.error(res.data.message)
  }
} catch (error: any) {
  // 网络错误或异常
  const message = error.response?.data?.message || '操作失败'
  MessagePlugin.error(message)
}
```

### 3. 类型安全
```typescript
interface LoginForm {
  username: string
  password: string
}

const form = ref<LoginForm>({
  username: '',
  password: ''
})
```

---

## 错误四：TDesign Dialog 确认按钮无法触发表单验证

### 🔴 错误现象
- 点击"创建投票"按钮没有任何反应
- 表单验证不起作用
- API 没有被调用

### 🐛 问题原因
**TDesign Dialog 的 `:on-confirm` 和 Form 的 `@submit` 事件机制不同**

```vue
<!-- ❌ 错误写法 -->
<t-dialog :on-confirm="handleCreatePoll">
  <t-form :data="form" :rules="rules" @submit="handleCreatePoll">
    <!-- 表单内容 -->
  </t-form>
</t-dialog>

<script>
async function handleCreatePoll({ validateResult }: any) {
  // validateResult 永远是 undefined！
  if (!validateResult) return
  // ...
}
</script>
```

**问题分析**：
1. Dialog 的确认按钮点击时，调用 `:on-confirm` 指定的函数
2. 但不会传递 Form 的 `validateResult` 参数
3. Form 的 `@submit` 事件只在表单内提交按钮时触发，不会被 Dialog 的确认按钮触发

### ✅ 正确写法

**方法一：使用 form ref 手动验证（推荐）**

```vue
<script setup lang="ts">
import { ref } from 'vue'
import type { FormInstanceFunctions } from 'tdesign-vue-next'

const formRef = ref<FormInstanceFunctions>()

async function handleCreatePoll() {
  // 手动调用表单验证
  const valid = await formRef.value?.validate()
  if (valid !== true) {
    return // 验证失败
  }

  // 执行业务逻辑
  console.log('表单数据:', form.value)
}
</script>

<template>
  <t-dialog :on-confirm="handleCreatePoll">
    <t-form ref="formRef" :data="form" :rules="rules">
      <!-- 注意：移除 @submit 事件 -->
    </t-form>
  </t-dialog>
</template>
```

**方法二：只在 Dialog 内使用 Form 的提交按钮**

```vue
<t-dialog>
  <t-form :data="form" :rules="rules" @submit="handleSubmit">
    <!-- 表单内容 -->
    <t-button type="submit">提交</t-button>
  </t-form>
  <!-- 不使用 Dialog 的确认按钮 -->
</t-dialog>
```

### 📋 关键点

| 场景 | Dialog 确认按钮 | Form 提交按钮 | `validateResult` |
|------|----------------|--------------|------------------|
| **Dialog + Form** | ✅ 使用 Form ref 验证 | ⚠️ 不会触发 Dialog 确认 | ❌ 不可用 |
| **单独 Form** | - | ✅ 可用 | ✅ 自动传递 |

### 🔍 调试技巧

1. **在函数开头加 `console.log`** 检查是否被调用
2. **检查 `validateResult` 的值**，如果是 `undefined` 说明事件没有正确传递
3. **使用 `formRef.value?.validate()`** 手动验证表单

---

## 错误五：登录/注册后顶栏不显示

### 🔴 错误现象
- 登录成功后跳转到主页，但导航栏（顶栏）不显示
- 刷新页面后顶栏出现
- 注册后也有同样问题

### 🐛 问题原因
**Vue 3 的 `computed` 不会响应 localStorage 的变化**

```vue
<!-- ❌ 错误写法 -->
<script setup>
import { computed } from 'vue'

const user = computed(() => {
  const userStr = localStorage.getItem('user')
  return userStr ? JSON.parse(userStr) : null
})
</script>

<template>
  <header v-if="user">
    <!-- 顶栏内容 -->
  </header>
</template>
```

**问题分析**：
1. `computed` 只会追踪响应式数据（ref、reactive）
2. `localStorage` 不是响应式的
3. 修改 `localStorage` 不会触发 `computed` 重新计算
4. 组件不会感知到 `localStorage` 的变化

### ✅ 正确写法

**方法一：使用 ref + 自定义事件（推荐）**

```vue
<!-- App.vue -->
<script setup>
import { ref } from 'vue'

const user = ref(null)

// 初始化
function loadUser() {
  const userStr = localStorage.getItem('user')
  user.value = userStr ? JSON.parse(userStr) : null
}

// 监听自定义事件
window.addEventListener('user-changed', loadUser)

// 初始加载
loadUser()
</script>

<!-- Login.vue / Register.vue -->
<script setup>
async function handleLogin() {
  // 登录成功后
  localStorage.setItem('user', JSON.stringify(userData))

  // 触发事件通知 App.vue
  window.dispatchEvent(new Event('user-changed'))

  router.push('/home')
}
</script>
```

**方法二：使用 Pinia/Vuex 状态管理**

```typescript
// store/user.ts
import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', {
  state: () => ({
    user: null
  }),
  actions: {
    setUser(user: any) {
      this.user = user
      if (user) {
        localStorage.setItem('user', JSON.stringify(user))
      } else {
        localStorage.removeItem('user')
      }
    }
  }
})
```

**方法三：强制刷新组件（不推荐）**

```javascript
// 修改 key 值强制刷新
<router-view :key="route.path" />
```

### 📋 关键点

| 方案 | 优点 | 缺点 | 推荐场景 |
|------|------|------|----------|
| **ref + 自定义事件** | 简单直接 | 需要手动触发 | 小型项目 |
| **Pinia/Vuex** | 响应式、集中管理 | 需要额外依赖 | 中大型项目 |
| **强制刷新** | 简单 | 性能差、体验差 | 仅用于调试 |

### 🔍 调试技巧

1. **在 `computed` 或 `watch` 中加 `console.log`** 检查是否重新计算
2. **检查 `localStorage` 是否正确设置**：`console.log(localStorage.getItem('user'))`
3. **确认事件是否被触发**：`window.addEventListener('user-changed', () => console.log('changed'))`

---

## 错误六：中文用户名注册失败

### 🔴 错误现象
- 使用中文用户名注册时提示"请求参数错误"
- 英文用户名注册正常

### 🐛 问题原因
**后端验证规则 `min=3,max=20` 与数据库字段 `size=50` 的关系**

```go
type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=3,max=20"`
    Password string `json:"password" binding:"required,min=6"`
}

type User struct {
    Username string `gorm:"size:50;not null"`
}
```

**问题分析**：
1. `binding:"min=3,max=20"` 验证的是字符串长度（Unicode 字符数）
2. `gorm:"size=50"` 限制的是数据库字段的字节长度
3. 中文在 UTF-8 编码下占 3 个字节
4. 如果用户名包含中文，可能通过 binding 验证但超出数据库限制

### ✅ 解决方案

**方案一：明确不支持中文（推荐）**

```typescript
// 前端验证
const usernameRules = [
  { required: true, message: '请输入用户名' },
  {
    pattern: /^[a-zA-Z0-9_]+$/,
    message: '用户名只能包含字母、数字和下划线'
  },
  { min: 3, message: '用户名至少 3 个字符' },
  { max: 20, message: '用户名最多 20 个字符' }
]
```

**方案二：支持中文（调整限制）**

```go
// 后端：如果支持中文，需要调整字节限制
// 中文占3字节，所以 20 个字符最多 60 字节
type User struct {
    Username string `gorm:"size:100;not null"` // 增加到 100
}

type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=3,max=20"`
}
```

### 📋 最佳实践

| 字段类型 | 建议规则 | 说明 |
|---------|---------|------|
| **英文用户名** | `^[a-zA-Z0-9_]{3,20}$` | 常见做法，兼容性好 |
| **支持中文** | `min=3,max=10` (字符数) | 注意字节长度 |
| **数据库字段** | `size=100` 或更大 | 预留足够空间 |

---

## 参考资料

- [TDesign Vue Next Form 文档](https://tdesign.tencent.com/vue-next/components/form)
- [Vue 3 响应式 API](https://cn.vuejs.org/guide/essentials/reactivity-fundamentals.html)
- [Vue Router 文档](https://router.vuejs.org/)
