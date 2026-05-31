package handler

import (
	"github.com/gofiber/fiber/v2"

	"course_work/internal/domain"
	"course_work/internal/middleware"
	"course_work/internal/transport/http/dto"
	adminusecase "course_work/internal/usecase/admin"
	"course_work/pkg/validate"
)

type AdminHandler struct {
	usecase   adminusecase.UseCase
	validator *validate.Validator
}

func NewAdminHandler(usecase adminusecase.UseCase, validator *validate.Validator) *AdminHandler {
	return &AdminHandler{usecase: usecase, validator: validator}
}

func (h *AdminHandler) Me(c *fiber.Ctx) error {
	user, _ := c.Locals("admin_user").(*domain.User)
	email := ""
	if user != nil {
		email = user.Email
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminMeResponse{Email: email, IsAdmin: true}, nil)
}

func (h *AdminHandler) Overview(c *fiber.Ctx) error {
	ov, err := h.usecase.GetOverview(c.UserContext())
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminOverviewResponse{
		TotalUsers:         ov.TotalUsers,
		TotalCandidates:    ov.TotalCandidates,
		TotalRecruiters:    ov.TotalRecruiters,
		TotalCompanies:     ov.TotalCompanies,
		PublishedVacancies: ov.PublishedVacancies,
		DraftVacancies:     ov.DraftVacancies,
		ArchivedVacancies:  ov.ArchivedVacancies,
		TotalApplications:  ov.TotalApplications,
		NewUsersThisWeek:   ov.NewUsersThisWeek,
		NewAppsThisWeek:    ov.NewAppsThisWeek,
	}, nil)
}

func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListUsers(c.UserContext(), domain.AdminListParams{
		Query:  req.Query,
		Role:   req.Role,
		Status: req.Status,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminUserSummaryResponse, 0, len(result.Items))
	for _, u := range result.Items {
		out = append(out, dto.AdminUserSummaryResponse{
			ID:          u.ID.String(),
			Email:       u.Email,
			Role:        u.Role,
			Status:      u.Status,
			LastLoginAt: u.LastLoginAt,
			CreatedAt:   u.CreatedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) GetUser(c *fiber.Ctx) error {
	userID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	detail, err := h.usecase.GetUser(c.UserContext(), userID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminUserDetailResponse{
		ID:              detail.ID.String(),
		Email:           detail.Email,
		Role:            detail.Role,
		Status:          detail.Status,
		AvatarURL:       detail.AvatarURL,
		EmailVerifiedAt: detail.EmailVerifiedAt,
		LastLoginAt:     detail.LastLoginAt,
		CreatedAt:       detail.CreatedAt,
		UpdatedAt:       detail.UpdatedAt,
		SessionsCount:   detail.SessionsCount,
		FirstName:       detail.FirstName,
		LastName:        detail.LastName,
		Title:           detail.Title,
	}, nil)
}

func (h *AdminHandler) BlockUser(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	targetID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.BlockUser(c.UserContext(), claims.UserID, targetID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "користувача заблоковано"}, nil)
}

func (h *AdminHandler) UnblockUser(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	targetID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.UnblockUser(c.UserContext(), claims.UserID, targetID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "користувача розблоковано"}, nil)
}

func (h *AdminHandler) DeleteUser(c *fiber.Ctx) error {
	claims, err := middleware.CurrentClaims(c)
	if err != nil {
		return err
	}
	targetID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteUser(c.UserContext(), claims.UserID, targetID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "користувача видалено"}, nil)
}

func (h *AdminHandler) ListCandidates(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListCandidates(c.UserContext(), domain.AdminListParams{
		Query:  req.Query,
		Status: req.Status,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminCandidateSummaryResponse, 0, len(result.Items))
	for _, c := range result.Items {
		out = append(out, dto.AdminCandidateSummaryResponse{
			UserID:            c.UserID.String(),
			Email:             c.Email,
			FirstName:         c.FirstName,
			LastName:          c.LastName,
			Status:            c.Status,
			CurrentTitle:      c.CurrentTitle,
			City:              c.City,
			Country:           c.Country,
			SkillsCount:       c.SkillsCount,
			ApplicationsCount: c.ApplicationsCount,
			HasResume:         c.HasResume,
			CreatedAt:         c.CreatedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) ListRecruiters(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListRecruiters(c.UserContext(), domain.AdminListParams{
		Query:  req.Query,
		Status: req.Status,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminRecruiterSummaryResponse, 0, len(result.Items))
	for _, rec := range result.Items {
		var companyIDStr *string
		if rec.CompanyID != nil {
			s := rec.CompanyID.String()
			companyIDStr = &s
		}
		out = append(out, dto.AdminRecruiterSummaryResponse{
			UserID:            rec.UserID.String(),
			Email:             rec.Email,
			FirstName:         rec.FirstName,
			LastName:          rec.LastName,
			Status:            rec.Status,
			CompanyID:         companyIDStr,
			CompanyName:       rec.CompanyName,
			VacanciesCount:    rec.VacanciesCount,
			ApplicationsCount: rec.ApplicationsCount,
			CreatedAt:         rec.CreatedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) ListCompanies(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListCompanies(c.UserContext(), domain.AdminListParams{
		Query:  req.Query,
		Status: req.Status,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminCompanySummaryResponse, 0, len(result.Items))
	for _, co := range result.Items {
		out = append(out, dto.AdminCompanySummaryResponse{
			ID:              co.ID.String(),
			Name:            co.Name,
			Slug:            co.Slug,
			LogoURL:         co.LogoURL,
			Industry:        co.Industry,
			City:            co.City,
			Country:         co.Country,
			SizeRange:       co.SizeRange,
			Status:          co.Status,
			VacanciesCount:  co.VacanciesCount,
			RecruitersCount: co.RecruitersCount,
			CreatedAt:       co.CreatedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) GetCompany(c *fiber.Ctx) error {
	companyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	co, err := h.usecase.GetCompany(c.UserContext(), companyID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminCompanyDetailResponse{
		ID:              co.ID.String(),
		Name:            co.Name,
		Slug:            co.Slug,
		LogoURL:         co.LogoURL,
		Description:     co.Description,
		WebsiteURL:      co.WebsiteURL,
		Industry:        co.Industry,
		City:            co.City,
		Country:         co.Country,
		SizeRange:       co.SizeRange,
		Status:          co.Status,
		VacanciesCount:  co.VacanciesCount,
		RecruitersCount: co.RecruitersCount,
		CreatedAt:       co.CreatedAt,
		UpdatedAt:       co.UpdatedAt,
	}, nil)
}

func (h *AdminHandler) DeleteCompany(c *fiber.Ctx) error {
	companyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteCompany(c.UserContext(), companyID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "компанію видалено"}, nil)
}

func (h *AdminHandler) ListVacancies(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminVacancyListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListVacancies(c.UserContext(), domain.AdminVacancyListParams{
		Query:          req.Query,
		Status:         req.Status,
		CompanyID:      req.CompanyID,
		EmploymentType: req.EmploymentType,
		WorkplaceType:  req.WorkplaceType,
		SeniorityLevel: req.SeniorityLevel,
		Limit:          req.Limit,
		Offset:         req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminVacancySummaryResponse, 0, len(result.Items))
	for _, v := range result.Items {
		out = append(out, dto.AdminVacancySummaryResponse{
			ID:                v.ID.String(),
			Title:             v.Title,
			CompanyID:         v.CompanyID.String(),
			CompanyName:       v.CompanyName,
			CompanyLogoURL:    v.CompanyLogoURL,
			Status:            v.Status,
			EmploymentType:    v.EmploymentType,
			WorkplaceType:     v.WorkplaceType,
			SeniorityLevel:    v.SeniorityLevel,
			City:              v.City,
			Country:           v.Country,
			SalaryMin:         v.SalaryMin,
			SalaryMax:         v.SalaryMax,
			SalaryCurrency:    v.SalaryCurrency,
			ApplicationsCount: v.ApplicationsCount,
			CreatedAt:         v.CreatedAt,
			PublishedAt:       v.PublishedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) PublishVacancy(c *fiber.Ctx) error {
	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.PublishVacancy(c.UserContext(), vacancyID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "вакансію опубліковано"}, nil)
}

func (h *AdminHandler) ArchiveVacancy(c *fiber.Ctx) error {
	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.ArchiveVacancy(c.UserContext(), vacancyID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "вакансію архівовано"}, nil)
}

func (h *AdminHandler) UnpublishVacancy(c *fiber.Ctx) error {
	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.UnpublishVacancy(c.UserContext(), vacancyID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "вакансію знято з публікації"}, nil)
}

func (h *AdminHandler) DeleteVacancy(c *fiber.Ctx) error {
	vacancyID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.usecase.DeleteVacancy(c.UserContext(), vacancyID); err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.MessageResponse{Message: "вакансію видалено"}, nil)
}

func (h *AdminHandler) ListApplications(c *fiber.Ctx) error {
	req, err := bindAndValidateQuery[dto.AdminApplicationListQuery](c, h.validator)
	if err != nil {
		return err
	}
	result, err := h.usecase.ListApplications(c.UserContext(), domain.AdminApplicationListParams{
		VacancyID:   req.VacancyID,
		CompanyID:   req.CompanyID,
		CandidateID: req.CandidateID,
		Stage:       req.Stage,
		Status:      req.Status,
		Limit:       req.Limit,
		Offset:      req.Offset,
	})
	if err != nil {
		return err
	}
	out := make([]dto.AdminApplicationSummaryResponse, 0, len(result.Items))
	for _, app := range result.Items {
		out = append(out, dto.AdminApplicationSummaryResponse{
			ID:              app.ID.String(),
			VacancyID:       app.VacancyID.String(),
			VacancyTitle:    app.VacancyTitle,
			CompanyID:       app.CompanyID.String(),
			CompanyName:     app.CompanyName,
			CompanyLogoURL:  app.CompanyLogoURL,
			CandidateUserID: app.CandidateUserID.String(),
			CandidateEmail:  app.CandidateEmail,
			CandidateName:   app.CandidateName,
			Stage:           app.Stage,
			Status:          app.Status,
			AppliedAt:       app.AppliedAt,
			UpdatedAt:       app.UpdatedAt,
		})
	}
	return respondSuccess(c, fiber.StatusOK, out, dto.AdminListMetaResponse{
		Total:      result.Total,
		Limit:      result.Limit,
		Offset:     result.Offset,
		NextOffset: result.NextOffset,
	})
}

func (h *AdminHandler) GetApplication(c *fiber.Ctx) error {
	appID, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	app, err := h.usecase.GetApplication(c.UserContext(), appID)
	if err != nil {
		return err
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminApplicationDetailResponse{
		ID:              app.ID.String(),
		VacancyID:       app.VacancyID.String(),
		VacancyTitle:    app.VacancyTitle,
		CompanyID:       app.CompanyID.String(),
		CompanyName:     app.CompanyName,
		CompanyLogoURL:  app.CompanyLogoURL,
		CandidateUserID: app.CandidateUserID.String(),
		CandidateEmail:  app.CandidateEmail,
		CandidateName:   app.CandidateName,
		CoverLetter:     app.CoverLetter,
		Stage:           app.Stage,
		Status:          app.Status,
		AppliedAt:       app.AppliedAt,
		ReviewedAt:      app.ReviewedAt,
		UpdatedAt:       app.UpdatedAt,
	}, nil)
}

func (h *AdminHandler) GetAnalytics(c *fiber.Ctx) error {
	analytics, err := h.usecase.GetAnalytics(c.UserContext())
	if err != nil {
		return err
	}
	top := make([]dto.AdminTopCompanyResponse, 0, len(analytics.TopCompaniesByVacancies))
	for _, tc := range analytics.TopCompaniesByVacancies {
		top = append(top, dto.AdminTopCompanyResponse{
			ID:           tc.ID.String(),
			Name:         tc.Name,
			VacancyCount: tc.VacancyCount,
		})
	}
	newUsers := make([]dto.AdminDailyCountResponse, 0, len(analytics.NewUsersLast7Days))
	for _, dc := range analytics.NewUsersLast7Days {
		newUsers = append(newUsers, dto.AdminDailyCountResponse{Date: dc.Date, Count: dc.Count})
	}
	newVacs := make([]dto.AdminDailyCountResponse, 0, len(analytics.NewVacanciesLast7Days))
	for _, dc := range analytics.NewVacanciesLast7Days {
		newVacs = append(newVacs, dto.AdminDailyCountResponse{Date: dc.Date, Count: dc.Count})
	}
	return respondSuccess(c, fiber.StatusOK, dto.AdminAnalyticsResponse{
		TotalUsers:              analytics.TotalUsers,
		TotalCandidates:         analytics.TotalCandidates,
		TotalRecruiters:         analytics.TotalRecruiters,
		TotalCompanies:          analytics.TotalCompanies,
		TotalVacancies:          analytics.TotalVacancies,
		PublishedVacancies:      analytics.PublishedVacancies,
		DraftVacancies:          analytics.DraftVacancies,
		ArchivedVacancies:       analytics.ArchivedVacancies,
		ClosedVacancies:         analytics.ClosedVacancies,
		TotalApplications:       analytics.TotalApplications,
		AppsByStage:             analytics.AppsByStage,
		TopCompaniesByVacancies: top,
		NewUsersLast7Days:       newUsers,
		NewVacanciesLast7Days:   newVacs,
	}, nil)
}
