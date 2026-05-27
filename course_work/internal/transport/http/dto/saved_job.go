package dto

import "time"

type SaveJobRequest struct {
	VacancyID string `json:"vacancy_id" validate:"required,uuid4"`
}

type SavedJobsQuery struct {
	Limit  int `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int `query:"offset" validate:"omitempty,min=0"`
}

type SavedJobResponse struct {
	VacancyID string                 `json:"vacancy_id"`
	SavedAt   time.Time              `json:"saved_at"`
	Vacancy   VacancySummaryResponse `json:"vacancy"`
}
