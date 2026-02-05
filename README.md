# 投票系统

一个简单易用的在线投票系统，支持单选和多选投票，基于 Token 分享，实时显示结果。

## ✨ 功能特性

### 用户功能
- 🔐 **用户认证** - 注册/登录，JWT Token 认证
- 🗳️ **创建投票** - 自定义标题、选项（2-10个）
- ⚙️ **灵活配置**
  - 单选/多选投票（从N个选项中选M个）
  - 结果公开/私密设置
- 🔗 **Token 分享** - 32位随机Token，方便分享投票链接
- 📊 **实时结果** - 投票后立即显示结果，支持排名切换
- 👮 **权限管理** - 投票创建者可查看记录、删除投票

### 管理员功能
- 👥 **用户管理** - 查看所有用户（包括密码），删除用户
- 📋 **投票管理** - 查看所有投票，可按创建者筛选
- 🗑️ **批量操作** - 删除所有投票
- 📈 **统计面板** - 用户数、投票数、投票人次统计

### 界面特性
- 📱 **响应式设计** - PC 和移动端自适应
- 🎨 **现代UI** - 基于 TDesign Vue Next 组件库
- ⚡ **快速体验** - 登录后顶栏立即显示

## 🛠️ 技术栈

### 后端
- **语言**: Go 1.24+
- **框架**: Gin Web Framework
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT (go-jose)
- **密码**: bcrypt (cost=12)

### 前端
- **框架**: Vue 3 + TypeScript
- **构建工具**: Vite
- **UI库**: TDesign Vue Next
- **路由**: Vue Router 4
- **HTTP**: Axios

## 🚀 快速开始

### 环境要求
- Go 1.24+
- Node.js 18+
- npm 或 pnpm

### 1. 克隆项目
```bash
git clone https://github.com/hqlhqlhqlhql/voting-demo.git
cd voting-demo
```

### 2. 启动后端
```bash
cd backend
go run main.go
```

后端将运行在 `http://localhost:8080`

### 3. 启动前端
```bash
cd frontend
npm install
npm run dev
```

前端将运行在 `http://localhost:5174`

### 4. 访问系统
打开浏览器访问 `http://localhost:5174`

**默认管理员账户**:
- 用户名: `admin`
- 密码: `admin123`

## 📦 部署

### 使用 Docker Compose（推荐）

```bash
# 在项目根目录
docker-compose up -d
```

服务将运行在：
- 前端: `http://localhost:3000`
- 后端: `http://localhost:8080`

### 手动部署

#### 后端
```bash
cd backend
go build -o voting-server main.go
./voting-server
```

#### 前端
```bash
cd frontend
npm run build
# 将 dist 目录部署到 nginx 或其他静态服务器
```

## 📖 使用说明

### 创建投票
1. 登录系统
2. 点击"创建新投票"
3. 填写标题和选项（2-10个）
4. 选择配置：
   - **最多可选**: 1=单选，>1=多选
   - **结果显示**: 开启后所有人可见
5. 点击"创建"

### 参与投票
1. 获取投票 Token（32位随机字符串）
2. 在主页输入 Token
3. 选择选项并提交

### 管理投票
- 进入"我的投票"查看所有创建的投票
- 复制 Token 分享给他人
- 查看投票记录（创建者）
- 删除投票

## 📁 项目结构

```
voting-demo/
├── backend/           # Go 后端
│   ├── main.go       # 主程序
│   └── data/         # SQLite 数据库
├── frontend/         # Vue 前端
│   ├── src/
│   │   ├── api.ts           # API 封装
│   │   ├── components/      # 组件
│   │   │   └── CreatePollDialog.vue
│   │   ├── views/           # 页面
│   │   │   ├── Login.vue
│   │   │   ├── Register.vue
│   │   │   ├── Home.vue
│   │   │   ├── PollDetail.vue
│   │   │   ├── MyPolls.vue
│   │   │   └── AdminPanel.vue
│   │   ├── router/          # 路由
│   │   └── App.vue          # 主应用
│   └── package.json
├── ERRORS.md          # 错误排查文档
├── DEVELOPMENT.md     # 开发指南
└── README.md          # 本文件
```

## 🔧 开发

### 添加新功能
1. 后端: 在 `backend/main.go` 添加 API
2. 前端: 在 `frontend/src/api.ts` 添加接口调用
3. 页面: 在 `frontend/src/views/` 创建或修改组件

### 调试技巧
- 后端日志: 查看终端输出
- 前端调试: 按 F12 打开浏览器开发者工具
- 数据库: 使用 SQLite 客户端查看 `data/voting.db`

### 常见问题
参见 [ERRORS.md](./ERRORS.md) 文档

## 🔐 安全说明

### 密码存储
- 使用 bcrypt 加密（cost=12）
- 密码永远不会返回给前端
- 测试环境管理员可在管理面板查看密码（生产环境应移除）

### 认证机制
- JWT Token，7天有效期
- Token 存储在 localStorage
- API 请求自动携带 Token

### 权限控制
- 普通用户: 只能操作自己的投票
- 管理员: 可查看和删除所有数据
- 投票创建者: 可查看记录和删除投票

## 📝 API 文档

### 认证接口
- `POST /api/auth/register` - 注册
- `POST /api/auth/login` - 登录

### 投票接口
- `GET /api/polls` - 获取我的投票列表（管理员看全部）
- `GET /api/polls/token/:token` - 通过 Token 获取投票
- `POST /api/polls` - 创建投票
- `POST /api/polls/:id/vote` - 投票（支持多选）
- `DELETE /api/polls/:id` - 删除投票
- `GET /api/polls/:id/records` - 获取投票记录（仅创建者）

### 管理员接口
- `GET /api/admin/stats` - 获取统计数据
- `GET /api/admin/users` - 获取用户列表
- `DELETE /api/admin/users/:id` - 删除用户
- `DELETE /api/admin/polls/all` - 删除所有投票

## 🐛 已知问题

1. **性能**
   - 登录稍慢（bcrypt 加密，约400ms）
   - 移动端首次加载较慢（建议使用生产构建）

2. **移动端**
   - 部分页面可能超出屏幕范围（待优化）

## 📄 许可证

本项目仅供学习和测试使用。

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📮 联系方式

- GitHub: [@hqlhqlhqlhql](https://github.com/hqlhqlhqlhql)

---

**注意**: 本系统为学习和演示项目，不建议直接用于生产环境。生产环境部署前请务必：
- 移除管理面板的密码明文显示
- 使用 PostgreSQL 或 MySQL 替代 SQLite
- 配置 HTTPS
- 添加速率限制
- 完善错误处理和日志记录
