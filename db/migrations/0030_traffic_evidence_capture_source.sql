ALTER TABLE traffic_evidence_snapshots
    ADD COLUMN IF NOT EXISTS capture_source TEXT NOT NULL DEFAULT '';
