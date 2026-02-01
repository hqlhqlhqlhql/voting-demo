# 投票系统 - 开发进度记录

**项目时间**: 2026-01-30
**技术栈**: Go + Gin + SQLite / Vue 3 + TDesign / Docker

---

## 开发进度

### ✅ 已完成 (100%)

#### 后端开发
- [x] 项目初始化（go mod, 依赖安装）
- [x] 数据库设计（Polls, PollOptions 表）
- [x] API 接口实现
  - [x] GET /api/polls - 获取投票列表
  - [x] GET /api/polls/:id - 获取投票详情
  - [x] POST /api/polls - 创建投票
  - [x] POST /api/polls/:id/vote - 投票
  - [x] DELETE /api/polls/:id - 删除投票
- [x] SQLite 数据持久化（/app/data/voting.db）
- [x] CORS 中间件配置
- [x] 统一响应格式（{code, message, data}）

#### 前端开发
- [x] 项目初始化（Vite + Vue 3 + TypeScript）
- [x] TDesign 组件库集成
- [x] 响应式布局
  - [x] 移动端：单列布局
  - [x] PC端：Grid 两栏布局（主内容 + 侧边栏）
- [x] 功能实现
  - [x] 投票列表展示（带进度条）
  - [x] 创建投票（动态 2-4 个选项）
  - [x] 参与投票（用户名 + 选项选择）
  - [x] 删除投票（二次确认）
  - [x] 实时统计信息
- [x] API 封装（axios + baseURL）
- [x] Vite 代理配置

#### Docker 部署
- [x] 后端 Dockerfile（多阶段构建 + 国内镜像源）
- [x] 前端 Dockerfile（nginx + 静态文件服务）
- [x] nginx 配置（API 代理 + SPA 路由）
- [x] docker-compose.yml（服务编排）
- [x] 数据持久化（volume 挂载）

### ⚠️ 待修复
- [ ] 进度条显示问题（可能需要调整 TDesign Progress 组件）

### 📝 待优化功能
- [ ] 防重复投票（IP 限制 / 用户标识）
- [ ] 投票截止时间
- [ ] 用户认证与权限管理
- [ ] 投票结果导出
- [ ] 实时更新（WebSocket）

---

## 技术要点

### 响应式布局实现
```css
/* 移动端：单列，PC端：两栏 */
.layout {
  display: grid;
  gap: 1rem;
}

@media (min-width: 900px) {
  .layout {
    grid-template-columns: 1fr 360px;
  }
}
```

### Docker 网络问题解决
使用 `--network host` 构建镜像，绕过 WSL2 DNS 问题：
```bash
docker build --network host -t voting-backend ./backend
docker build --network host -t voting-frontend ./frontend
```

### SQLite 数据持久化
```go
dataDir := "/app/data"
os.MkdirAll(dataDir, 0755)
dbPath := dataDir + "/voting.db"
```

Docker volume:
```yaml
volumes:
  - ./data:/app/data
```

---

## 项目结构
```
voting-demo/
├── backend/
│   ├── main.go          # 后端主文件
│   ├── Dockerfile       # 后端镜像构建
│   ├── go.mod / go.sum  # Go 依赖管理
│   └── .dockerignore
├── frontend/
│   ├── src/
│   │   ├── App.vue      # 主组件
│   │   ├── main.ts      # 入口文件
│   │   ├── api.ts       # API 封装
│   │   └── style.css    # 全局样式
│   ├── Dockerfile       # 前端镜像构建
│   ├── nginx.conf       # Nginx 配置
│   ├── vite.config.ts   # Vite 配置
│   └── .dockerignore
├── docker-compose.yml   # 容器编排
├── DEVELOPMENT.md       # 开发流程文档
├── PROGRESS.md          # 开发进度记录（本文件）
└── data/                # SQLite 数据存储
```

---

## 部署方式

### 本地开发
```bash
# 后端
cd backend
go run main.go

# 前端
cd frontend
npm run dev
```

### Docker 部署
```bash
# 构建镜像
docker build --network host -t voting-backend ./backend
docker build --network host -t voting-frontend ./frontend

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

访问：http://localhost

---

## 已知问题

### 1. 进度条显示
**问题**: TDesign Progress 组件可能不显示
**原因**: 组件 theme 或配置问题
**待修复**: 调整组件配置

### 2. WSL2 DNS 问题
**问题**: Docker 构建时 DNS 解析失败
**解决**: 使用 `--network host` + 阿里云镜像源

---

## 开发时间线

| 时间 | 阶段 | 内容 |
|------|------|------|
| Day 1 上午 | 环境搭建 | Go, Node.js, Docker 安装 |
| Day 1 下午 | 后端开发 | API 接口、数据库连接 |
| Day 1 晚上 | 前端开发 | 界面、功能实现 |
| Day 2 上午 | Docker 部署 | 镜像构建、compose 配置 |
| Day 2 下午 | 界面优化 | 响应式布局重构 |

---

## 参考资源

- [Vue 3 文档](https://cn.vuejs.org/)
- [Gin 框架](https://gin-gonic.com/docs/)
- [GORM 文档](https://gorm.io/docs/)
- [TDesign Vue Next](https://tdesign.tencent.com/vue-next/overview)
- [Docker 文档](https://docs.docker.com/)
