package http

import (
	"path/filepath"

	"github.com/gofiber/fiber/v2"

	"course_work/internal/middleware"
	"course_work/internal/transport/http/handler"
)

type Dependencies struct {
	HealthHandler           *handler.HealthHandler
	DocsHandler             *handler.DocsHandler
	AuthHandler             *handler.AuthHandler
	UserHandler             *handler.UserHandler
	CandidateProfileHandler *handler.CandidateProfileHandler
	RecruiterProfileHandler *handler.RecruiterProfileHandler
	CompanyHandler          *handler.CompanyHandler
	SecurityHandler         *handler.SecurityHandler
	VacancyHandler          *handler.VacancyHandler
	ApplicationHandler      *handler.ApplicationHandler
	SavedJobHandler         *handler.SavedJobHandler
	NotificationHandler     *handler.NotificationHandler
	FileHandler             *handler.FileHandler
	AdminHandler            *handler.AdminHandler
	AdminMiddleware         fiber.Handler
	RateLimits              middleware.RateLimitHandlers
	FileStorageDir          string
}

func RegisterRoutes(app *fiber.App, deps Dependencies) {
	app.Get("/health", deps.HealthHandler.Live)
	app.Get("/healthz", deps.HealthHandler.Live)
	app.Get("/ready", deps.HealthHandler.Ready)
	app.Get("/docs", deps.DocsHandler.Index)
	app.Get("/docs/openapi.yaml", deps.DocsHandler.OpenAPI)

	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/health", deps.HealthHandler.Live)
	v1.Get("/ready", deps.HealthHandler.Ready)

	authGroup := v1.Group("/auth")
	authGroup.Post("/register", deps.RateLimits.Register, deps.AuthHandler.Register)
	authGroup.Post("/login", deps.RateLimits.Login, deps.AuthHandler.Login)
	authGroup.Post("/2fa/verify", deps.RateLimits.TwoFactorVerify, deps.AuthHandler.VerifyTwoFactor)
	authGroup.Post("/refresh", deps.RateLimits.AuthGeneral, deps.AuthHandler.Refresh)
	authGroup.Post("/verify-email", deps.AuthHandler.VerifyEmail)

	authProtected := authGroup.Group("", middleware.RequireAuth())
	authProtected.Post("/logout", deps.AuthHandler.Logout)
	authProtected.Post("/logout-all", deps.AuthHandler.LogoutAll)
	authProtected.Post("/resend-verification", deps.RateLimits.ResendVerification, deps.AuthHandler.ResendVerification)

	usersGroup := v1.Group("/users", middleware.RequireAuth())
	usersGroup.Get("/me", deps.UserHandler.Me)

	candidateProfileGroup := v1.Group("/candidate-profile", middleware.RequireAuth(), middleware.RequireRoles("candidate"))
	candidateProfileGroup.Get("/me", deps.CandidateProfileHandler.GetMe)
	candidateProfileGroup.Put("/me", deps.CandidateProfileHandler.UpdateMe)
	candidateProfileGroup.Get("/me/skills", deps.CandidateProfileHandler.ListSkills)
	candidateProfileGroup.Post("/me/skills", deps.CandidateProfileHandler.CreateSkill)
	candidateProfileGroup.Delete("/me/skills/:id", deps.CandidateProfileHandler.DeleteSkill)
	candidateProfileGroup.Get("/me/experience", deps.CandidateProfileHandler.ListExperience)
	candidateProfileGroup.Post("/me/experience", deps.CandidateProfileHandler.CreateExperience)
	candidateProfileGroup.Patch("/me/experience/:id", deps.CandidateProfileHandler.UpdateExperience)
	candidateProfileGroup.Delete("/me/experience/:id", deps.CandidateProfileHandler.DeleteExperience)
	candidateProfileGroup.Get("/me/education", deps.CandidateProfileHandler.ListEducation)
	candidateProfileGroup.Post("/me/education", deps.CandidateProfileHandler.CreateEducation)
	candidateProfileGroup.Patch("/me/education/:id", deps.CandidateProfileHandler.UpdateEducation)
	candidateProfileGroup.Delete("/me/education/:id", deps.CandidateProfileHandler.DeleteEducation)

	recruiterProfileGroup := v1.Group("/recruiter-profile", middleware.RequireAuth(), middleware.RequireRoles("recruiter"))
	recruiterProfileGroup.Get("/me", deps.RecruiterProfileHandler.GetMe)
	recruiterProfileGroup.Put("/me", deps.RecruiterProfileHandler.UpdateMe)

	v1.Get("/companies", deps.RateLimits.Public, deps.CompanyHandler.ListPublic)

	v1.Get("/companies/me", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.CompanyHandler.GetMe)
	v1.Put("/companies/me", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.CompanyHandler.UpdateMe)
	v1.Post("/companies/me/logo", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.RateLimits.FileUpload, deps.CompanyHandler.UploadLogo)
	v1.Delete("/companies/me/logo", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.CompanyHandler.DeleteLogo)
	v1.Get("/companies/:id", deps.RateLimits.Public, deps.CompanyHandler.GetPublic)

	securityGroup := v1.Group("/security", middleware.RequireAuth())
	securityGroup.Get("/sessions", deps.SecurityHandler.ListSessions)
	securityGroup.Delete("/sessions/:id", deps.SecurityHandler.RevokeSession)
	securityGroup.Post("/sessions/revoke-others", deps.SecurityHandler.RevokeOtherSessions)
	securityGroup.Post("/change-password", deps.SecurityHandler.ChangePassword)
	securityGroup.Get("/2fa/status", deps.SecurityHandler.GetTwoFactorStatus)
	securityGroup.Post("/2fa/setup", deps.RateLimits.AuthGeneral, deps.SecurityHandler.SetupTwoFactor)
	securityGroup.Post("/2fa/enable", deps.RateLimits.AuthGeneral, deps.SecurityHandler.EnableTwoFactor)
	securityGroup.Post("/2fa/disable", deps.RateLimits.AuthGeneral, deps.SecurityHandler.DisableTwoFactor)

	savedJobsGroup := v1.Group("/saved-jobs", middleware.RequireAuth(), middleware.RequireRoles("candidate"))
	savedJobsGroup.Get("/", deps.SavedJobHandler.List)
	savedJobsGroup.Post("/", deps.SavedJobHandler.Save)
	savedJobsGroup.Delete("/:vacancy_id", deps.SavedJobHandler.Unsave)

	notificationsGroup := v1.Group("/notifications", middleware.RequireAuth())
	notificationsGroup.Get("/", deps.NotificationHandler.List)
	notificationsGroup.Post("/read-all", deps.NotificationHandler.MarkAllRead)
	notificationsGroup.Post("/:id/read", deps.NotificationHandler.MarkRead)
	notificationsGroup.Delete("/:id", deps.NotificationHandler.Delete)

	if deps.FileHandler != nil {
		if deps.FileStorageDir != "" {
			v1.Static("/files/logos", filepath.Join(deps.FileStorageDir, "logos"), fiber.Static{
				ModifyResponse: func(c *fiber.Ctx) error {
					c.Set(fiber.HeaderCrossOriginResourcePolicy, "cross-origin")
					return nil
				},
			})
		}

		filesGroup := v1.Group("/files", middleware.RequireAuth())
		filesGroup.Post("/upload", deps.RateLimits.FileUpload, middleware.RequireRoles("candidate"), deps.FileHandler.Upload)
		filesGroup.Get("/:id/download", deps.FileHandler.Download)
		v1.Post("/profile/avatar", middleware.RequireAuth(), deps.RateLimits.FileUpload, deps.FileHandler.UploadAvatar)
		v1.Delete("/profile/avatar", middleware.RequireAuth(), deps.FileHandler.DeleteAvatar)
		v1.Get("/files/avatars/:filename", deps.FileHandler.ServeAvatar)
		v1.Get("/files/logos/:filename", deps.FileHandler.ServeCompanyLogo)
	}

	recruiterVacanciesGroup := v1.Group("/recruiter/vacancies", middleware.RequireAuth(), middleware.RequireRoles("recruiter"))
	recruiterVacanciesGroup.Get("/", deps.VacancyHandler.ListRecruiterVacancies)
	recruiterVacanciesGroup.Get("/:id", deps.VacancyHandler.GetRecruiterVacancy)

	v1.Get("/home/stats", deps.RateLimits.Public, deps.VacancyHandler.GetHomeStats)
	v1.Get("/vacancies", deps.RateLimits.Public, deps.VacancyHandler.ListPublicVacancies)
	v1.Get("/vacancies/categories", deps.RateLimits.Public, deps.VacancyHandler.GetCategoryStats)
	v1.Get("/vacancy-categories", deps.RateLimits.Public, deps.VacancyHandler.GetCategoryStats)
	v1.Get("/vacancies/:id", deps.VacancyHandler.GetPublicVacancy)
	v1.Post("/vacancies/:id/applications", middleware.RequireAuth(), middleware.RequireRoles("candidate"), deps.ApplicationHandler.Apply)
	v1.Get("/vacancies/:id/applicants", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.ApplicationHandler.ListApplicants)
	v1.Get("/vacancies/:id/applicants/export.csv", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.ApplicationHandler.ExportApplicantsCSV)
	v1.Post("/vacancies", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.VacancyHandler.Create)
	v1.Patch("/vacancies/:id", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.VacancyHandler.Update)
	v1.Post("/vacancies/:id/publish", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.VacancyHandler.Publish)
	v1.Post("/vacancies/:id/close", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.VacancyHandler.Close)
	v1.Post("/vacancies/:id/archive", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.VacancyHandler.Archive)

	applicationsGroup := v1.Group("/applications", middleware.RequireAuth())
	applicationsGroup.Get("/me", middleware.RequireRoles("candidate"), deps.ApplicationHandler.ListMyApplications)
	applicationsGroup.Get("/:id", middleware.RequireRoles("candidate"), deps.ApplicationHandler.GetApplication)
	applicationsGroup.Get("/:id/interviews", deps.ApplicationHandler.ListInterviews)
	applicationsGroup.Post("/:id/interviews", middleware.RequireRoles("recruiter"), deps.ApplicationHandler.ScheduleInterview)
	applicationsGroup.Post("/:id/withdraw", middleware.RequireRoles("candidate"), deps.ApplicationHandler.Withdraw)
	applicationsGroup.Patch("/:id/stage", middleware.RequireRoles("recruiter"), deps.ApplicationHandler.ChangeStage)
	applicationsGroup.Post("/:id/reject", middleware.RequireRoles("recruiter"), deps.ApplicationHandler.Reject)
	applicationsGroup.Post("/:id/hire", middleware.RequireRoles("recruiter"), deps.ApplicationHandler.Hire)

	recruiterApplicationsGroup := v1.Group("/recruiter/applications", middleware.RequireAuth(), middleware.RequireRoles("recruiter"))
	recruiterApplicationsGroup.Get("/:id", deps.ApplicationHandler.GetRecruiterApplication)

	v1.Patch("/interviews/:id", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.ApplicationHandler.UpdateInterview)
	v1.Post("/interviews/:id/cancel", middleware.RequireAuth(), middleware.RequireRoles("recruiter"), deps.ApplicationHandler.CancelInterview)

	v1.Get("/salaries", deps.RateLimits.Public, deps.VacancyHandler.ListSalaryInsights)

	if deps.AdminHandler != nil && deps.AdminMiddleware != nil {
		adminGroup := v1.Group("/admin", middleware.RequireAuth(), deps.AdminMiddleware)
		adminGroup.Get("/me", deps.AdminHandler.Me)
		adminGroup.Get("/overview", deps.AdminHandler.Overview)
		adminGroup.Get("/users", deps.AdminHandler.ListUsers)
		adminGroup.Get("/users/:id", deps.AdminHandler.GetUser)
		adminGroup.Post("/users/:id/block", deps.AdminHandler.BlockUser)
		adminGroup.Post("/users/:id/unblock", deps.AdminHandler.UnblockUser)
		adminGroup.Delete("/users/:id", deps.AdminHandler.DeleteUser)
		adminGroup.Get("/candidates", deps.AdminHandler.ListCandidates)
		adminGroup.Get("/recruiters", deps.AdminHandler.ListRecruiters)
		adminGroup.Get("/companies", deps.AdminHandler.ListCompanies)
		adminGroup.Get("/companies/:id", deps.AdminHandler.GetCompany)
		adminGroup.Delete("/companies/:id", deps.AdminHandler.DeleteCompany)
		adminGroup.Get("/vacancies", deps.AdminHandler.ListVacancies)
		adminGroup.Post("/vacancies/:id/publish", deps.AdminHandler.PublishVacancy)
		adminGroup.Post("/vacancies/:id/archive", deps.AdminHandler.ArchiveVacancy)
		adminGroup.Post("/vacancies/:id/unpublish", deps.AdminHandler.UnpublishVacancy)
		adminGroup.Delete("/vacancies/:id", deps.AdminHandler.DeleteVacancy)
		adminGroup.Get("/applications", deps.AdminHandler.ListApplications)
		adminGroup.Get("/applications/:id", deps.AdminHandler.GetApplication)
		adminGroup.Get("/analytics", deps.AdminHandler.GetAnalytics)
	}
}
