# 声明代理参数（可选，用于构建时）
ARG HTTP_PROXY
ARG HTTPS_PROXY
ARG NO_PROXY

# 多阶段构建 - 构建阶段
FROM golang:1.24-alpine AS builder

# 再次声明（每个 FROM 都需要）
ARG HTTP_PROXY
ARG HTTPS_PROXY
ARG NO_PROXY

WORKDIR /app

# 使用阿里云镜像源
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 安装构建依赖 (SQLite 需要 gcc)
RUN apk add --no-cache git gcc musl-dev

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o voting-server main.go

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 使用阿里云镜像源
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 安装运行时依赖
RUN apk --no-cache add ca-certificates

# 创建数据目录
RUN mkdir -p /app/data

# 从构建阶段复制二进制文件
COPY --from=builder /app/voting-server .

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./voting-server"]
