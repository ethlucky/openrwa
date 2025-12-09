#!/bin/bash

# Database initialization script for RWA Platform
# This script sets up the PostgreSQL database and runs all migrations

set -e  # Exit on error

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}================================================${NC}"
echo -e "${BLUE}  RWA Platform - Database Initialization${NC}"
echo -e "${BLUE}================================================${NC}"
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo -e "${RED}Error: .env file not found!${NC}"
    echo "Creating .env from .env.example..."
    cp .env.example .env
    echo -e "${GREEN}✓ Created .env file${NC}"
    echo ""
    echo -e "${BLUE}Please edit .env with your database credentials and run this script again.${NC}"
    exit 1
fi

# Source environment variables
source .env

# Set defaults if not in .env
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-rwa}

echo -e "${BLUE}Database Configuration:${NC}"
echo "  Host: $DB_HOST"
echo "  Port: $DB_PORT"
echo "  User: $DB_USER"
echo "  Database: $DB_NAME"
echo ""

# Check if PostgreSQL is running
echo -e "${BLUE}Checking PostgreSQL connection...${NC}"
if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c '\q' 2>/dev/null; then
    echo -e "${RED}✗ Failed to connect to PostgreSQL${NC}"
    echo ""
    echo "Please ensure PostgreSQL is running:"
    echo "  macOS: brew services start postgresql"
    echo "  Linux: sudo systemctl start postgresql"
    echo "  Docker: docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=$DB_PASSWORD postgres"
    exit 1
fi
echo -e "${GREEN}✓ PostgreSQL is running${NC}"
echo ""

# Drop existing database if it exists (for clean start)
echo -e "${BLUE}Dropping existing database (if exists)...${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c "DROP DATABASE IF EXISTS $DB_NAME;" 2>/dev/null || true

# Create database
echo -e "${BLUE}Creating database '$DB_NAME'...${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || {
    echo -e "${RED}✗ Failed to create database${NC}"
    exit 1
}
echo -e "${GREEN}✓ Database created${NC}"
echo ""

# Run migrations
echo -e "${BLUE}Running migrations...${NC}"
cd migrations

for migration in *.up.sql; do
    if [ -f "$migration" ]; then
        echo -e "  Applying ${BLUE}$migration${NC}..."
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$migration" > /dev/null 2>&1 || {
            echo -e "${RED}  ✗ Failed to apply $migration${NC}"
            exit 1
        }
        echo -e "  ${GREEN}✓ $migration applied${NC}"
    fi
done

cd ..

echo ""
echo -e "${GREEN}================================================${NC}"
echo -e "${GREEN}  Database initialization complete!${NC}"
echo -e "${GREEN}================================================${NC}"
echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "  1. Start the backend server:"
echo "     ${GREEN}go run cmd/server/main.go${NC}"
echo ""
echo "  2. Or build and run:"
echo "     ${GREEN}go build -o server cmd/server/main.go${NC}"
echo "     ${GREEN}./server${NC}"
echo ""
echo -e "${BLUE}Database Info:${NC}"
echo "  - 2 sample users created (admin + investor)"
echo "  - 2 sample assets created"
echo "  - All tables and indexes created"
echo ""
echo -e "${BLUE}To connect to the database:${NC}"
echo "  ${GREEN}psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME${NC}"
echo ""
