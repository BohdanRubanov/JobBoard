DELETE FROM files WHERE purpose = 'company_logo';

ALTER TABLE files
    DROP CONSTRAINT files_purpose_check,
    ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('resume', 'avatar'));
