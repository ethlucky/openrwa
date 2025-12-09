-- Add file_uploads table to track all uploaded files with hash verification
CREATE TABLE IF NOT EXISTS file_uploads (
    id SERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    storage_type VARCHAR(20) NOT NULL, -- marketing, trust, sensitive
    content_type VARCHAR(100),
    file_size BIGINT NOT NULL,
    sha256_hash VARCHAR(64) NOT NULL, -- For integrity verification
    tx_id VARCHAR(100), -- Arweave transaction ID (for trust storage)
    bucket VARCHAR(50), -- MinIO bucket (for marketing/sensitive)
    uploaded_by VARCHAR(42), -- Wallet address of uploader
    asset_id INTEGER REFERENCES assets(id) ON DELETE CASCADE, -- Optional: link to asset
    category VARCHAR(50), -- e.g., 'audit_report', 'legal_contract', 'marketing_image'
    metadata JSONB, -- Additional metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index for fast lookups
CREATE INDEX idx_file_uploads_hash ON file_uploads(sha256_hash);
CREATE INDEX idx_file_uploads_asset ON file_uploads(asset_id);
CREATE INDEX idx_file_uploads_storage_type ON file_uploads(storage_type);
CREATE INDEX idx_file_uploads_uploaded_by ON file_uploads(uploaded_by);

-- Trigger to update updated_at
CREATE OR REPLACE FUNCTION update_file_uploads_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_file_uploads_updated_at
    BEFORE UPDATE ON file_uploads
    FOR EACH ROW
    EXECUTE FUNCTION update_file_uploads_updated_at();
