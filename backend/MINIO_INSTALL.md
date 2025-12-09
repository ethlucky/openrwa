# 本地安装MinIO (无Docker)

## macOS 安装

### 1. 使用 Homebrew 安装

```bash
# 安装 MinIO Server
brew install minio/stable/minio

# 安装 MinIO Client (mc)
brew install minio/stable/mc
```

### 2. 启动 MinIO

```bash
# 创建数据目录
mkdir -p ~/minio-data

# 启动 MinIO Server
minio server ~/minio-data --console-address ":9001"
```

**默认配置:**
- API端口: `9000`
- Console端口: `9001`
- Access Key: `minioadmin`
- Secret Key: `minioadmin`

### 3. 配置 MinIO Client

```bash
# 配置别名
mc alias set local http://localhost:9000 minioadmin minioadmin

# 测试连接
mc admin info local
```

### 4. 创建存储桶

```bash
# 创建三个桶
mc mb local/marketing
mc mb local/trust  
mc mb local/sensitive

# 设置公开访问策略
mc anonymous set download local/marketing
mc anonymous set download local/trust

# sensitive 桶保持私有（无需设置）
```

### 5. 验证设置

```bash
# 列出所有桶
mc ls local/

# 应该看到:
# [2024-11-30 11:00:00 CST]     0B marketing/
# [2024-11-30 11:00:00 CST]     0B trust/
# [2024-11-30 11:00:00 CST]     0B sensitive/
```

### 6. 设置为系统服务 (可选)

```bash
# 创建 launchd plist
cat > ~/Library/LaunchAgents/io.min.minio.plist << 'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>io.min.minio</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/minio</string>
        <string>server</string>
        <string>/Users/YOUR_USERNAME/minio-data</string>
        <string>--console-address</string>
        <string>:9001</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
EOF

# 替换 YOUR_USERNAME
sed -i '' "s/YOUR_USERNAME/$USER/g" ~/Library/LaunchAgents/io.min.minio.plist

# 加载服务
launchctl load ~/Library/LaunchAgents/io.min.minio.plist

# 检查状态
launchctl list | grep minio
```

## Linux 安装

### 1. 下载并安装

```bash
# 下载 MinIO
wget https://dl.min.io/server/minio/release/linux-amd64/minio
chmod +x minio
sudo mv minio /usr/local/bin/

# 下载 MinIO Client
wget https://dl.min.io/client/mc/release/linux-amd64/mc
chmod +x mc
sudo mv mc /usr/local/bin/
```

### 2. 创建系统用户

```bash
sudo useradd -r minio-user -s /sbin/nologin
sudo mkdir -p /mnt/minio-data
sudo chown minio-user:minio-user /mnt/minio-data
```

### 3. 创建 systemd 服务

```bash
sudo cat > /etc/systemd/system/minio.service << 'EOF'
[Unit]
Description=MinIO
Documentation=https://docs.min.io
Wants=network-online.target
After=network-online.target
AssertFileIsExecutable=/usr/local/bin/minio

[Service]
WorkingDirectory=/usr/local/

User=minio-user
Group=minio-user

Environment="MINIO_ROOT_USER=minioadmin"
Environment="MINIO_ROOT_PASSWORD=minioadmin"

ExecStart=/usr/local/bin/minio server /mnt/minio-data --console-address ":9001"

Restart=always

[Install]
WantedBy=multi-user.target
EOF

# 启动服务
sudo systemctl daemon-reload
sudo systemctl enable minio
sudo systemctl start minio

# 检查状态
sudo systemctl status minio
```

### 4. 创建存储桶 (Linux)

```bash
mc alias set local http://localhost:9000 minioadmin minioadmin
mc mb local/marketing
mc mb local/trust
mc mb local/sensitive
mc anonymous set download local/marketing
mc anonymous set download local/trust
```

## Windows 安装

### 1. 下载

访问 https://min.io/download 下载 Windows 版本

### 2. 启动

```powershell
# 在 PowerShell 中运行
.\minio.exe server C:\minio-data --console-address ":9001"
```

### 3. 设置为 Windows 服务

使用 NSSM (Non-Sucking Service Manager):

```powershell
# 下载 NSSM
# 安装服务
nssm install minio "C:\path\to\minio.exe" "server C:\minio-data --console-address :9001"
nssm start minio
```

## 访问 MinIO

- **Console UI**: http://localhost:9001
  - 用户名: `minioadmin`
  - 密码: `minioadmin`

- **API Endpoint**: http://localhost:9000

## 配置后端

在 `.env` 文件中确保配置正确:

```env
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_USE_SSL=false
```

## 测试连接

```bash
# 测试 API 端点
curl http://localhost:9000/minio/health/live

# 应该返回 200 OK

# 测试上传
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go

# 在另一个终端
curl -F "file=@test.txt" -F "category=marketing" \
  http://localhost:8080/upload
```

## 故障排除

### 端口已被占用

```bash
# 检查端口占用
lsof -ti:9000
lsof -ti:9001

# 杀掉进程
kill -9 $(lsof -ti:9000)
```

### 权限问题

```bash
# macOS/Linux
chmod -R 755 ~/minio-data

# 确保当前用户有读写权限
```

### MinIO 未启动

```bash
# macOS (Homebrew Services)
brew services restart minio

# Linux (systemd)
sudo systemctl restart minio

# 手动启动
minio server ~/minio-data --console-address ":9001"
```

## 生产环境配置

### 更改默认密钥

```bash
# 设置环境变量
export MINIO_ROOT_USER=your-access-key
export MINIO_ROOT_PASSWORD=your-secret-key-min-8-chars

# 启动 MinIO
minio server ~/minio-data --console-address ":9001"
```

### 启用 HTTPS

```bash
# 创建证书目录
mkdir -p ~/.minio/certs

# 复制证书文件
cp public.crt ~/.minio/certs/
cp private.key ~/.minio/certs/

# 启动 MinIO (自动启用 HTTPS)
minio server ~/minio-data --console-address ":9001"
```

## 监控

### 查看日志

```bash
# macOS (Homebrew Services)
tail -f /usr/local/var/log/minio.log

# Linux (systemd)
sudo journalctl -u minio -f

# 手动启动时查看终端输出
```

### 查看存储使用情况

```bash
mc admin info local
```

## 备份

```bash
# 备份所有数据
mc mirror local/marketing ./backups/marketing/
mc mirror local/trust ./backups/trust/
mc mirror local/sensitive ./backups/sensitive/
```

## 清理

```bash
# 停止服务
# macOS
brew services stop minio

# Linux
sudo systemctl stop minio

# 删除数据
rm -rf ~/minio-data
```

---

## 快速启动步骤

```bash
# 1. 安装 MinIO
brew install minio/stable/minio minio/stable/mc

# 2. 创建数据目录
mkdir -p ~/minio-data

# 3. 启动服务器
minio server ~/minio-data --console-address ":9001" &

# 4. 配置客户端
mc alias set local http://localhost:9000 minioadmin minioadmin

# 5. 创建桶
mc mb local/marketing local/trust local/sensitive
mc anonymous set download local/marketing
mc anonymous set download local/trust

# 6. 验证
mc ls local/

# 7. 启动后端
cd /Users/eva/Documents/work/rwa/backend
go run cmd/server/main.go
```

完成！MinIO 现在运行在本地，无需 Docker。
