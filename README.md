# KnowledgeOS Backend

KnowledgeOS 后端服务，采用 Go、Gin、GORM 和 MySQL。

## 技术栈

- Go 1.27
- Gin
- GORM
- MySQL
- Zap

## 目录结构

```text
cmd/
  server/           # HTTP 服务入口
internal/
  config/           # 配置加载
  database/         # MySQL 连接和迁移
  handler/          # HTTP Handler
  middleware/       # Gin 中间件
  model/            # GORM 模型
  repository/       # 数据访问层
  response/         # 统一响应
  router/           # 路由注册
  service/          # 业务逻辑层
migrations/         # 后续放置版本化数据库迁移
deployments/        # 后续放置部署配置
```

## 本地启动

### 1. 准备配置

```bash
cp .env.example .env
```

根据本机 MySQL 配置修改 `.env` 中的 `MYSQL_DSN`。

### 2. 启动 MySQL

如果本机使用 Docker，可以运行：

```bash
docker compose --env-file .env up -d mysql
```

### 3. 启动后端

```bash
go mod download
go run ./cmd/server
```

默认监听：`http://localhost:8080`

### 4. 验证健康检查

```bash
curl http://localhost:8080/api/v1/health
```

预期响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "service": "knowledgeos-backend",
    "status": "ok",
    "version": "0.1.0",
    "database": "ok"
  }
}
```

## 常用命令

```bash
go run ./cmd/server                 # 启动服务
go test ./...                       # 运行测试
go vet ./...                        # 静态检查
go build -o bin/server.exe ./cmd/server  # Windows 编译
```

## 前端联调

前端 Vite 开发服务器已把 `/api` 代理到 `http://localhost:8080`。后端启动后，前端首页可以检查连通性。
