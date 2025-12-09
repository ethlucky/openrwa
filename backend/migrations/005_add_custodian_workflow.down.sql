ALTER TABLE assets DROP COLUMN IF EXISTS custodian_notes;
ALTER TABLE assets DROP COLUMN IF EXISTS attestation_url;
ALTER TABLE assets DROP COLUMN IF EXISTS attestation_hash;
ALTER TABLE assets DROP COLUMN IF EXISTS verified_at;
ALTER TABLE assets DROP COLUMN IF EXISTS deployed_at;
ALTER TABLE assets DROP COLUMN IF EXISTS reviewed_at;

-- Restore old default status
ALTER TABLE assets ALTER COLUMN status SET DEFAULT 'pending';
