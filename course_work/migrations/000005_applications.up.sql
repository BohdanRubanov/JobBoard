CREATE TABLE applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vacancy_id UUID NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    resume_file_id UUID NULL,
    cover_letter TEXT NULL,
    stage TEXT NOT NULL CHECK (stage IN ('submitted', 'reviewing', 'interview', 'offer', 'hired', 'rejected')),
    status TEXT NOT NULL CHECK (status IN ('active', 'withdrawn', 'rejected', 'hired')),
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT applications_one_per_candidate_per_vacancy UNIQUE (vacancy_id, candidate_user_id)
);

CREATE TRIGGER trg_applications_set_updated_at
BEFORE UPDATE ON applications
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_applications_vacancy_stage_applied_at ON applications (vacancy_id, stage, applied_at DESC);
CREATE INDEX idx_applications_candidate_applied_at ON applications (candidate_user_id, applied_at DESC);
CREATE INDEX idx_applications_status_stage ON applications (status, stage);
CREATE INDEX idx_applications_vacancy_status_applied_at ON applications (vacancy_id, status, applied_at DESC);
