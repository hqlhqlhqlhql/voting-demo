投票系统 Demo 任务书（速成版）
超简单的投票系统任务书
千万千万注意这玩意参考下，数据库要改为sqlite就行！！！！！！！！!!!!!
用ai写的任务书，大家觉得有问题直接改就好了，主要是熟悉一下前后端联调，数据库连接
一、项目概述
1.1 项目目标
在linux/wsl上通过一个极简投票系统，让团队快速熟悉全栈开发流程：
- Vue3 组合式 API
- Go/Rust RESTful API
- MySQL 基础操作
- Docker 快速部署
1.2 技术栈
层次
技术
说明
前端
Vue 3 + Vite + axios
简单直接
后端
Go (Gin) 或 Rust (Actix)
二选一
数据库
MySQL
基础 SQL
部署
Docker Compose
一键启动

---
二、功能需求（极简 MVP）
2.1 功能清单
┌─────────────────────────────────────────────────────┐
│                    投票系统 MVP                      │
├─────────────────────────────────────────────────────┤
│  1. 创建投票  │ 输入标题 + 2-4个选项                  │
│  2. 投票列表  │ 展示所有投票                         │
│  3. 参与投票  │ 输入用户名 + 选择选项                 │
│  4. 查看结果  │ 实时显示得票数                        │
└─────────────────────────────────────────────────────┘
2.2 功能约束（简化版）
- 无需注册登录，投票时输入用户名即可
- 只支持单选
- 无截止时间
- 允许重复投票（可自行实现防重复）

---
三、数据库设计
3.1 数据结构
┌─────────────┐         ┌─────────────────────┐
│    polls    │         │     poll_options    |
├─────────────┤         ├─────────────────────┤
│ id          │────┐    │ id                  │
│ title       │    └────│ poll_id             │
│ created_at  │         │ content             │
└─────────────┘         │ vote_count          │
                        └─────────────────────┘
3.2 建表语句（参考）
CREATE TABLE polls (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE poll_options (
    id INT AUTO_INCREMENT PRIMARY KEY,
    poll_id INT NOT NULL,
    content VARCHAR(200) NOT NULL,
    vote_count INT DEFAULT 0,
    FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
);

---
四、API 接口设计
方法
路径
功能
说明
GET
/api/polls
获取投票列表
返回所有投票及选项
GET
/api/polls/:id
获取投票详情
单个投票+选项+当前票数
POST
/api/polls
创建投票
title + options[]
POST
/api/polls/:id/vote
投票
username + optionId
DELETE
/api/polls/:id
删除投票
可选功能
响应格式建议：
{
    "code": 0,
    "message": "ok",
    "data": {}
}

---
五、项目结构建议 （参考）
voting-demo/
├── backend/
│   ├── main.go           # 入口，你可以拆分或单文件
│   ├── models.go         # 数据结构定义
│   ├── handlers.go       # 接口处理
│   ├── database.go       # 数据库连接
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── App.vue       # 主组件
│   │   ├── main.ts       # 入口
│   │   └── api.ts        # 请求封装（自己设计）
│   ├── vite.config.ts    # 代理配置
│   └── Dockerfile
├── docker-compose.yml
└── init.sql
结构仅供参考，你可以自由组织

---
六、开发任务（2天）
Day 1 上午：环境搭建 + 项目初始化
# 工具安装（自己查文档）
├── Go: https://go.dev/dl/       → 验收: go version
├── Node.js: https://nodejs.org/ → 验收: node -v
└── Docker:  https://docs.docker.com/engine/install/ubuntu/         → 验收: docker run hello-world

# 项目搭建
├── [ ] 创建项目目录
├── [ ] docker-compose.yml 配置 MySQL
├── [ ] 后端: go mod init + 安装 Gin/GORM
├── [ ] 前端: npm create vite + 安装 axios
└── [ ] 验收: MySQL 能连接，前后端项目能启动
Day 1 下午：实现核心功能
# 后端（按顺序实现）
├── [ ] 数据库连接 + 表结构定义
├── [ ] GET /api/polls      # 列表查询
├── [ ] POST /api/polls     # 创建投票
├── [ ] POST /api/polls/:id/vote  # 投票
├── [ ] CORS 中间件（前端需要）
└── 验收: Postman 或者 apifox 测接口

# 前端
├── [ ] axios 封装（考虑 baseURL、拦截器）
├── [ ] 投票列表展示
├── [ ] 创建投票表单
├── [ ] 投票交互
├── [ ] Vite proxy 配置
└── 验收: 完整流程能跑通
Day 2 上午：Docker 部署 + 功能扩展
# 容器化部署
├── [ ] 编写 backend/Dockerfile
├── [ ] 编写 frontend/Dockerfile
├── [ ] 完善 docker-compose.yml
└── 验收: docker-compose up 一键启动

# 功能扩展（选做，发挥创意）
├── [ ] 防重复投票
├── [ ] 删除投票
└── [ ] ...你想加的功能

---
七、代码提示（非完整代码）
7.1 docker-compose.yml 框架
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root123
      MYSQL_DATABASE: voting
    ports:
      - "3306:3306"
    volumes:
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql

  backend:
    build: ./backend
    # 补全配置...

  frontend:
    build: ./frontend
    # 补全配置...
7.2 后端框架（Go + Gin）
package main

import (
    "github.com/gin-gonic/gin"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

// 定义数据结构
type Poll struct {
    gorm.Model
    Title   string
    Options []PollOption
}

type PollOption struct {
    gorm.Model
    PollID  uint
    Content string
    VoteCount int
}

var db *gorm.DB

func main() {
    // 1. 连接数据库（Docker 用 mysql:3306，本地用 localhost:3306）
    // 2. 自动迁移
    // 3. 注册路由
    // 4. 添加 CORS 中间件
    // 5. 启动服务
}

// 实现这些处理函数
func getPolls(c *gin.Context)      {}
func getPollDetail(c *gin.Context) {}  // 获取单个投票详情
func createPoll(c *gin.Context)    {}
func vote(c *gin.Context)          {}
func deletePoll(c *gin.Context)    {}
// ...
7.3 前端框架（Vue 3）
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import axios from 'axios'

// 封装 axios 实例
const api = axios.create({
  baseURL: '/api',  // 配合 Vite proxy
  timeout: 5000
})

// 定义状态
const polls = ref([])

// 实现这些函数
async function loadPolls() {}
async function createPoll() {}
async function vote() {}
</script>

<template>
  <!-- UI 自己设计 -->
</template>
7.4 vite.config.ts
export default defineConfig({
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
})
7.5 Dockerfile 框架
dockerfile可以只保留构建产物，减小镜像体积，可以研究一下
# 后端
FROM golang:1.21-alpine
WORKDIR /app
# 复制依赖文件 → 安装 → 复制源码 → 编译
EXPOSE 8080
# 自己补充

# 前端
FROM node:20-alpine AS build
WORKDIR /app
# 安装依赖 → 构建
# 自己补充

FROM nginx:alpine
# 复制构建产物
# 自己补充

---
八、验收标准
8.1 基础功能
功能
验收方式
创建投票
能创建投票并保存到数据库
投票列表
能看到所有投票和票数
参与投票
点击选项后票数正确增加
查看结果
票数实时更新

---
九、参考资源
资源
链接
Vue 3 文档
https://cn.vuejs.org/
Gin 框架
https://gin-gonic.com/docs/
GORM 文档
https://gorm.io/docs/
Vite 文档
https://cn.vitejs.dev/
Docker 文档
https://docs.docker.com/

---
十、常见问题
e.g
Q: Docker 容器连不上数据库？
A: 检查网络配置，容器间用服务名（如 mysql），本地用 localhost
Q: 前端跨域？
A: 后端加 CORS 中间件，或用 Vite proxy
Q: GORM 关联查询？
A: 使用 Preload("Options") 预加载关联数据
Q: 没思路怎么办？
A: 先跑通最简单的：返回静态数据 → 接数据库 → 加前端

---
Vibe Coding, enjoy the process! 🎉
姓名
项目地址
蒋睿智

杨燊杰
https://github.com/xboHodx/toupiao-demo
林润新
https://github.com/Mico-rstar/PollDemo
魏琪霖
https://github.com/x12w/simple-vote-system
黄坤龙
https://github.com/Lucky945H/veryeazydemo.git
黄皓炜
https://github.com/vio-vv/voting-demo
