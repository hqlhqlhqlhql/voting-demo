# 投票系统

一个基于 Go + Gin + SQLite 和 Vue 3 + TDesign 的简易投票系统，支持 Docker 一键部署。

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat&logo=go)
![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat&logo=vue.js&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker)

## ✨ 功能特性

- 🗳️ **创建投票** - 支持自定义标题和 2-4 个选项
- 📊 **实时结果** - 投票后实时显示得票数和百分比
- 📱 **响应式设计** - 移动端单列，PC 端两栏布局
- 🗑️ **删除投票** - 支持删除已创建的投票
- 🐳 **Docker 部署** - 一键构建和启动
- 💾 **数据持久化** - SQLite 数据库存储

## 🛠️ 技术栈

### 后端
- Go 1.24 + Gin 框架
- SQLite + GORM
- RESTful API

### 前端
- Vue 3 (Composition API)
- Vite 构建工具
- TDesign Vue Next UI 组件库
- Axios

### 部署
- Docker + Docker Compose
- Nginx

## 📦 快速开始

### Docker 部署（推荐）

```bash
# 克隆项目
git clone https://github.com/hqlhqlhqlhql/voting-demo.git
cd voting-demo

# 构建镜像
docker build --network host -t voting-backend ./backend
docker build --network host -t voting-frontend ./frontend

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

访问：http://localhost

### 本地开发

**后端**：
```bash
cd backend
go run main.go
```
访问：http://localhost:8080

**前端**：
```bash
cd frontend
npm install
npm run dev
```
访问：http://localhost:5173

## 📁 项目结构

```
voting-demo/
├── backend/              # Go 后端
│   ├── main.go          # 主程序
│   ├── Dockerfile       # 后端镜像
│   └── go.mod           # Go 依赖
├── frontend/            # Vue 前端
│   ├── src/
│   │   ├── App.vue      # 主组件
│   │   ├── api.ts       # API 封装
│   │   └── main.ts      # 入口
│   ├── Dockerfile       # 前端镜像
│   └── nginx.conf       # Nginx 配置
├── docker-compose.yml   # Docker 编排
├── DEVELOPMENT.md       # 开发文档
└── PROGRESS.md          # 开发进度
```

## 🔌 API 接口

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/api/polls` | 获取投票列表 |
| GET | `/api/polls/:id` | 获取投票详情 |
| POST | `/api/polls` | 创建投票 |
| POST | `/api/polls/:id/vote` | 投票 |
| DELETE | `/api/polls/:id` | 删除投票 |

### 请求示例

**创建投票**：
```json
POST /api/polls
{
  "title": "本周最佳方案",
  "options": ["方案 A", "方案 B", "方案 C"]
}
```

**投票**：
```json
POST /api/polls/1/vote
{
  "username": "张三",
  "optionId": 2
}
```

**响应格式**：
```json
{
  "code": 0,
  "message": "ok",
  "data": { ... }
}
```

## 🎨 界面预览

### 移动端（< 900px）
- 单列布局
- 投票列表垂直排列
- 统计信息在底部

### 桌面端（≥ 900px）
- Grid 两栏布局
- 左侧：投票列表（主内容）
- 右侧：统计信息（360px 固定宽度）

## 📊 开发进度

详见 [PROGRESS.md](PROGRESS.md)

## 📝 待办事项

- [ ] 防重复投票（IP 限制）
- [ ] 投票截止时间
- [ ] 用户认证与权限
- [ ] 实时更新（WebSocket）
- [ ] 投票结果导出

## 🙏 致谢

- [Vue.js](https://vuejs.org/)
- [Gin](https://gin-gonic.com/)
- [TDesign](https://tdesign.tencent.com/)
- [GORM](https://gorm.io/)
