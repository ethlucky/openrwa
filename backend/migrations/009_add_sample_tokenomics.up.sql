-- Add tokenomics for sample assets
INSERT INTO tokenomics (asset_id, hard_cap, soft_cap, token_price, decimals, token_name, token_symbol, total_supply, nav, created_at, updated_at)
VALUES 
    (1, '5000000', '1000000', '50', 18, 'Manhattan Office Token', 'RWA-NYC', '100000', '50', NOW(), NOW()),
    (2, '10000000', '2000000', '100', 18, 'Silicon Valley Tech Token', 'RWA-SV', '100000', '100', NOW(), NOW())
ON CONFLICT DO NOTHING;
