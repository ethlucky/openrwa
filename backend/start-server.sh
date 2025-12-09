#!/bin/bash

# RWA Backend Server Startup Script
# 后端服务器启动脚本

set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}🚀 Starting RWA Backend Server...${NC}"
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo -e "${YELLOW}⚠️  .env not found, creating from example...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✓ .env created${NC}"
    echo ""
fi

# Check if database exists
source .env
DB_USER=${DB_USER:-eva}
DB_NAME=${DB_NAME:-rwa}

if ! psql -U $DB_USER -d $DB_NAME -c '\q' 2>/dev/null; then
    echo -e "${YELLOW}⚠️  Database not found. Running init-db.sh...${NC}"
    ./init-db.sh
    echo ""
fi

# Kill existing server if running
if lsof -ti:8080 > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Port 8080 is in use, killing existing process...${NC}"
    kill -9 $(lsof -ti:8080) 2>/dev/null || true
    sleep 1
fi

# Start server
echo -e "${GREEN}✓ Starting server on port 8080...${NC}"
echo ""
go run cmd/server/main.go
