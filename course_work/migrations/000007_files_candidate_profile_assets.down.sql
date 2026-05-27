DROP TRIGGER IF EXISTS trg_candidate_education_set_updated_at ON candidate_education;
DROP TABLE IF EXISTS candidate_education;

DROP TRIGGER IF EXISTS trg_candidate_experiences_set_updated_at ON candidate_experiences;
DROP TABLE IF EXISTS candidate_experiences;

DROP TABLE IF EXISTS candidate_skills;

ALTER TABLE applications
    DROP CONSTRAINT IF EXISTS applications_resume_file_id_fkey;

ALTER TABLE candidate_profiles
    DROP COLUMN IF EXISTS resume_file_id;

DROP TABLE IF EXISTS files;
