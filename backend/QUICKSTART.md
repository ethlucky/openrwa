# 后端快速启动指南

## ✅ 当前状态

- **编译状态**: ✅ 通过
- **服务器状态**: ✅ 运行中（端口 8080）
- **自动化**: ✅ 完全配置

## 🚀 运行服务器

### 方式 1：直接运行（开发模式）
```bash
cd backend
go run cmd/server/main.go
```

### 方式 2：构建后运行（生产模式）
```bash
cd backend
go build -o rwa-server cmd/server/main.go
./rwa-server
```

## 🔧 验证编译

运行验证脚本：
```bash
./scripts/verify-backend.sh
```

**输出示例**：
```
🔍 检查后端编译状态...
📦 编译后端代码...
✅ 编译成功，无错误

🔎 运行 go vet 检查...
✅ go vet 通过

🏗️  构建主程序...
✅ 主程序构建成功

🚀 检查服务器运行状态...
✅ 服务器运行在端口 8080
```

## 📝 环境配置

确保 `.env` 文件配置正确：

```bash
# 数据库
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=rwa_db

# Arweave
ARWEAVE_GATEWAY=http://localhost:1984
ARWEAVE_WALLET=./arweave-keyfile.json

# 区块链
RPC_URL=http://localhost:8545
ADMIN_PRIVATE_KEY=your_private_key
FACTORY_ADDRESS=0x...
```

## 🔄 修改合约后的流程

```bash
# 1. 重新生成 bindings
./scripts/generate-bindings.sh

# 2. 重启后端
# 如果使用 go run，直接 Ctrl+C 然后重新运行
cd backend && go run cmd/server/main.go

# 或者如果使用构建版本
./rwa-server
```

## 🧪 测试 API

### 健康检查
```bash
curl http://localhost:8080/ping
```

### 测试资产 API
```bash
# 获取所有资产
curl http://localhost:8080/api/assets

# 创建资产
curl -X POST http://localhost:8080/api/assets \
  -H "Content-Type: application/json" \
  -d '{...}'
```

## 📦 依赖管理

### 安装新依赖
```bash
cd backend
go get package-name
go mod tidy
```

### 更新依赖
```bash
go get -u ./...
go mod tidy
```

## 🐛 常见问题

### 编译错误

**问题**: `undefined: contracts.SomeFunction`
**解决**: 重新生成 bindings
```bash
./scripts/generate-bindings.sh
```

### 端口占用

**问题**: `bind: address already in use`
**解决**: 
```bash
# 查找占用端口的进程
lsof -i :8080

# 终止进程
kill -9 <PID>
```

### 数据库连接失败

**问题**: `connection refused`
**解决**: 
```bash
# 启动 PostgreSQL
brew services start postgresql@14

# 或使用 Docker
docker-compose up -d postgres
```

## 📊 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 入口文件
├── internal/
│   ├── api/                     # API 路由和处理器
│   ├── service/                 # 业务逻辑
│   ├── repository/              # 数据访问
│   ├── models/                  # 数据模型
│   └── blockchain/
│       ├── client.go            # 区块链客户端
│       ├── deployer.go          # 部署逻辑
│       └── contracts/           # 智能合约 bindings
│           ├── modularcompliance.go      # ✅ abigen 生成
│           ├── realestatetoken.go        # ✅ abigen 生成
│           ├── rwaassetfactory.go        # ✅ abigen 生成
│           ├── rwaidentityregistry.go    # ✅ abigen 生成
│           └── rwapriceoracle.go         # ✅ abigen 生成
└── go.mod
```

## ✨ 自动化工具

| 脚本 | 功能 |
|------|------|
| `scripts/generate-bindings.sh` | 编译合约并生成 Go bindings |
| `scripts/verify-backend.sh` | 验证后端编译和运行状态 |
| `scripts/cleanup-old-bindings.sh` | 清理旧的手动 bindings |

## 🎯 下一步

1. ✅ 编译通过
2. ✅ 服务器运行
3. ✅ 自动化配置完成

**可以开始开发了！** 🚀
