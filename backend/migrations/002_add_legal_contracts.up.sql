-- 002_add_legal_contracts.up.sql
-- Add legal contracts and NAV history tables

CREATE TABLE legal_contracts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    asset_id INTEGER REFERENCES assets(id) ON DELETE CASCADE,
    docusign_id VARCHAR(255),
    minio_path VARCHAR(500),
    signed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, asset_id)
);

CREATE TABLE nav_history (
    id SERIAL PRIMARY KEY,
    asset_id INTEGER REFERENCES assets(id) ON DELETE CASCADE,
    price VARCHAR(100) NOT NULL,
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_legal_contracts_user ON legal_contracts(user_id);
CREATE INDEX idx_legal_contracts_asset ON legal_contracts(asset_id);
CREATE INDEX idx_nav_history_asset ON nav_history(asset_id);
CREATE INDEX idx_nav_history_recorded ON nav_history(recorded_at);
