ALTER TABLE assets ADD COLUMN custodian_notes TEXT;
ALTER TABLE assets ADD COLUMN attestation_url TEXT;
ALTER TABLE assets ADD COLUMN attestation_hash TEXT;
ALTER TABLE assets ADD COLUMN verified_at TIMESTAMP;
ALTER TABLE assets ADD COLUMN deployed_at TIMESTAMP;
ALTER TABLE assets ADD COLUMN reviewed_at TIMESTAMP;

-- Update default status for new assets
ALTER TABLE assets ALTER COLUMN status SET DEFAULT 'pending_admin';
