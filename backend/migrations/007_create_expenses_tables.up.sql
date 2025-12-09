CREATE TABLE IF NOT EXISTS expense_budgets (
    id SERIAL PRIMARY KEY,
    asset_id INTEGER NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    category VARCHAR(255) NOT NULL,
    item_name VARCHAR(255) NOT NULL,
    total_amount DECIMAL(20, 2) NOT NULL,
    remaining_amount DECIMAL(20, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_expense_budgets_asset_id ON expense_budgets(asset_id);

CREATE TABLE IF NOT EXISTS expense_requests (
    id SERIAL PRIMARY KEY,
    asset_id INTEGER NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    budget_id INTEGER NOT NULL REFERENCES expense_budgets(id) ON DELETE CASCADE,
    purpose VARCHAR(255) NOT NULL,
    amount DECIMAL(20, 2) NOT NULL,
    vendor_name VARCHAR(255) NOT NULL,
    vendor_account JSONB NOT NULL DEFAULT '{}',
    invoice_doc_id VARCHAR(255),
    contract_doc_id VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING', -- PENDING, APPROVED, REJECTED, PAID
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_expense_requests_asset_id ON expense_requests(asset_id);
CREATE INDEX idx_expense_requests_budget_id ON expense_requests(budget_id);
CREATE INDEX idx_expense_requests_status ON expense_requests(status);
