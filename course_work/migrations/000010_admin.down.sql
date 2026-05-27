DROP TABLE IF EXISTS admin_audit_logs;

ALTER TABLE companies
    DROP CONSTRAINT IF EXISTS companies_status_check;

ALTER TABLE companies
    ADD CONSTRAINT companies_status_check CHECK (status IN ('active'));
