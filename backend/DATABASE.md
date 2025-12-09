# RWA Backend - Database Scripts

## Overview

This directory contains database migration and initialization scripts for the RWA platform.

## Files

- `init-db.sh` - Initialize database from scratch (creates DB + runs migrations)
- `reset-db.sh` - Reset database (drops and recreates everything)
- `migrations/` - SQL migration files

## Quick Start

### 1. Initialize Database

```bash
./init-db.sh
```

This will:
- Check PostgreSQL connection
- Create `rwa` database
- Run all migrations
- Insert sample data (2 users, 2 assets)

### 2. Reset Database (Development)

```bash
./reset-db.sh
```

**Warning**: This deletes ALL data!

## Migration Files

### 001_init_schema.up.sql
- Creates core tables: `users`, `assets`, `orders`, `transactions`
- Adds indexes for performance
- Inserts sample data

### 002_add_legal_contracts.up.sql
- Adds `legal_contracts` table (for DocuSign integration)
- Adds `nav_history` table (for price tracking)

## Sample Data

After initialization, you'll have:

**Users:**
- Admin: `0x0000000000000000000000000000000000000001`
- Investor: `0x0000000000000000000000000000000000000002`

**Assets:**
- Manhattan Office Tower (RWA-NYC-001)
- Silicon Valley Tech Hub (RWA-SV-001)

## Manual Migration

If you prefer to run migrations manually:

```bash
# Source environment
source .env

# Run specific migration
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/001_init_schema.up.sql
```

## Rollback

Each migration has a `.down.sql` file for rollback:

```bash
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/001_init_schema.down.sql
```

## Connecting to Database

```bash
psql -h localhost -p 5432 -U postgres -d rwa
```

## Environment Variables

Required in `.env`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=rwa
```

## Troubleshooting

### PostgreSQL not running

**macOS:**
```bash
brew services start postgresql
```

**Linux:**
```bash
sudo systemctl start postgresql
```

**Docker:**
```bash
docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=postgres postgres
```

### Permission denied

```bash
chmod +x init-db.sh reset-db.sh
```

### Connection refused

Check if PostgreSQL is listening on the correct port:
```bash
pg_isready -h localhost -p 5432
```
