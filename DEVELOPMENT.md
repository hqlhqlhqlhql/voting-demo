# 投票系统开发流程记录

## 项目概述
- **后端**：Go + Gin + SQLite
- **前端**：Vue 3 + Vite + TDesign
- **部署**：Docker Compose + nginx

---

## 一、项目初始化

### 1.1 创建项目目录
```bash
mkdir -p /home/hql/voting-demo/backend
mkdir -p /home/hql/voting-demo/frontend
```

### 1.2 后端初始化
```bash
cd /home/hql/voting-demo/backend
go mod init voting-demo
```

### 1.3 安装后端依赖
```bash
go get -u github.com/gin-gonic/gin github.com/gin-contrib/cors gorm.io/gorm gorm.io/driver/sqlite
```

### 1.4 前端初始化
```bash
cd /home/hql/voting-demo/frontend
npm create vite@latest . -- --template vue-ts
npm install
```

### 1.5 安装前端依赖
```bash
# TDesign 组件库
npm install tdesign-vue-next tdesign-icons-vue-next

# HTTP 客户端
npm install axios
```

---

## 二、后端开发

### 2.1 数据库设计
```go
// Poll 投票表
type Poll struct {
    ID      uint         `json:"id" gorm:"primaryKey"`
    Title   string       `json:"title" gorm:"not null"`
    Options []PollOption `json:"options" gorm:"foreignKey:PollID;constraint:OnDelete:CASCADE"`
}

// PollOption 投票选项表
type PollOption struct {
    ID        uint `json:"id" gorm:"primaryKey"`
    PollID    uint `json:"poll_id" gorm:"not null"`
    Content   string `json:"content" gorm:"not null"`
    VoteCount int   `json:"vote_count" gorm:"default:0"`
}
```

### 2.2 API 接口设计
| 方法 | 路径 | 功能 |
|------|------|------|
| GET | /api/polls | 获取投票列表 |
| GET | /api/polls/:id | 获取投票详情 |
| POST | /api/polls | 创建投票 |
| POST | /api/polls/:id/vote | 投票 |
| DELETE | /api/polls/:id | 删除投票 |

### 2.3 CORS 配置
```go
r.Use(cors.New(cors.Config{
    AllowAllOrigins:  true,
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: false,
}))
```

### 2.4 SQLite 数据持久化
```go
func initDB() {
    // 确保数据目录存在
    dataDir := "/app/data"
    os.MkdirAll(dataDir, 0755)

    // 连接数据库
    dbPath := dataDir + "/voting.db"
    db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})

    // 自动迁移
    db.AutoMigrate(&Poll{}, &PollOption{})
}
```

---

## 三、前端开发

### 3.1 Vite 代理配置
```typescript
// vite.config.ts
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
})
```

### 3.2 引入 TDesign
```typescript
// main.ts
import TDesign from 'tdesign-vue-next'
import 'tdesign-vue-next/es/style/index.css'

app.use(TDesign)
```

### 3.3 API 封装
```typescript
// api.ts
import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 5000
})

export const pollsApi = {
  getPolls: () => api.get('/polls'),
  getPollDetail: (id: number) => api.get(`/polls/${id}`),
  createPoll: (data: { title: string; options: string[] }) =>
    api.post('/polls', data),
  vote: (id: number, data: { username: string; optionId: number }) =>
    api.post(`/polls/${id}/vote`, data),
  deletePoll: (id: number) => api.delete(`/polls/${id}`)
}
```

### 3.4 核心功能实现
- **投票列表**：使用 `t-card` + `t-loading` 展示
- **创建投票**：使用 `t-dialog` + `t-input` 动态添加选项（2-4个）
- **参与投票**：使用 `t-radio-group` 选择选项
- **结果展示**：使用 `t-progress` 显示得票比例

---

## 四、Docker 部署

### 4.1 后端 Dockerfile
```dockerfile
# 多阶段构建
FROM golang:1.24-alpine AS builder

# 使用阿里云镜像源（解决 DNS 问题）
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 安装构建依赖
RUN apk add --no-cache git gcc musl-dev

# 编译
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o voting-server main.go

# 运行阶段
FROM alpine:latest
WORKDIR /app
RUN apk --no-cache add ca-certificates
RUN mkdir -p /app/data
COPY --from=builder /app/voting-server .
EXPOSE 8080
CMD ["./voting-server"]
```

### 4.2 前端 Dockerfile
```dockerfile
# 构建阶段
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# 运行阶段 - nginx
FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### 4.3 Nginx 配置
```nginx
server {
    listen 80;
    root /usr/share/nginx/html;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    # API 代理
    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 4.4 Docker Compose
```yaml
version: "3.8"

services:
  backend:
    image: voting-backend
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data  # 数据持久化
    restart: unless-stopped

  frontend:
    image: voting-frontend
    ports:
      - "80:80"
    depends_on:
      - backend
    restart: unless-stopped
```

---

## 五、构建和部署

### 5.1 构建镜像（解决 WSL2 DNS 问题）
```bash
# 使用 --network host 让容器使用宿主机网络
docker build --network host -t voting-backend ./backend
docker build --network host -t voting-frontend ./frontend
```

### 5.2 启动服务
```bash
docker-compose up -d
```

### 5.3 查看日志
```bash
docker-compose logs -f
```

---

## 六、常见问题与解决方案

### 6.1 Go 版本冲突
**问题**：`go.mod requires go >= 1.24.0 (running go 1.21.13)`
**解决**：更新 Dockerfile 使用 `golang:1.24-alpine`

### 6.2 CORS 配置冲突
**问题**：`panic: conflict settings: all origins enabled`
**解决**：不要同时设置 `AllowOrigins` 和 `AllowAllOrigins`

### 6.3 Docker 容器 DNS 解析失败
**问题**：`fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main: DNS lookup error`
**解决**：
1. 使用国内镜像源：`mirrors.aliyun.com`
2. 使用 `--network host` 构建

### 6.4 代理配置对 Docker 无效
**问题**：Clash 代理对 Docker 容器无效
**解决**：
1. 配置 Docker daemon 使用代理
2. 或使用 `--network host` 构建镜像

### 6.5 SQLite 数据持久化
**问题**：容器重启后数据丢失
**解决**：使用 volume 挂载数据目录
```yaml
volumes:
  - ./data:/app/data
```

---

## 七、项目结构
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
│   │   └── api.ts       # API 封装
│   ├── Dockerfile       # 前端镜像构建
│   ├── nginx.conf       # Nginx 配置
│   └── .dockerignore
├── docker-compose.yml   # 容器编排
└── data/                # SQLite 数据存储
```

---

## 八、验收标准
- [x] 能创建投票并保存到数据库
- [x] 能看到所有投票和票数
- [x] 点击选项后票数正确增加
- [x] 票数实时更新显示
- [x] Docker 一键部署

---

## 九、参考资源
- [Vue 3 文档](https://cn.vuejs.org/)
- [Gin 框架](https://gin-gonic.com/docs/)
- [GORM 文档](https://gorm.io/docs/)
- [TDesign Vue Next](https://tdesign.tencent.com/vue-next/overview)
- [Docker 文档](https://docs.docker.com/)
