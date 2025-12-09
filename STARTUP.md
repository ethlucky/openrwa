# RWA Platform - 服务启动指南

## 后端服务器启动命令

### 方法 1: 使用启动脚本 (推荐) ⭐

```bash
cd /Users/eva/Documents/work/rwa/backend
./start-server.sh
```

**特点:**
- ✅ 自动检查并创建 `.env`
- ✅ 自动检查数据库是否存在
- ✅ 自动杀掉占用8080端口的进程
- ✅ 清晰的彩色输出

---

### 方法 2: 直接运行 (开发模式)

```bash
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go
```

**适用场景:** 需要看到实时日志输出

---

### 方法 3: 后台运行

```bash
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go > server.log 2>&1 &
```

**特点:**
- 在后台运行
- 日志输出到 `server.log`
- 可以关闭终端

**查看日志:**
```bash
tail -f server.log
```

**停止服务:**
```bash
pkill -f "go run cmd/server/main.go"
# 或者
kill -9 $(lsof -ti:8080)
```

---

### 方法 4: 编译后运行 (生产模式)

```bash
# 编译
cd /Users/eva/Documents/work/rwa/backend
go build -o server cmd/server/main.go

# 运行
./server

# 或后台运行
./server > server.log 2>&1 &
```

---

## 前端服务器启动命令

### 开发模式

```bash
cd /Users/eva/Documents/work/rwa/frontend
npm run dev
```

**访问地址:** `http://localhost:3000`

### 生产构建

```bash
cd /Users/eva/Documents/work/rwa/frontend
npm run build
npm start
```

---

## 完整启动流程

### 第一次启动

```bash
# 1. 初始化数据库
cd /Users/eva/Documents/work/rwa/backend
./init-db.sh

# 2. 启动后端 (新终端窗口)
./start-server.sh

# 3. 启动前端 (新终端窗口)
cd /Users/eva/Documents/work/rwa/frontend
npm run dev
```

### 日常开发

**终端 1 - 后端:**
```bash
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go
```

**终端 2 - 前端:**
```bash
cd /Users/eva/Documents/work/rwa/frontend
npm run dev
```

---

## 快速命令参考

### 后端

| 命令 | 说明 |
|------|------|
| `./start-server.sh` | 自动启动 (推荐) |
| `go run cmd/server/main.go` | 前台运行 |
| `go run cmd/server/main.go &` | 后台运行 |
| `go build -o server cmd/server/main.go` | 编译 |
| `./server` | 运行编译后的二进制 |

### 前端

| 命令 | 说明 |
|------|------|
| `npm run dev` | 开发模式 |
| `npm run build` | 生产构建 |
| `npm start` | 运行生产版本 |

### 数据库

| 命令 | 说明 |
|------|------|
| `./init-db.sh` | 初始化数据库 |
| `./reset-db.sh` | 重置数据库 |
| `psql -d rwa` | 连接数据库 |

---

## 检查服务状态

### 后端状态

```bash
# 检查端口8080
lsof -ti:8080

# 测试API
curl http://localhost:8080/health
curl http://localhost:8080/assets
```

### 前端状态

```bash
# 检查端口3000
lsof -ti:3000

# 浏览器访问
open http://localhost:3000
```

### 数据库状态

```bash
# 检查PostgreSQL
pg_isready

# 连接测试
psql -d rwa -c 'SELECT COUNT(*) FROM users;'
```

---

## 停止服务

### 停止后端

```bash
# 方法 1: 通过进程名
pkill -f "go run cmd/server/main.go"

# 方法 2: 通过端口
kill -9 $(lsof -ti:8080)

# 方法 3: Ctrl+C (如果在前台运行)
```

### 停止前端

```bash
# 方法 1: 通过端口
kill -9 $(lsof -ti:3000)

# 方法 2: Ctrl+C (如果在前台运行)
```

---

## 故障排除

### 端口已占用

```bash
# 查看占用端口的进程
lsof -ti:8080
lsof -ti:3000

# 杀掉进程
kill -9 $(lsof -ti:8080)
```

### 数据库连接失败

```bash
# 检查PostgreSQL状态
brew services list | grep postgresql

# 重启PostgreSQL
brew services restart postgresql@15

# 重新初始化数据库
cd backend && ./init-db.sh
```

### go命令找不到

```bash
# 安装Go (macOS)
brew install go

# 验证安装
go version
```

---

## 环境变量

### 后端 `.env`

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=eva
DB_PASSWORD=
DB_NAME=rwa
PORT=8080
```

### 前端 `.env.local`

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_CHAIN_ID=11155111
```

---

## 生产部署

### 后端

```bash
# 编译
CGO_ENABLED=0 GOOS=linux go build -o server cmd/server/main.go

# 使用 systemd (Linux)
sudo systemctl start rwa-backend
```

### 前端

```bash
# 构建
npm run build

# 使用 PM2
pm2 start npm --name "rwa-frontend" -- start

# 或使用 Docker
docker build -t rwa-frontend .
docker run -p 3000:3000 rwa-frontend
```

---

## 推荐工作流

### 开发环境 (推荐)

使用 **tmux** 或 **screen** 管理多个终端:

```bash
# 安装 tmux
brew install tmux

# 启动 tmux 会话
tmux new -s rwa

# 窗口 1: 后端
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go

# Ctrl+B 然后 C (新窗口)
# 窗口 2: 前端  
cd /Users/eva/Documents/work/rwa/frontend
npm run dev

# Ctrl+B 然后 D (detach)
# 重新连接: tmux attach -t rwa
```

### VS Code 集成终端

在 VS Code 中分割终端:
- 终端 1: 后端
- 终端 2: 前端  
- 终端 3: 数据库操作

---

## 总结

**最简单的启动方式:**

```bash
# 终端 1
cd /Users/eva/Documents/work/rwa/backend && ./start-server.sh

# 终端 2  
cd /Users/eva/Documents/work/rwa/frontend && npm run dev
```

**访问地址:**
- 前端: http://localhost:3000
- 后端API: http://localhost:8080
- API Health: http://localhost:8080/health
