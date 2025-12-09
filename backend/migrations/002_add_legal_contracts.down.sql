-- 002_add_legal_contracts.down.sql

DROP INDEX IF EXISTS idx_nav_history_recorded;
DROP INDEX IF EXISTS idx_nav_history_asset;
DROP INDEX IF EXISTS idx_legal_contracts_asset;
DROP INDEX IF EXISTS idx_legal_contracts_user;

DROP TABLE IF EXISTS nav_history CASCADE;
DROP TABLE IF EXISTS legal_contracts CASCADE;
