# GopherMall: High-Concurrency Seckill System / 高并发秒杀系统

[English](#english) | [中文](#chinese)

---

<a id="english"></a>
# GopherMall: High-Concurrency Seckill System

A high-performance seckill (flash sale) system built with Go, designed to handle massive concurrent traffic spikes. It implements a microservices architecture with API Gateway, Redis caching, RabbitMQ message queue, and MySQL persistence.

## Features

- **High Concurrency Support**: Leverages Redis Lua scripts for atomic inventory operations
- **Microservices Architecture**: Separates API Gateway and Order Service for scalability
- **Asynchronous Processing**: Uses RabbitMQ for peak load reduction
- **gRPC Communication**: Efficient inter-service communication with Protocol Buffers
- **Real-time Inventory**: Redis-based stock management with instant updates
- **User Protection**: Prevents duplicate purchases through multiple layers
- **Modern UI**: Vue.js and Tailwind CSS frontend with real-time updates

## Architecture

```
┌─────────────┐
│   Browser   │
└──────┬──────┘
       │
       ▼
┌──────────────────────────────┐
│   API Gateway (Gin)         │
│   - Stock query             │
│   - Seckill request         │
│   - Order status check      │
└──────┬───────────────────────┘
       │
       ├───────────────┐
       │               │
       ▼               ▼
┌──────────────┐  ┌──────────────┐
│    Redis     │  │   RabbitMQ   │
│   (Stock)    │  │  (Message    │
│              │  │   Queue)     │
└──────────────┘  └──────┬───────┘
                         │
                         ▼
                 ┌──────────────────┐
                 │  Order Service   │
                 │     (gRPC)       │
                 └────────┬─────────┘
                          │
                          ▼
                   ┌──────────────┐
                   │    MySQL     │
                   │ (Orders DB)  │
                   └──────────────┘
```

## Project Structure

```
.
├── cmd/
│   ├── gateway/         # API Gateway service
│   └── order_svc/       # Order microservice
├── pb/                  # Protocol Buffer definitions
├── scripts/             # Database initialization scripts
├── deployments/         # Docker Compose configurations
├── Dockerfile           # Multi-stage Docker build
└── index.html           # Frontend UI
```

## Prerequisites

- Docker and Docker Compose
- Go 1.21 or later
- Make (optional)

## Quick Start

### 1. Start Infrastructure

```bash
cd deployments
docker-compose up -d
```

This will start:
- MySQL (port 3306)
- Redis (port 6379)
- RabbitMQ (ports 5672, 15672)

### 2. Initialize Database

The database will be automatically initialized when MySQL starts. The initialization script (`scripts/init.sql`) will:
- Create the `gophermall` database
- Create `product` and `order_info` tables
- Insert sample product data

### 3. Build and Run Services

#### Option A: Using Docker

```bash
# Build the Docker image
docker build -t gophermall .

# Run API Gateway
docker run -p 8080:8080 --network host gophermall ./gateway

# Run Order Service (in another terminal)
docker run --network host gophermall ./order_svc
```

#### Option B: Local Development

```bash
# Run API Gateway
go run cmd/gateway/main.go

# Run Order Service (in another terminal)
go run cmd/order_svc/main.go
```

### 4. Access the Application

- **Frontend UI**: Open `index.html` in your browser
- **API Gateway**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)

## API Endpoints

### Stock Management

- `GET /product/stock?product_id={id}` - Get current stock
- `POST /admin/stock?product_id={id}&stock={count}` - Reset stock (admin)

### Seckill Operations

- `POST /seckill?user_id={id}&product_id={id}` - Initiate seckill purchase
- `GET /seckill/result?user_id={id}&product_id={id}` - Check order status

## How It Works

### Seckill Flow

1. **Stock Check**: User requests seckill → Gateway checks Redis stock
2. **Inventory Deduction**: Redis Lua script atomically decrements stock and marks user
3. **Message Queue**: Successful purchase sends message to RabbitMQ
4. **Async Processing**: Order Service consumes message and creates order in MySQL
5. **Status Query**: User polls order status via Gateway → gRPC → Order Service

### Protection Mechanisms

- **Redis Lua Script**: Ensures atomic stock operations
- **User Set Tracking**: Prevents duplicate purchases in Redis
- **Database Unique Index**: Final protection against duplicate orders
- **Async Processing**: Decouples request handling from order creation

## Configuration

### Database Connection

Edit `cmd/order_svc/main.go`:

```go
dsn := "root:root@tcp(127.0.0.1:3306)/gophermall?charset=utf8mb4&parseTime=True&loc=Local"
```

### Redis Connection

Edit `cmd/gateway/main.go`:

```go
rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
```

### RabbitMQ Connection

Edit both `cmd/gateway/main.go` and `cmd/order_svc/main.go`:

```go
mqConn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
```

## Development

### Generate Protocol Buffer Code

```bash
# Install protoc compiler
apt-get install protobuf-compiler

# Install Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate code
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pb/order.proto
```

## License

This project is licensed under the MIT License - see the LICENSE file for details.

---

<a id="chinese"></a>
# GopherMall: 高并发秒杀系统

一个基于 Go 语言构建的高性能秒杀(闪购)系统，旨在处理大规模并发流量峰值。它采用微服务架构，包含 API 网关、Redis 缓存、RabbitMQ 消息队列和 MySQL 持久化存储。

## 功能特性

- **高并发支持**: 利用 Redis Lua 脚本实现原子性的库存操作
- **微服务架构**: 分离 API 网关和订单服务，提高可扩展性
- **异步处理**: 使用 RabbitMQ 实现流量削峰
- **gRPC 通信**: 使用 Protocol Buffers 实现高效的微服务间通信
- **实时库存**: 基于 Redis 的库存管理，支持即时更新
- **用户保护**: 通过多层机制防止重复购买
- **现代 UI**: 使用 Vue.js 和 Tailwind CSS 构建的前端，支持实时更新

## 系统架构

```
┌─────────────┐
│   浏览器    │
└──────┬──────┘
       │
       ▼
┌──────────────────────────────┐
│   API 网关 (Gin)            │
│   - 库存查询                │
│   - 秒杀请求                │
│   - 订单状态查询            │
└──────┬───────────────────────┘
       │
       ├───────────────┐
       │               │
       ▼               ▼
┌──────────────┐  ┌──────────────┐
│    Redis     │  │   RabbitMQ   │
│   (库存)     │  │  (消息队列)  │
│              │  │              │
└──────────────┘  └──────┬───────┘
                         │
                         ▼
                 ┌──────────────────┐
                 │  订单服务        │
                 │     (gRPC)       │
                 └────────┬─────────┘
                          │
                          ▼
                   ┌──────────────┐
                   │    MySQL     │
                   │ (订单数据库) │
                   └──────────────┘
```

## 项目结构

```
.
├── cmd/
│   ├── gateway/         # API 网关服务
│   └── order_svc/       # 订单微服务
├── pb/                  # Protocol Buffer 定义
├── scripts/             # 数据库初始化脚本
├── deployments/         # Docker Compose 配置
├── Dockerfile           # 多阶段 Docker 构建
└── index.html           # 前端 UI
```

## 前置要求

- Docker 和 Docker Compose
- Go 1.21 或更高版本
- Make (可选)

## 快速开始

### 1. 启动基础设施

```bash
cd deployments
docker-compose up -d
```

这将启动:
- MySQL (端口 3306)
- Redis (端口 6379)
- RabbitMQ (端口 5672, 15672)

### 2. 初始化数据库

数据库会在 MySQL 启动时自动初始化。初始化脚本(`scripts/init.sql`)将:
- 创建 `gophermall` 数据库
- 创建 `product` 和 `order_info` 表
- 插入示例商品数据

### 3. 构建和运行服务

#### 选项 A: 使用 Docker

```bash
# 构建 Docker 镜像
docker build -t gophermall .

# 运行 API 网关
docker run -p 8080:8080 --network host gophermall ./gateway

# 运行订单服务 (在另一个终端)
docker run --network host gophermall ./order_svc
```

#### 选项 B: 本地开发

```bash
# 运行 API 网关
go run cmd/gateway/main.go

# 运行订单服务 (在另一个终端)
go run cmd/order_svc/main.go
```

### 4. 访问应用

- **前端 UI**: 在浏览器中打开 `index.html`
- **API 网关**: http://localhost:8080
- **RabbitMQ 管理界面**: http://localhost:15672 (guest/guest)

## API 接口

### 库存管理

- `GET /product/stock?product_id={id}` - 获取当前库存
- `POST /admin/stock?product_id={id}&stock={count}` - 重置库存 (管理员)

### 秒杀操作

- `POST /seckill?user_id={id}&product_id={id}` - 发起秒杀购买
- `GET /seckill/result?user_id={id}&product_id={id}` - 查询订单状态

## 工作原理

### 秒杀流程

1. **库存检查**: 用户请求秒杀 → 网关检查 Redis 库存
2. **库存扣减**: Redis Lua 脚本原子性地扣减库存并标记用户
3. **消息队列**: 成功购买后发送消息到 RabbitMQ
4. **异步处理**: 订单服务消费消息并在 MySQL 中创建订单
5. **状态查询**: 用户通过网关 → gRPC → 订单服务查询订单状态

### 保护机制

- **Redis Lua 脚本**: 确保库存操作的原子性
- **用户集合追踪**: 在 Redis 中防止重复购买
- **数据库唯一索引**: 防止重复订单的最后一道防线
- **异步处理**: 解耦请求处理和订单创建

## 配置说明

### 数据库连接

编辑 `cmd/order_svc/main.go`:

```go
dsn := "root:root@tcp(127.0.0.1:3306)/gophermall?charset=utf8mb4&parseTime=True&loc=Local"
```

### Redis 连接

编辑 `cmd/gateway/main.go`:

```go
rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
```

### RabbitMQ 连接

编辑 `cmd/gateway/main.go` 和 `cmd/order_svc/main.go`:

```go
mqConn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
```

## 开发指南

### 生成 Protocol Buffer 代码

```bash
# 安装 protoc 编译器
apt-get install protobuf-compiler

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 生成代码
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pb/order.proto
```

## 许可证

本项目采用 MIT 许可证 - 详情请参阅 LICENSE 文件。
