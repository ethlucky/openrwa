#!/bin/bash
# 验证后端编译和运行状态

set -e

echo "🔍 检查后端编译状态..."

cd "$(dirname "$0")/.."

# 1. 编译检查
echo "📦 编译后端代码..."
cd backend
go build -v ./... 2>&1 | grep -E "(error|warning)" || echo "✅ 编译成功，无错误"

# 2. 运行 go vet
echo ""
echo "🔎 运行 go vet 检查..."
go vet ./... 2>&1 | head -20 || echo "✅ go vet 通过"

# 3. 检查是否可以构建主程序
echo ""
echo "🏗️  构建主程序..."
go build -o /tmp/rwa-server cmd/server/main.go && echo "✅ 主程序构建成功" || echo "❌ 主程序构建失败"

# 4. 检查服务器是否运行
echo ""
echo "🚀 检查服务器运行状态..."
if lsof -i :8080 | grep -q LISTEN; then
    echo "✅ 服务器运行在端口 8080"
    PID=$(lsof -t -i :8080)
    echo "   PID: $PID"
else
    echo "⚠️  服务器未运行"
fi

# 5. 检查关键依赖
echo ""
echo "📚 检查关键依赖..."
go list -m all | grep -E "(ethereum|gin|gorm)" | head -10

echo ""
echo "✨ 验证完成！"
echo ""
echo "要启动服务器："
echo "  cd backend && go run cmd/server/main.go"
