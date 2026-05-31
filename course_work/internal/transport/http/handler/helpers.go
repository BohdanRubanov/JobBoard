package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
	"course_work/internal/transport/http/dto"
	authusecase "course_work/internal/usecase/auth"
	"course_work/pkg/validate"
)

func bindAndValidate[T any](c *fiber.Ctx, validator *validate.Validator) (*T, error) {
	var req T

	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return nil, apperrors.Validation("некоректне тіло запиту", map[string]any{
				"body": "failed to parse JSON body",
			})
		}
	} else if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodDelete {
		return nil, apperrors.Validation("некоректне тіло запиту", map[string]any{
			"body": "request body is required",
		})
	}

	if err := validator.Struct(req); err != nil {
		return nil, apperrors.Validation("некоректний запит", validate.Errors(err))
	}

	return &req, nil
}

func bindOptionalAndValidate[T any](c *fiber.Ctx, validator *validate.Validator) (*T, error) {
	var req T

	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return nil, apperrors.Validation("некоректне тіло запиту", map[string]any{
				"body": "failed to parse JSON body",
			})
		}
	}

	if err := validator.Struct(req); err != nil {
		return nil, apperrors.Validation("некоректний запит", validate.Errors(err))
	}

	return &req, nil
}

func bindAndValidateQuery[T any](c *fiber.Ctx, validator *validate.Validator) (*T, error) {
	var req T

	if err := c.QueryParser(&req); err != nil {
		return nil, apperrors.Validation("некоректні параметри запиту", map[string]any{
			"query": "failed to parse query parameters",
		})
	}

	if err := validator.Struct(req); err != nil {
		return nil, apperrors.Validation("некоректний запит", validate.Errors(err))
	}

	return &req, nil
}

func parseUUIDParam(c *fiber.Ctx, name string) (uuid.UUID, error) {
	value := c.Params(name)
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, apperrors.Validation("некоректний запит", map[string]string{
			name: name + " must be a valid UUID",
		})
	}

	return id, nil
}

func respondSuccess(c *fiber.Ctx, status int, data any, meta any) error {
	return c.Status(status).JSON(dto.SuccessResponse{
		Data: data,
		Meta: meta,
	})
}

func toUserResponse(user domain.User) dto.UserResponse {
	var avatarFile *dto.FileResponse
	if user.AvatarFile != nil {
		out := toFileResponse(*user.AvatarFile)
		out.URL = user.AvatarURL
		avatarFile = &out
	}

	return dto.UserResponse{
		ID:              user.ID.String(),
		Email:           user.Email,
		Role:            user.Role,
		Status:          user.Status,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		AvatarFileID:    uuidPtrToStringPtr(user.AvatarFileID),
		AvatarURL:       user.AvatarURL,
		AvatarFile:      avatarFile,
		EmailVerifiedAt: user.EmailVerifiedAt,
	}
}

func toTokensResponse(tokens authusecase.TokenPair) dto.AuthTokensResponse {
	return dto.AuthTokensResponse{
		AccessToken:           tokens.AccessToken,
		AccessTokenExpiresAt:  tokens.AccessTokenExpiresAt,
		RefreshToken:          tokens.RefreshToken,
		RefreshTokenExpiresAt: tokens.RefreshTokenExpiresAt,
		SessionID:             tokens.SessionID.String(),
	}
}

func toCandidateProfileResponse(profile domain.CandidateProfile) dto.CandidateProfileResponse {
	var resumeFile *dto.FileResponse
	if profile.ResumeFile != nil {
		out := toFileResponse(*profile.ResumeFile)
		resumeFile = &out
	}
	var avatarFile *dto.FileResponse
	if profile.AvatarFile != nil {
		out := toFileResponse(*profile.AvatarFile)
		out.URL = profile.AvatarURL
		avatarFile = &out
	}

	return dto.CandidateProfileResponse{
		UserID:            profile.UserID.String(),
		FirstName:         profile.FirstName,
		LastName:          profile.LastName,
		Headline:          profile.Headline,
		Bio:               profile.Bio,
		Phone:             profile.Phone,
		City:              profile.City,
		Country:           profile.Country,
		CurrentTitle:      profile.CurrentTitle,
		YearsExperience:   profile.YearsExperience,
		ExpectedSalaryMin: profile.ExpectedSalaryMin,
		ExpectedSalaryMax: profile.ExpectedSalaryMax,
		SalaryCurrency:    profile.SalaryCurrency,
		LinkedInURL:       profile.LinkedInURL,
		PortfolioURL:      profile.PortfolioURL,
		AvatarFileID:      uuidPtrToStringPtr(profile.AvatarFileID),
		AvatarURL:         profile.AvatarURL,
		AvatarFile:        avatarFile,
		ResumeFileID:      uuidPtrToStringPtr(profile.ResumeFileID),
		ResumeFile:        resumeFile,
		CreatedAt:         profile.CreatedAt,
		UpdatedAt:         profile.UpdatedAt,
	}
}

func toFileResponse(file domain.File) dto.FileResponse {
	return dto.FileResponse{
		ID:           file.ID.String(),
		OriginalName: file.OriginalName,
		URL:          file.PublicURL,
		MimeType:     file.MimeType,
		SizeBytes:    file.SizeBytes,
		Purpose:      file.Purpose,
		CreatedAt:    file.CreatedAt,
	}
}

func toCandidateSkillResponse(skill domain.CandidateSkill) dto.CandidateSkillResponse {
	return dto.CandidateSkillResponse{
		ID:        skill.ID.String(),
		Name:      skill.Name,
		CreatedAt: skill.CreatedAt,
	}
}

func toCandidateExperienceResponse(experience domain.CandidateExperience) dto.CandidateExperienceResponse {
	return dto.CandidateExperienceResponse{
		ID:          experience.ID.String(),
		Title:       experience.Title,
		Company:     experience.Company,
		StartDate:   experience.StartDate,
		EndDate:     experience.EndDate,
		Description: experience.Description,
		CreatedAt:   experience.CreatedAt,
		UpdatedAt:   experience.UpdatedAt,
	}
}

func toCandidateEducationResponse(education domain.CandidateEducation) dto.CandidateEducationResponse {
	return dto.CandidateEducationResponse{
		ID:           education.ID.String(),
		Institution:  education.Institution,
		Degree:       education.Degree,
		FieldOfStudy: education.FieldOfStudy,
		StartYear:    education.StartYear,
		EndYear:      education.EndYear,
		CreatedAt:    education.CreatedAt,
		UpdatedAt:    education.UpdatedAt,
	}
}

func toRecruiterProfileResponse(profile domain.RecruiterProfile) dto.RecruiterProfileResponse {
	var avatarFile *dto.FileResponse
	if profile.AvatarFile != nil {
		out := toFileResponse(*profile.AvatarFile)
		out.URL = profile.AvatarURL
		avatarFile = &out
	}

	return dto.RecruiterProfileResponse{
		UserID:       profile.UserID.String(),
		CompanyID:    profile.CompanyID.String(),
		FirstName:    profile.FirstName,
		LastName:     profile.LastName,
		JobTitle:     profile.JobTitle,
		Phone:        profile.Phone,
		AvatarFileID: uuidPtrToStringPtr(profile.AvatarFileID),
		AvatarURL:    profile.AvatarURL,
		AvatarFile:   avatarFile,
		CreatedAt:    profile.CreatedAt,
		UpdatedAt:    profile.UpdatedAt,
	}
}

func toCompanyResponse(company domain.Company) dto.CompanyResponse {
	return dto.CompanyResponse{
		ID:                 company.ID.String(),
		Name:               company.Name,
		Slug:               company.Slug,
		Description:        company.Description,
		WebsiteURL:         company.WebsiteURL,
		Industry:           company.Industry,
		SizeRange:          company.SizeRange,
		Country:            company.Country,
		City:               company.City,
		Status:             company.Status,
		LogoURL:            company.LogoURL,
		CreatedByUserID:    company.CreatedByUserID.String(),
		OpenVacanciesCount: company.OpenVacanciesCount,
		CreatedAt:          company.CreatedAt,
		UpdatedAt:          company.UpdatedAt,
	}
}

func toVacancyCompanySummaryResponse(company domain.VacancyCompanySummary) dto.VacancyCompanySummaryResponse {
	return dto.VacancyCompanySummaryResponse{
		ID:      company.ID.String(),
		Name:    company.Name,
		Slug:    company.Slug,
		City:    company.City,
		Country: company.Country,
		LogoURL: company.LogoURL,
	}
}

func toVacancySummaryResponse(summary domain.VacancySummary) dto.VacancySummaryResponse {
	return dto.VacancySummaryResponse{
		ID:             summary.ID.String(),
		Title:          summary.Title,
		Slug:           summary.Slug,
		Department:     summary.Department,
		EmploymentType: summary.EmploymentType,
		WorkplaceType:  summary.WorkplaceType,
		SeniorityLevel: summary.SeniorityLevel,
		City:           summary.City,
		Country:        summary.Country,
		SalaryMin:      summary.SalaryMin,
		SalaryMax:      summary.SalaryMax,
		SalaryCurrency: summary.SalaryCurrency,
		Status:         summary.Status,
		CreatedAt:      summary.CreatedAt,
		PublishedAt:    summary.PublishedAt,
		UpdatedAt:      summary.UpdatedAt,
		Company:        toVacancyCompanySummaryResponse(summary.Company),
		ApplicantCount: summary.ApplicantCount,
	}
}

func toVacancyDetailResponse(detail domain.VacancyDetail) dto.VacancyDetailResponse {
	return dto.VacancyDetailResponse{
		ID:              detail.Vacancy.ID.String(),
		CompanyID:       detail.Vacancy.CompanyID.String(),
		CreatedByUserID: detail.Vacancy.CreatedByUserID.String(),
		Title:           detail.Vacancy.Title,
		Slug:            detail.Vacancy.Slug,
		Department:      detail.Vacancy.Department,
		EmploymentType:  detail.Vacancy.EmploymentType,
		WorkplaceType:   detail.Vacancy.WorkplaceType,
		SeniorityLevel:  detail.Vacancy.SeniorityLevel,
		City:            detail.Vacancy.City,
		Country:         detail.Vacancy.Country,
		SalaryMin:       detail.Vacancy.SalaryMin,
		SalaryMax:       detail.Vacancy.SalaryMax,
		SalaryCurrency:  detail.Vacancy.SalaryCurrency,
		Description:     detail.Vacancy.Description,
		Requirements:    detail.Vacancy.Requirements,
		Benefits:        detail.Vacancy.Benefits,
		Status:          detail.Vacancy.Status,
		PublishedAt:     detail.Vacancy.PublishedAt,
		ClosedAt:        detail.Vacancy.ClosedAt,
		CreatedAt:       detail.Vacancy.CreatedAt,
		UpdatedAt:       detail.Vacancy.UpdatedAt,
		Company:         toVacancyCompanySummaryResponse(detail.Company),
	}
}

func toApplicationCandidateResponse(candidate domain.ApplicationCandidateSummary) dto.ApplicationCandidateResponse {
	skills := make([]dto.CandidateSkillResponse, 0, len(candidate.Skills))
	for _, skill := range candidate.Skills {
		skills = append(skills, toCandidateSkillResponse(skill))
	}

	return dto.ApplicationCandidateResponse{
		UserID:       candidate.UserID.String(),
		Email:        candidate.Email,
		FirstName:    candidate.FirstName,
		LastName:     candidate.LastName,
		CurrentTitle: candidate.CurrentTitle,
		Phone:        candidate.Phone,
		City:         candidate.City,
		Country:      candidate.Country,
		Skills:       skills,
	}
}

func toApplicationSummaryResponse(summary domain.CandidateApplicationSummary) dto.ApplicationSummaryResponse {
	return dto.ApplicationSummaryResponse{
		ID:           summary.Application.ID.String(),
		VacancyID:    summary.Application.VacancyID.String(),
		ResumeFileID: uuidPtrToStringPtr(summary.Application.ResumeFileID),
		CoverLetter:  summary.Application.CoverLetter,
		Stage:        summary.Application.Stage,
		Status:       summary.Application.Status,
		AppliedAt:    summary.Application.AppliedAt,
		ReviewedAt:   summary.Application.ReviewedAt,
		UpdatedAt:    summary.Application.UpdatedAt,
		Vacancy:      toVacancySummaryResponse(summary.Vacancy),
	}
}

func toApplicationDetailResponse(detail domain.ApplicationDetail) dto.ApplicationDetailResponse {
	var resumeFile *dto.FileResponse
	if detail.ResumeFile != nil {
		out := toFileResponse(*detail.ResumeFile)
		resumeFile = &out
	}

	interviews := make([]dto.InterviewResponse, 0, len(detail.Interviews))
	for _, interview := range detail.Interviews {
		interviews = append(interviews, toInterviewResponse(interview))
	}

	return dto.ApplicationDetailResponse{
		ID:           detail.Application.ID.String(),
		VacancyID:    detail.Application.VacancyID.String(),
		CandidateID:  detail.Application.CandidateUserID.String(),
		ResumeFileID: uuidPtrToStringPtr(detail.Application.ResumeFileID),
		CoverLetter:  detail.Application.CoverLetter,
		Stage:        detail.Application.Stage,
		Status:       detail.Application.Status,
		AppliedAt:    detail.Application.AppliedAt,
		ReviewedAt:   detail.Application.ReviewedAt,
		UpdatedAt:    detail.Application.UpdatedAt,
		Vacancy:      toVacancySummaryResponse(detail.Vacancy),
		Candidate:    toApplicationCandidateResponse(detail.Candidate),
		ResumeFile:   resumeFile,
		Interviews:   interviews,
	}
}

func toInterviewResponse(interview domain.Interview) dto.InterviewResponse {
	return dto.InterviewResponse{
		ID:              interview.ID.String(),
		ApplicationID:   interview.ApplicationID.String(),
		VacancyID:       interview.VacancyID.String(),
		CandidateUserID: interview.CandidateUserID.String(),
		RecruiterUserID: interview.RecruiterUserID.String(),
		CompanyID:       interview.CompanyID.String(),
		ScheduledAt:     interview.ScheduledAt,
		DurationMinutes: interview.DurationMinutes,
		Location:        interview.Location,
		MeetingURL:      interview.MeetingURL,
		Notes:           interview.Notes,
		Status:          interview.Status,
		CreatedAt:       interview.CreatedAt,
		UpdatedAt:       interview.UpdatedAt,
		CancelledAt:     interview.CancelledAt,
	}
}

func toCategoryStatResponse(stat domain.CategoryStat) dto.CategoryStatResponse {
	return dto.CategoryStatResponse{
		Key:       stat.Key,
		Label:     stat.Label,
		OpenCount: stat.OpenCount,
	}
}

func toSalaryInsightResponse(insight domain.SalaryInsight) dto.SalaryInsightResponse {
	return dto.SalaryInsightResponse{
		RoleTitle:      insight.RoleTitle,
		City:           insight.City,
		Country:        insight.Country,
		Location:       insight.Location,
		SeniorityLevel: insight.SeniorityLevel,
		WorkplaceType:  insight.WorkplaceType,
		Currency:       insight.Currency,
		AverageMin:     insight.AverageMin,
		AverageMax:     insight.AverageMax,
		LowestMin:      insight.LowestMin,
		HighestMax:     insight.HighestMax,
		JobCount:       insight.JobCount,
	}
}

func toApplicantSummaryResponse(summary domain.ApplicantSummary) dto.ApplicantSummaryResponse {
	return dto.ApplicantSummaryResponse{
		ID:           summary.Application.ID.String(),
		VacancyID:    summary.Application.VacancyID.String(),
		CandidateID:  summary.Application.CandidateUserID.String(),
		ResumeFileID: uuidPtrToStringPtr(summary.Application.ResumeFileID),
		HasResume:    summary.HasResume,
		MatchScore:   summary.MatchScore,
		Stage:        summary.Application.Stage,
		Status:       summary.Application.Status,
		AppliedAt:    summary.Application.AppliedAt,
		ReviewedAt:   summary.Application.ReviewedAt,
		UpdatedAt:    summary.Application.UpdatedAt,
		Candidate:    toApplicationCandidateResponse(summary.Candidate),
	}
}

func toSavedJobResponse(savedJob domain.SavedJobSummary) dto.SavedJobResponse {
	return dto.SavedJobResponse{
		VacancyID: savedJob.SavedJob.VacancyID.String(),
		SavedAt:   savedJob.SavedJob.CreatedAt,
		Vacancy:   toVacancySummaryResponse(savedJob.Vacancy),
	}
}

func toNotificationResponse(notification domain.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID:        notification.ID.String(),
		UserID:    notification.UserID.String(),
		Type:      notification.Type,
		Title:     notification.Title,
		Body:      notification.Body,
		Payload:   notification.Payload,
		IsRead:    notification.IsRead,
		ReadAt:    notification.ReadAt,
		CreatedAt: notification.CreatedAt,
	}
}

func uuidPtrToStringPtr(value *uuid.UUID) *string {
	if value == nil {
		return nil
	}

	out := value.String()
	return &out
}
