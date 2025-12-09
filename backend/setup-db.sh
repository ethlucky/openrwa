#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "🔧 Setting up RWA Backend Database..."

# Check if .env exists, if not copy from example
if [ ! -f .env ]; then
    echo "Creating .env from .env.example..."
    cp .env.example .env
    echo "⚠️  Please edit .env with your actual configuration"
fi

# Source environment variables
source .env

# Check if PostgreSQL is running
if ! pg_isready -q; then
    echo -e "${RED}❌ PostgreSQL is not running${NC}"
    echo "Please start PostgreSQL first:"
    echo "  macOS: brew services start postgresql"
    echo "  Linux: sudo systemctl start postgresql"
    exit 1
fi

# Create database if it doesn't exist
echo "Creating database '$DB_NAME'..."
createdb -U $DB_USER $DB_NAME 2>/dev/null || echo "Database already exists"

# Run migrations
echo "Running migrations..."
cd migrations

for migration in *.up.sql; do
    echo "Applying $migration..."
    psql -U $DB_USER -d $DB_NAME -f $migration
done

cd ..

echo -e "${GREEN}✅ Database setup complete!${NC}"
echo ""
echo "You can now start the backend server with:"
echo "  go run cmd/server/main.go"
