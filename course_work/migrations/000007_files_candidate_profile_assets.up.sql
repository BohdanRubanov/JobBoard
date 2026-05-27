CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    original_name TEXT NOT NULL,
    stored_name TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    purpose TEXT NOT NULL CHECK (purpose IN ('resume')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_files_owner_created_at ON files (owner_user_id, created_at DESC);

ALTER TABLE candidate_profiles
    ADD COLUMN resume_file_id UUID NULL REFERENCES files (id) ON DELETE SET NULL;

ALTER TABLE applications
    ADD CONSTRAINT applications_resume_file_id_fkey
    FOREIGN KEY (resume_file_id) REFERENCES files (id) ON DELETE SET NULL;

CREATE TABLE candidate_skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_candidate_skills_user_name_unique
    ON candidate_skills (candidate_user_id, lower(name));

CREATE TABLE candidate_experiences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    company TEXT NOT NULL,
    start_date TEXT NULL,
    end_date TEXT NULL,
    description TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_candidate_experiences_set_updated_at
BEFORE UPDATE ON candidate_experiences
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_candidate_experiences_user_created_at
    ON candidate_experiences (candidate_user_id, created_at DESC);

CREATE TABLE candidate_education (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    institution TEXT NOT NULL,
    degree TEXT NOT NULL,
    field_of_study TEXT NULL,
    start_year INT NULL,
    end_year INT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_candidate_education_set_updated_at
BEFORE UPDATE ON candidate_education
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_candidate_education_user_created_at
    ON candidate_education (candidate_user_id, created_at DESC);
