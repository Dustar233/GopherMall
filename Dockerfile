# 第一阶段：构建编译阶段
FROM golang:1.21-alpine AS builder

# 设置环境变量，启用 Go Modules 并配置代理加速
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app
# 复制 go.mod 和 go.sum 并下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制全部代码
COPY . .

# 编译两个微服务，输出到 /app/bin 目录下
RUN go build -o /app/bin/gateway ./cmd/gateway/main.go
RUN go build -o /app/bin/order_svc ./cmd/order_svc/main.go


# 第二阶段：生产运行阶段 (极其干净、体积极小的 alpine 镜像)
FROM alpine:latest

WORKDIR /root/
# 设置时区
RUN apk --no-cache add tzdata

# 从第一阶段拷贝编译好的二进制文件
COPY --from=builder /app/bin/gateway .
COPY --from=builder /app/bin/order_svc .

# 暴露网关端口
EXPOSE 8080
EXPOSE 50051

# 默认启动网关 (实际通过 docker-compose 会指定具体启动哪个)
CMD ["./gateway"]