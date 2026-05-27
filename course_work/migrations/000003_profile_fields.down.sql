ALTER TABLE companies
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS size_range,
    DROP COLUMN IF EXISTS industry,
    DROP COLUMN IF EXISTS website_url,
    DROP COLUMN IF EXISTS description;

ALTER TABLE recruiter_profiles
    DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS job_title;

ALTER TABLE candidate_profiles
    DROP CONSTRAINT IF EXISTS candidate_profiles_expected_salary_range_valid,
    DROP CONSTRAINT IF EXISTS candidate_profiles_expected_salary_max_non_negative,
    DROP CONSTRAINT IF EXISTS candidate_profiles_expected_salary_min_non_negative,
    DROP CONSTRAINT IF EXISTS candidate_profiles_years_experience_non_negative;

ALTER TABLE candidate_profiles
    DROP COLUMN IF EXISTS portfolio_url,
    DROP COLUMN IF EXISTS linkedin_url,
    DROP COLUMN IF EXISTS salary_currency,
    DROP COLUMN IF EXISTS expected_salary_max,
    DROP COLUMN IF EXISTS expected_salary_min,
    DROP COLUMN IF EXISTS years_experience,
    DROP COLUMN IF EXISTS current_title,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS bio,
    DROP COLUMN IF EXISTS headline;
