package dto

import "time"

type CompanyResponse struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	Description        string    `json:"description"`
	WebsiteURL         string    `json:"website_url"`
	Industry           string    `json:"industry"`
	SizeRange          string    `json:"size_range"`
	Country            string    `json:"country"`
	City               string    `json:"city"`
	Status             string    `json:"status"`
	LogoURL            string    `json:"logo_url,omitempty"`
	CreatedByUserID    string    `json:"created_by_user_id"`
	OpenVacanciesCount int       `json:"open_vacancies_count"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type PublicCompaniesQuery struct {
	Query     string `query:"q" validate:"omitempty,max=255"`
	Location  string `query:"location" validate:"omitempty,max=255"`
	Industry  string `query:"industry" validate:"omitempty,max=255"`
	SizeRange string `query:"size_range" validate:"omitempty,max=100"`
	Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset    int    `query:"offset" validate:"omitempty,min=0"`
}

type UpdateCompanyRequest struct {
	Name        string  `json:"name" validate:"required,max=255"`
	Slug        string  `json:"slug" validate:"required,slug,max=120"`
	Description string  `json:"description" validate:"omitempty,max=5000"`
	WebsiteURL  string  `json:"website_url" validate:"omitempty,url,max=500"`
	Industry    string  `json:"industry" validate:"omitempty,max=255"`
	SizeRange   string  `json:"size_range" validate:"omitempty,max=100"`
	Country     string  `json:"country" validate:"omitempty,max=120"`
	City        string  `json:"city" validate:"omitempty,max=120"`
	LogoURL     *string `json:"logo_url,omitempty" validate:"omitempty,max=1000"`
}
