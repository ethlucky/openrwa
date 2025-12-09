-- Remove tokenomics for sample assets
DELETE FROM tokenomics WHERE asset_id IN (1, 2);
