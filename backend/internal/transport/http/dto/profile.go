package dto

import "time"

type CandidateProfileResponse struct {
	UserID            string        `json:"user_id"`
	FirstName         string        `json:"first_name"`
	LastName          string        `json:"last_name"`
	Headline          string        `json:"headline"`
	Bio               string        `json:"bio"`
	Phone             string        `json:"phone"`
	City              string        `json:"city"`
	Country           string        `json:"country"`
	CurrentTitle      string        `json:"current_title"`
	YearsExperience   *int          `json:"years_experience,omitempty"`
	ExpectedSalaryMin *int          `json:"expected_salary_min,omitempty"`
	ExpectedSalaryMax *int          `json:"expected_salary_max,omitempty"`
	SalaryCurrency    string        `json:"salary_currency"`
	LinkedInURL       string        `json:"linkedin_url"`
	PortfolioURL      string        `json:"portfolio_url"`
	AvatarFileID      *string       `json:"avatar_file_id,omitempty"`
	AvatarURL         string        `json:"avatar_url,omitempty"`
	AvatarFile        *FileResponse `json:"avatar_file,omitempty"`
	ResumeFileID      *string       `json:"resume_file_id,omitempty"`
	ResumeFile        *FileResponse `json:"resume_file,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type UpdateCandidateProfileRequest struct {
	FirstName         string `json:"first_name" validate:"required,max=100"`
	LastName          string `json:"last_name" validate:"required,max=100"`
	Headline          string `json:"headline" validate:"omitempty,max=255"`
	Bio               string `json:"bio" validate:"omitempty,max=5000"`
	Phone             string `json:"phone" validate:"omitempty,phone,max=30"`
	City              string `json:"city" validate:"omitempty,max=120"`
	Country           string `json:"country" validate:"omitempty,max=120"`
	CurrentTitle      string `json:"current_title" validate:"omitempty,max=255"`
	YearsExperience   *int   `json:"years_experience" validate:"omitempty,min=0,max=80"`
	ExpectedSalaryMin *int   `json:"expected_salary_min" validate:"omitempty,min=0"`
	ExpectedSalaryMax *int   `json:"expected_salary_max" validate:"omitempty,min=0"`
	SalaryCurrency    string `json:"salary_currency" validate:"omitempty,currency"`
	LinkedInURL       string `json:"linkedin_url" validate:"omitempty,url,max=500"`
	PortfolioURL      string `json:"portfolio_url" validate:"omitempty,url,max=500"`
}

type CandidateSkillRequest struct {
	Name string `json:"name" validate:"required,min=1,max=80"`
}

type CandidateSkillResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CandidateExperienceRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=160"`
	Company     string `json:"company" validate:"required,min=1,max=160"`
	StartDate   string `json:"start_date" validate:"omitempty,max=40"`
	EndDate     string `json:"end_date" validate:"omitempty,max=40"`
	Description string `json:"description" validate:"omitempty,max=2000"`
}

type CandidateExperienceResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Company     string    `json:"company"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CandidateEducationRequest struct {
	Institution  string `json:"institution" validate:"required,min=1,max=180"`
	Degree       string `json:"degree" validate:"required,min=1,max=180"`
	FieldOfStudy string `json:"field_of_study" validate:"omitempty,max=180"`
	StartYear    *int   `json:"start_year" validate:"omitempty,min=1900,max=2200"`
	EndYear      *int   `json:"end_year" validate:"omitempty,min=1900,max=2200"`
}

type CandidateEducationResponse struct {
	ID           string    `json:"id"`
	Institution  string    `json:"institution"`
	Degree       string    `json:"degree"`
	FieldOfStudy string    `json:"field_of_study"`
	StartYear    *int      `json:"start_year,omitempty"`
	EndYear      *int      `json:"end_year,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RecruiterProfileResponse struct {
	UserID       string        `json:"user_id"`
	CompanyID    string        `json:"company_id"`
	FirstName    string        `json:"first_name"`
	LastName     string        `json:"last_name"`
	JobTitle     string        `json:"job_title"`
	Phone        string        `json:"phone"`
	AvatarFileID *string       `json:"avatar_file_id,omitempty"`
	AvatarURL    string        `json:"avatar_url,omitempty"`
	AvatarFile   *FileResponse `json:"avatar_file,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type UpdateRecruiterProfileRequest struct {
	FirstName string `json:"first_name" validate:"required,max=100"`
	LastName  string `json:"last_name" validate:"required,max=100"`
	JobTitle  string `json:"job_title" validate:"omitempty,max=255"`
	Phone     string `json:"phone" validate:"omitempty,phone,max=30"`
}
