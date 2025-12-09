-- 001_init_schema.up.sql
-- Initial schema for RWA platform

-- Drop existing tables if they exist
DROP TABLE IF EXISTS transactions CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS assets CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS tokenomics CASCADE;

-- Users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    privy_did VARCHAR(255) UNIQUE NOT NULL,
    wallet_address VARCHAR(42) UNIQUE,
    email VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'investor',
    kyc_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    country VARCHAR(10),
    identity_hash VARCHAR(255),
    is_whitelisted BOOLEAN DEFAULT FALSE,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Assets table
CREATE TABLE assets (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    owner_address VARCHAR(42) NOT NULL,
    contract_address VARCHAR(42),
    total_supply VARCHAR(100) DEFAULT '0',
    nav VARCHAR(100) DEFAULT '0',
    status VARCHAR(50) DEFAULT 'draft',
    images TEXT[],
    documents TEXT[],
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Orders table
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    asset_id INTEGER REFERENCES assets(id),
    user_address VARCHAR(42) NOT NULL,
    order_type VARCHAR(10) NOT NULL,
    price VARCHAR(100) NOT NULL,
    amount VARCHAR(100) NOT NULL,
    filled VARCHAR(100) DEFAULT '0',
    status VARCHAR(50) DEFAULT 'open',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Transactions table
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    asset_id INTEGER REFERENCES assets(id),
    from_address VARCHAR(42) NOT NULL,
    to_address VARCHAR(42) NOT NULL,
    amount VARCHAR(100) NOT NULL,
    tx_hash VARCHAR(66),
    tx_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX idx_users_wallet ON users(wallet_address);
CREATE INDEX idx_users_privy_did ON users(privy_did);
CREATE INDEX idx_assets_owner ON assets(owner_address);
CREATE INDEX idx_assets_status ON assets(status);
CREATE INDEX idx_orders_asset ON orders(asset_id);
CREATE INDEX idx_orders_user ON orders(user_address);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_transactions_asset ON transactions(asset_id);
CREATE INDEX idx_transactions_from ON transactions(from_address);
CREATE INDEX idx_transactions_to ON transactions(to_address);

-- Insert default admin user (for testing)
INSERT INTO users (privy_did, wallet_address, email, role, kyc_status, is_whitelisted) 
VALUES 
    ('admin-did-1', '0x0000000000000000000000000000000000000001', 'admin@rwa.com', 'admin', 'approved', true),
    ('investor-did-1', '0x0000000000000000000000000000000000000002', 'investor@rwa.com', 'investor', 'pending', false);

-- Insert sample assets (for testing)
INSERT INTO assets (name, symbol, owner_address, status, images, documents)
VALUES
    ('Manhattan Office Tower', 'RWA-NYC-001', '0x0000000000000000000000000000000000000001', 'active', 
     ARRAY['https://example.com/image1.jpg'], ARRAY['https://arweave.net/doc1']),
    ('Silicon Valley Tech Hub', 'RWA-SV-001', '0x0000000000000000000000000000000000000001', 'active',
     ARRAY['https://example.com/image2.jpg'], ARRAY['https://arweave.net/doc2']);
