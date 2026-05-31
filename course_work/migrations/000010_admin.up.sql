-- Expand companies status to support soft-delete
ALTER TABLE companies
    DROP CONSTRAINT IF EXISTS companies_status_check;

ALTER TABLE companies
    ADD CONSTRAINT companies_status_check CHECK (status IN ('active', 'deleted'));

-- Admin audit log
CREATE TABLE admin_audit_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    action        TEXT NOT NULL,
    entity_type   TEXT NOT NULL,
    entity_id     TEXT NOT NULL,
    metadata      JSONB NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_admin_audit_logs_admin_user_id ON admin_audit_logs (admin_user_id);
CREATE INDEX idx_admin_audit_logs_entity ON admin_audit_logs (entity_type, entity_id);
CREATE INDEX idx_admin_audit_logs_created_at ON admin_audit_logs (created_at DESC);
