package dto

import "time"

type ApplyRequest struct {
	ResumeFileID string `json:"resume_file_id" validate:"omitempty,uuid4"`
	CoverLetter  string `json:"cover_letter" validate:"omitempty,max=5000"`
}

type CandidateApplicationsQuery struct {
	Status string `query:"status" validate:"omitempty,oneof=active withdrawn rejected hired"`
	Stage  string `query:"stage" validate:"omitempty,oneof=submitted reviewing interview offer hired rejected"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `query:"offset" validate:"omitempty,min=0"`
}

type ApplicantsQuery struct {
	Query  string `query:"q" validate:"omitempty,max=255"`
	Stage  string `query:"stage" validate:"omitempty,oneof=submitted reviewing interview offer hired rejected"`
	Status string `query:"status" validate:"omitempty,oneof=active withdrawn rejected hired"`
	Sort   string `query:"sort" validate:"omitempty,oneof=newest oldest"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `query:"offset" validate:"omitempty,min=0"`
}

type UpdateApplicationStageRequest struct {
	Stage string `json:"stage" validate:"required,oneof=submitted reviewing interview offer hired rejected"`
}

type RejectApplicationRequest struct {
	Reason string `json:"reason" validate:"omitempty,max=2000"`
}

type HireApplicationRequest struct {
	Note string `json:"note" validate:"omitempty,max=2000"`
}

type ScheduleInterviewRequest struct {
	ScheduledAt     time.Time `json:"scheduled_at" validate:"required"`
	DurationMinutes int       `json:"duration_minutes" validate:"omitempty,min=1,max=480"`
	Location        string    `json:"location" validate:"omitempty,max=500"`
	MeetingURL      string    `json:"meeting_url" validate:"omitempty,url,max=500"`
	Notes           string    `json:"notes" validate:"omitempty,max=2000"`
}

type UpdateInterviewRequest struct {
	ScheduledAt     *time.Time `json:"scheduled_at" validate:"omitempty"`
	DurationMinutes *int       `json:"duration_minutes" validate:"omitempty,min=1,max=480"`
	Location        *string    `json:"location" validate:"omitempty,max=500"`
	MeetingURL      *string    `json:"meeting_url" validate:"omitempty,url,max=500"`
	Notes           *string    `json:"notes" validate:"omitempty,max=2000"`
	Status          *string    `json:"status" validate:"omitempty,oneof=scheduled rescheduled cancelled completed"`
}

type InterviewResponse struct {
	ID              string     `json:"id"`
	ApplicationID   string     `json:"application_id"`
	VacancyID       string     `json:"vacancy_id"`
	CandidateUserID string     `json:"candidate_user_id"`
	RecruiterUserID string     `json:"recruiter_user_id"`
	CompanyID       string     `json:"company_id"`
	ScheduledAt     time.Time  `json:"scheduled_at"`
	DurationMinutes int        `json:"duration_minutes"`
	Location        string     `json:"location"`
	MeetingURL      string     `json:"meeting_url"`
	Notes           string     `json:"notes"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
}

type ApplicationCandidateResponse struct {
	UserID       string                   `json:"user_id"`
	Email        string                   `json:"email,omitempty"`
	FirstName    string                   `json:"first_name"`
	LastName     string                   `json:"last_name"`
	CurrentTitle string                   `json:"current_title"`
	Phone        string                   `json:"phone,omitempty"`
	City         string                   `json:"city"`
	Country      string                   `json:"country"`
	Skills       []CandidateSkillResponse `json:"skills,omitempty"`
}

type ApplicationSummaryResponse struct {
	ID           string                 `json:"id"`
	VacancyID    string                 `json:"vacancy_id"`
	ResumeFileID *string                `json:"resume_file_id,omitempty"`
	CoverLetter  string                 `json:"cover_letter,omitempty"`
	Stage        string                 `json:"stage"`
	Status       string                 `json:"status"`
	AppliedAt    time.Time              `json:"applied_at"`
	ReviewedAt   *time.Time             `json:"reviewed_at,omitempty"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Vacancy      VacancySummaryResponse `json:"vacancy"`
}

type ApplicationDetailResponse struct {
	ID           string                       `json:"id"`
	VacancyID    string                       `json:"vacancy_id"`
	CandidateID  string                       `json:"candidate_user_id"`
	ResumeFileID *string                      `json:"resume_file_id,omitempty"`
	CoverLetter  string                       `json:"cover_letter,omitempty"`
	Stage        string                       `json:"stage"`
	Status       string                       `json:"status"`
	AppliedAt    time.Time                    `json:"applied_at"`
	ReviewedAt   *time.Time                   `json:"reviewed_at,omitempty"`
	UpdatedAt    time.Time                    `json:"updated_at"`
	Vacancy      VacancySummaryResponse       `json:"vacancy"`
	Candidate    ApplicationCandidateResponse `json:"candidate"`
	ResumeFile   *FileResponse                `json:"resume_file,omitempty"`
	Interviews   []InterviewResponse          `json:"interviews,omitempty"`
}

type ApplicantSummaryResponse struct {
	ID           string                       `json:"id"`
	VacancyID    string                       `json:"vacancy_id"`
	CandidateID  string                       `json:"candidate_user_id"`
	ResumeFileID *string                      `json:"resume_file_id,omitempty"`
	HasResume    bool                         `json:"has_resume"`
	MatchScore   *int                         `json:"match_score,omitempty"`
	Stage        string                       `json:"stage"`
	Status       string                       `json:"status"`
	AppliedAt    time.Time                    `json:"applied_at"`
	ReviewedAt   *time.Time                   `json:"reviewed_at,omitempty"`
	UpdatedAt    time.Time                    `json:"updated_at"`
	Candidate    ApplicationCandidateResponse `json:"candidate"`
}
