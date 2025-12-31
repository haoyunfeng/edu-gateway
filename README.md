**# Edu Gateway**



基于 Gin + Go-Micro 的微服务网关，集成 Consul、PostgreSQL、Redis。



**## 特性**



\- 🚀 ***\*Gin Web 框架\****: 高性能的 HTTP Web 框架

\- 🔧 ***\*Go-Micro\****: 微服务框架，支持服务注册与发现

\- 📦 ***\*Consul\****: 服务注册中心和配置中心

\- 🗄️ ***\*PostgreSQL\****: 关系型数据库

\- 💾 ***\*Redis\****: 缓存数据库

\- ⚙️ ***\*配置管理\****: 支持本地配置文件和 Consul 配置中心



**## 项目结构**



\```

edu-gateway/

├── cmd/

│   └── server/

│       └── main.go          # 应用入口

├── config/

│   ├── config.yaml          # 配置文件

│   └── config.docker.yaml   # Docker 环境配置

├── sql/

│   ├── create_course_type_table.sql  # 课程类型表

│   └── create_course_table_pg.sql    # 课程表

├── internal/

│   ├── cache/

│   │   └── redis.go         # Redis 客户端

│   ├── config/

│   │   └── config.go        # 配置管理

│   ├── database/

│   │   └── postgres.go      # PostgreSQL 连接

│   ├── handler/

│   │   ├── health.go        # 健康检查处理器

│   │   └── course_type_handler.go # 课程类型处理器

│   ├── middleware/

│   │   ├── cors.go          # 跨域中间件

│   │   ├── logger.go        # 日志中间件

│   │   └── ratelimit.go     # 限流中间件

│   ├── model/

│   │   ├── course.go        # 课程模型

│   │   └── course_type.go   # 课程类型模型

│   ├── repository/

│   │   └── course_type_repository.go # 课程类型仓储

│   ├── router/

│   │   └── router.go        # 路由配置

│   └── service/

│       ├── microservice.go   # Go-Micro 服务

│       └── course_type_service.go # 课程类型服务

├── Dockerfile               # Docker 镜像构建文件

├── docker-compose.yml       # Docker Compose 配置（开发环境）

├── docker-compose.prod.yml  # Docker Compose 配置（生产环境）

├── .dockerignore            # Docker 忽略文件

├── Makefile                 # Make 命令

├── go.mod

├── go.sum

└── README.md

\```



**## 快速开始**



**### 前置要求**



***\*方式一：直接运行（需要本地安装）\****

\- Go 1.21+

\- PostgreSQL

\- Redis

\- Consul



***\*方式二：使用 Docker（推荐，无需本地安装）\****

\- Docker 20.10+

\- Docker Compose 2.0+



**### 安装依赖**



\```bash

go mod download

\```



**### 配置**



编辑 `config/config.yaml` 文件，配置数据库、Redis 和 Consul 连接信息：



\```yaml

server:

  name: "edu-gateway-service"

  address: "0.0.0.0"

  port: 8080

  mode: "debug"



consul:

  address: "127.0.0.1:8500"

  datacenter: "dc1"



database:

  host: "127.0.0.1"

  port: 5432

  user: "postgres"

  password: "postgres"

  dbname: "jidi_db"



redis:

  host: "127.0.0.1"

  port: 6379

  password: ""

  db: 0

\```



**### 初始化数据库**



执行 SQL 脚本创建数据库表（注意执行顺序）：



\```bash

\# 1. 先创建课程类型表（包含初始枚举数据）

PGPASSWORD=jidi_123 psql -h 47.113.220.106 -U jidi -d jidi -f sql/create_course_type_table.sql



\# 2. 再创建课程表（依赖课程类型表）

PGPASSWORD=jidi_123 psql -h 47.113.220.106 -U jidi -d jidi -f sql/create_course_table_pg.sql

\```



***\*课程类型枚举值\****：

\- `CET46` - 四六级

\- `TEACHER` - 教师资格证

\- `FINANCE` - 财会类

\- `EXAM` - 考研考公

\- `EMPLOYMENT` - 就业服务

\- `THESIS` - 论文发表

\- `COOPERATION` - 校企合作

\- `OTHER` - 其他证书



**### 运行服务**



**#### 方式一：直接运行**



\```bash

go run cmd/server/main.go

\```



或者编译后运行：



\```bash

go build -o bin/server cmd/server/main.go

./bin/server

\```



**#### 方式二：使用 Docker Compose（推荐）**



使用 Docker Compose 可以一键启动所有服务（应用、PostgreSQL、Redis、Consul）：



\```bash

\# 构建并启动所有服务

make docker-up

\# 或

docker-compose up -d



\# 查看服务状态

make docker-ps

\# 或

docker-compose ps



\# 查看日志

make docker-logs

\# 或

docker-compose logs -f app



\# 停止服务

make docker-down

\# 或

docker-compose down



\# 清理所有资源（包括数据卷）

make docker-clean

\```



***\*Docker Compose 包含的服务\****：

\- `app` - 应用服务（端口 8080）

\- `postgres` - PostgreSQL 数据库（端口 5432）

\- `redis` - Redis 缓存（端口 6379）

\- `consul` - Consul 服务注册和配置中心（端口 8500）



***\*生产环境部署\****：



如果使用外部数据库和 Redis，可以使用生产环境配置：



\```bash

make docker-prod

\# 或

docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

\```



***\*仅构建 Docker 镜像\****：



\```bash

make docker-build

\# 或

docker build -t jidi-framework:latest .

\```



**## 配置中心**



**### 使用本地配置文件（默认）**



直接运行服务，会自动从 `config/config.yaml` 加载配置。



**### 使用 Consul 配置中心**



设置环境变量 `CONSUL_ADDRESS` 指向 Consul 地址：



\```bash

export CONSUL_ADDRESS=127.0.0.1:8500

go run cmd/server/main.go

\```



配置在 Consul 中的路径为：`jidi-framework/`



**## API 端点**



**### 基础接口**

\- `GET /health` - 健康检查

\- `GET /api/v1/ping` - 测试接口



**### 课程类型接口**

\- `POST /api/v1/course-types` - 创建课程类型

\- `GET /api/v1/course-types` - 获取课程类型列表

\- `GET /api/v1/course-types/:id` - 获取课程类型详情

\- `PUT /api/v1/course-types/:id` - 更新课程类型信息



**## API 使用示例**



**### 1. 获取 Token (登录)**



\```bash

curl -X POST http://localhost:8089/api/v1/login \

  -H "Content-Type: application/json" \

  -d '{"username": "admin", "password": "123456"}'

\```



响应：

\```json

{

​    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",

​    "username": "admin"

}

\```



**### 2. 访问受保护接口 (带上 Token)**



将上一步获取的 Token 放入 `Authorization` 头中：



\```bash

\# 获取课程类型列表

curl -X GET http://localhost:8089/api/v1/course-types \

  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJ1c2VybmFtZSI6ImFkbWluIiwiaXNzIjoiZWR1LWdhdGV3YXkiLCJleHAiOjE3NjcyODMzODcsImlhdCI6MTc2NzE5Njk4N30.OQ35sQbInSLR5epyP18pV7ERxkIDZqtOKLcZecABaQ8"



\# 创建课程类型

curl -X POST http://localhost:8080/api/v1/course-types \

  -H "Authorization: Bearer <YOUR_TOKEN>" \

  -H "Content-Type: application/json" \

  -d '{

​    "code": "JAVA",

​    "name": "Java开发",

​    "description": "Java后端开发课程",

​    "sort_order": 10,

​    "status": 1

  }'

\```



**## 功能模块实现**



**### 网关中间件 (API Gateway Middleware)**

网关集成了以下核心中间件，提供通用的网关能力：



\1. ***\*Request ID\**** (`internal/middleware/logger.go`)

   \- 为每个请求生成唯一的 UUID。

   \- 通过 `X-Request-ID` Header 传递，便于全链路追踪。



\2. ***\*Logger\**** (`internal/middleware/logger.go`)

   \- 记录详细的请求日志，包括请求 ID、耗时、IP、路径等。

   \- 使用 Zap 高性能日志库。



\3. ***\*Auth\**** (`internal/middleware/auth.go`)

   \- JWT 认证中间件。

   \- 验证 `Authorization: Bearer <token>` 头。

   \- 解析 Token 并将用户信息注入上下文。



\4. ***\*CORS\**** (`internal/middleware/cors.go`)

   \- 处理跨域请求，支持自定义 Origin、Methods 和 Headers。



\4. ***\*Rate Limiter\**** (`internal/middleware/ratelimit.go`)

   \- 基于 IP 的令牌桶限流算法。

   \- 防止恶意刷接口和 DDoS 攻击。



**### 课程类型模块 (Course Type)**



该模块采用了分层架构设计：



\1. ***\*Repository 层 (数据访问)\****

   \- `internal/repository/course_type_repository.go`

   \- 实现了对 `course_types` 表的 CRUD 操作：

​     \- `Create`: 保存新的课程类型

​     \- `GetByID` / `GetByCode`: 根据 ID 或 Code 查询

​     \- `List`: 获取所有课程类型列表

​     \- `Update`: 更新课程类型信息



\2. ***\*Service 层 (业务逻辑)\****

   \- `internal/service/course_type_service.go`

   \- 负责处理业务逻辑：

​     \- 在创建前检查 Code 是否已存在

​     \- 将数据库模型转换为 API 响应结构

​     \- 处理默认值（如状态、创建时间等）



\3. ***\*Handler 层 (HTTP 接口)\****

   \- `internal/handler/course_type_handler.go`

   \- 提供 RESTful API 接口处理



**## 开发指南**



**### 添加新的路由**



在 `internal/router/router.go` 中添加路由：



\```go

v1 := router.Group("/api/v1")

{

​    v1.GET("/your-endpoint", yourHandler)

}

\```



**### 添加新的处理器**



在 `internal/handler/` 目录下创建新的处理器文件。



**### 数据库操作**



使用 `database.DB` 进行数据库操作：



\```go

import "jidi-framework/internal/database"



// 使用 database.DB 进行查询

rows, err := database.DB.Query("SELECT * FROM users")

\```



**### Redis 操作**



使用 `cache.RedisClient` 进行 Redis 操作：



\```go

import (

​    "jidi-framework/internal/cache"

​    "context"

)



ctx := cache.GetContext()

err := cache.RedisClient.Set(ctx, "key", "value", 0).Err()

\```



**## 依赖**



\- [Gin](https://github.com/gin-gonic/gin) - Web 框架

\- [Go-Micro](https://go-micro.dev/) - 微服务框架

\- [Consul](https://www.consul.io/) - 服务注册和配置中心

\- [PostgreSQL Driver](https://github.com/lib/pq) - PostgreSQL 驱动

\- [Redis Go Client](https://github.com/redis/go-redis) - Redis 客户端

\- [Viper](https://github.com/spf13/viper) - 配置管理



**## 许可证**



MIT
