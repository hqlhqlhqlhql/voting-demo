# 投票系统升级计划 - 账户与权限系统

## 升级目标

从匿名投票系统升级为**轻量级实名投票系统**，支持账户管理、权限控制、访问令牌等功能。

---

## 数据库设计

### 1. User 表（用户）
```go
type User struct {
    ID        uint   // 主键
    Username  string // 用户名（唯一）
    Password  string // 密码（哈希存储）
    Role      string // 角色：admin 或 user
    CreatedAt int64  // 创建时间
}
```

### 2. Poll 表（投票）- 需要修改
```go
type Poll struct {
    ID          uint      // 主键
    Title       string    // 标题
    OwnerID     uint      // 创建者 ID
    Token       string    // 访问令牌（32 位随机字符串）
    ShowResult  bool      // 是否公开结果
    Owner       *User     // 创建者信息
    Options     []PollOption // 选项
    VoteRecords []VoteRecord // 投票记录
}
```

### 3. VoteRecord 表（投票记录）- 新增
```go
type VoteRecord struct {
    ID        uint   // 主键
    PollID    uint   // 投票 ID
    OptionID  uint   // 选项 ID
    UserID    uint   // 用户 ID
    User      *User  // 用户信息
    CreatedAt int64  // 投票时间
}
```

---

## 实现步骤

### 阶段一：后端 - 数据库与认证（Day 1）

#### Step 1: 数据库迁移
- [ ] 创建 User 表
- [ ] 修改 Poll 表（添加 OwnerID, Token, ShowResult）
- [ ] 创建 VoteRecord 表
- [ ] 创建初始管理员账户（admin/admin123）

#### Step 2: 用户认证 API
- [ ] POST `/api/auth/register` - 用户注册
- [ ] POST `/api/auth/login` - 用户登录
- [ ] GET `/api/auth/me` - 获取当前用户信息
- [ ] 密码加密（bcrypt）
- [ ] JWT Token 生成与验证

#### Step 3: 认证中间件
- [ ] JWT 验证中间件
- [ ] 管理员权限检查中间件
- [ ] 用户身份注入上下文

---

### 阶段二：后端 - 投票管理（Day 2）

#### Step 4: 投票创建（修改现有 API）
- [ ] POST `/api/polls` - 创建投票
  - 生成唯一 Token（32 位随机字符串）
  - 关联创建者 ID
  - 支持设置结果可见性

#### Step 5: 投票查询（修改现有 API）
- [ ] GET `/api/polls` - 获取我的投票列表（需要登录）
- [ ] GET `/api/polls/token/:token` - 通过 Token 获取投票详情
  - 未登录：只能看到投票内容
  - 已登录：可以投票
  - 主人：可以看到投票记录

#### Step 6: 投票功能（修改现有 API）
- [ ] POST `/api/polls/:id/vote` - 投票
  - 需要登录
  - 检查是否已投过（查询 VoteRecord）
  - 记录投票者信息

#### Step 7: 投票管理（新增 API）
- [ ] GET `/api/polls/:id/results` - 获取投票结果（仅主人）
- [ ] DELETE `/api/polls/:id` - 删除投票（仅主人）
- [ ] GET `/api/polls/:id/records` - 获取投票记录（仅主人）

---

### 阶段三：后端 - 管理员功能（Day 3）

#### Step 8: 统计数据 API
- [ ] GET `/api/admin/stats` - 获取统计数据
  - 总投票数
  - 总用户数
  - 总投票人次

#### Step 9: 用户管理 API
- [ ] GET `/api/admin/users` - 获取所有用户列表（含密码）
- [ ] DELETE `/api/admin/users/:id` - 删除用户
- [ ] DELETE `/api/admin/polls/all` - 删除所有投票

---

### 阶段四：前端 - 认证页面（Day 4）

#### Step 10: 路由配置
- [ ] 安装 Vue Router
- [ ] 配置路由守卫（需要登录）
- [ ] 路由结构：
  ```
  /login - 登录页
  /register - 注册页
  / - 主页（Token 输入）
  /polls/:token - 投票详情页
  /my-polls - 我的投票
  /admin - 管理员面板
  ```

#### Step 11: 登录页面
- [ ] 创建 `Login.vue`
- [ ] 用户名/密码表单
- [ ] 表单验证
- [ ] 登录成功后存储 Token
- [ ] 错误提示

#### Step 12: 注册页面
- [ ] 创建 `Register.vue`
- [ ] 用户名/密码表单
- [ ] 密码确认
- [ ] 注册成功自动登录

---

### 阶段五：前端 - 主页与投票（Day 5）

#### Step 13: 主页（Token 输入）
- [ ] 创建 `Home.vue`
- [ ] Token 输入框
- [ ] "进入投票"按钮
- [ ] 跳转到投票详情页

#### Step 14: 投票详情页（重构现有页面）
- [ ] 创建 `PollDetail.vue`
- [ ] 根据 ShowResult 决定是否显示进度条
- [ ] 主人可见"查看记录"按钮
- [ ] 主人可见"删除投票"按钮
- [ ] 投票记录弹窗（仅主人）

#### Step 15: 我的投票列表
- [ ] 创建 `MyPolls.vue`
- [ ] 显示我创建的所有投票
- [ ] 每个投票显示 Token
- [ ] 复制 Token 功能
- [ ] 管理按钮（查看/删除）

---

### 阶段六：前端 - 管理员面板（Day 6）

#### Step 16: 管理员面板
- [ ] 创建 `AdminPanel.vue`
- [ ] 统计卡片（投票数、用户数、投票人次）
- [ ] 用户列表（表格）
    - 显示用户名、密码、角色
    - 删除按钮
- [ ] 批量操作
    - "删除所有投票"按钮

---

## 技术要点

### JWT 认证流程
```
1. 用户登录 → 后端验证 → 生成 JWT Token
2. 前端存储 Token（localStorage）
3. 每次 API 请求携带 Token（Header: Authorization: Bearer <token>）
4. 后端中间件验证 Token → 提取用户信息
```

### Token 生成（访问投票）
```go
func generateToken() string {
    b := make([]byte, 16)
    rand.Read(b)
    return hex.EncodeToString(b)
}
```

### 权限控制逻辑
- **未登录**：只能查看投票内容，不能投票
- **已登录**：可以投票（但每个投票只能投一次）
- **主人**：可以查看投票记录、删除投票
- **管理员**：可以查看所有数据、删除任何内容

---

## API 接口清单

### 认证相关
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| POST | `/api/auth/register` | 注册 | 公开 |
| POST | `/api/auth/login` | 登录 | 公开 |
| GET | `/api/auth/me` | 获取当前用户 | 登录 |

### 投票相关
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/polls` | 获取我的投票列表 | 登录 |
| GET | `/api/polls/token/:token` | 通过 Token 获取投票 | 公开 |
| POST | `/api/polls` | 创建投票 | 登录 |
| POST | `/api/polls/:id/vote` | 投票 | 登录 |
| DELETE | `/api/polls/:id` | 删除投票 | 主人 |
| GET | `/api/polls/:id/results` | 获取投票结果 | 主人 |
| GET | `/api/polls/:id/records` | 获取投票记录 | 主人 |

### 管理员相关
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/admin/stats` | 统计数据 | 管理员 |
| GET | `/api/admin/users` | 用户列表 | 管理员 |
| DELETE | `/api/admin/users/:id` | 删除用户 | 管理员 |
| DELETE | `/api/admin/polls/all` | 删除所有投票 | 管理员 |

---

## 前端页面结构

```
frontend/src/
├── router/
│   └── index.ts           # 路由配置
├── views/
│   ├── Login.vue          # 登录页
│   ├── Register.vue       # 注册页
│   ├── Home.vue           # 主页（Token 输入）
│   ├── PollDetail.vue     # 投票详情
│   ├── MyPolls.vue        # 我的投票
│   └── AdminPanel.vue     # 管理员面板
├── components/
│   └── common/            # 公共组件
├── api.ts                 # API 封装（添加认证相关）
├── App.vue               # 主应用
└── main.ts               # 入口
```

---

## 开发时间估算

| 阶段 | 任务 | 预计时间 |
|------|------|----------|
| Day 1 | 数据库 + 认证 API | 4-6 小时 |
| Day 2 | 投票管理 API | 4-6 小时 |
| Day 3 | 管理员 API | 2-3 小时 |
| Day 4 | 登录注册页面 | 3-4 小时 |
| Day 5 | 主页 + 投票详情 | 4-6 小时 |
| Day 6 | 管理员面板 + 联调 | 3-4 小时 |

**总计**：约 6 天完成

---

## 优先级

### P0（必须）
- 用户注册/登录
- JWT 认证
- 创建投票生成 Token
- Token 访问投票
- 实名投票（记录谁投的）

### P1（重要）
- 主人权限（删除、查看记录）
- 结果可见性控制
- 我的投票列表

### P2（可选）
- 管理员面板
- 统计数据
- 用户管理

---

## 风险与注意事项

1. **数据库迁移**：现有数据需要处理
   - 解决方案：创建新表，逐步迁移

2. **Token 唯一性**：32 位随机字符串
   - 碰撞概率极低（16^32）
   - 生成后检查唯一性

3. **密码安全**：必须使用 bcrypt 哈希
   - 不能明文存储

4. **JWT 安全**：
   - 设置合理的过期时间（7 天）
   - 存储在 localStorage（有 XSS 风险）
   - 后续可考虑 httpOnly cookie

5. **权限控制**：
   - 所有 API 都要检查权限
   - 防止越权访问

---

## 下一步

从 **阶段一：Step 1** 开始实现：数据库迁移
