package module

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/config"
	"course_work/internal/middleware"
	platformauth "course_work/internal/platform/auth"
	"course_work/internal/platform/cache"
	"course_work/internal/platform/db"
	platformemail "course_work/internal/platform/email"
	platformlogger "course_work/internal/platform/logger"
	"course_work/internal/platform/ratelimit"
	"course_work/internal/platform/tx"
	"course_work/internal/repository/postgres"
	httptransport "course_work/internal/transport/http"
	"course_work/internal/transport/http/handler"
	adminusecase "course_work/internal/usecase/admin"
	applicationusecase "course_work/internal/usecase/application"
	authusecase "course_work/internal/usecase/auth"
	companyusecase "course_work/internal/usecase/company"
	fileusecase "course_work/internal/usecase/file"
	notificationusecase "course_work/internal/usecase/notification"
	candidateprofileusecase "course_work/internal/usecase/profile/candidate"
	recruiterprofileusecase "course_work/internal/usecase/profile/recruiter"
	savedjobusecase "course_work/internal/usecase/savedjob"
	securityusecase "course_work/internal/usecase/security"
	userusecase "course_work/internal/usecase/user"
	vacancyusecase "course_work/internal/usecase/vacancy"
	"course_work/pkg/validate"
)

type Application struct {
	Config config.Config
	Logger *zap.Logger
	HTTP   *fiber.App
	DB     *pgxpool.Pool
}

func NewApplication(ctx context.Context, cfg config.Config) (*Application, error) {
	logger, err := platformlogger.New(cfg.App)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	dbPool, err := db.NewPool(ctx, cfg.DB)
	if err != nil {
		return nil, err
	}

	var appCache cache.Cache = cache.NewNoopCache()
	var rateLimiter ratelimit.Limiter = ratelimit.NewMemoryLimiter()
	if cfg.Redis.Enabled {
		rc, redisErr := cache.NewRedisCache(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
		if redisErr != nil {
			logger.Warn("redis unavailable, continuing without cache and with in-process rate limits", zap.Error(redisErr))
		} else {
			appCache = rc
			rateLimiter = ratelimit.NewRedisLimiter(rc.Client())
			logger.Info("redis cache and shared rate limiter initialized", zap.String("addr", cfg.Redis.Addr))
		}
	} else if cfg.RateLimit.Enabled {
		logger.Warn("redis disabled: rate limits use in-process store (not shared across instances)")
	}

	rateLimits := middleware.NewRateLimitHandlers(rateLimiter, cfg.RateLimit, logger)

	logger.Info("postgres pool initialized",
		zap.Int32("max_conns", cfg.DB.MaxConns),
		zap.Int32("min_conns", cfg.DB.MinConns),
		zap.String("migrations_dir", cfg.DB.MigrationsDir),
	)

	passwordHasher := platformauth.NewArgon2Hasher()
	tokenManager := platformauth.NewJWTManager(cfg.Auth)
	emailSender := platformemail.NewSender(logger, cfg.Email)
	txManager := tx.NewManager(dbPool)
	validator := validate.New()

	userRepo := postgres.NewUserRepository(dbPool)
	sessionRepo := postgres.NewSessionRepository(dbPool)
	twoFactorRepo := postgres.NewTwoFactorRepository(dbPool)
	emailVerificationTokenRepo := postgres.NewEmailVerificationTokenRepository(dbPool)
	candidateProfileRepo := postgres.NewCandidateProfileRepository(dbPool)
	recruiterProfileRepo := postgres.NewRecruiterProfileRepository(dbPool)
	companyRepo := postgres.NewCompanyRepository(dbPool)
	vacancyRepo := postgres.NewVacancyRepository(dbPool)
	applicationRepo := postgres.NewApplicationRepository(dbPool)
	interviewRepo := postgres.NewInterviewRepository(dbPool)
	savedJobRepo := postgres.NewSavedJobRepository(dbPool)
	notificationRepo := postgres.NewNotificationRepository(dbPool)
	fileRepo := postgres.NewFileRepository(dbPool)

	authService := authusecase.NewService(authusecase.Dependencies{
		Users:                   userRepo,
		Sessions:                sessionRepo,
		TwoFactors:              twoFactorRepo,
		EmailVerificationTokens: emailVerificationTokenRepo,
		TxManager:               txManager,
		PasswordHasher:          passwordHasher,
		TokenManager:            tokenManager,
		EmailSender:             emailSender,
		CandidateProfiles:       candidateProfileRepo,
		RecruiterProfiles:       recruiterProfileRepo,
		Companies:               companyRepo,
		AuthConfig:              cfg.Auth,
		Logger:                  logger,
	})
	userService := userusecase.NewService(userRepo)
	notificationService := notificationusecase.NewService(notificationRepo, logger)
	candidateProfileService := candidateprofileusecase.NewService(candidateProfileRepo, logger)
	recruiterProfileService := recruiterprofileusecase.NewService(recruiterProfileRepo, logger)
	companyService := companyusecase.NewService(companyRepo, txManager, appCache, logger)
	securityService := securityusecase.NewService(userRepo, sessionRepo, twoFactorRepo, txManager, passwordHasher, cfg.Auth, notificationService, logger)
	vacancyService := vacancyusecase.NewService(vacancyRepo, recruiterProfileRepo, txManager, appCache, logger)
	applicationService := applicationusecase.NewService(applicationRepo, interviewRepo, vacancyRepo, candidateProfileRepo, recruiterProfileRepo, userRepo, notificationService, emailSender, txManager, logger)
	savedJobService := savedjobusecase.NewService(savedJobRepo, vacancyRepo, logger)
	fileService := fileusecase.NewService(fileRepo, userRepo, candidateProfileRepo, recruiterProfileRepo, cfg.Storage.FileStorageDir, logger)
	adminRepo := postgres.NewAdminRepository(dbPool)
	adminService := adminusecase.NewService(adminRepo, cfg.Admin.Emails)

	app := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		ReadTimeout:           cfg.HTTP.ReadTimeout,
		WriteTimeout:          cfg.HTTP.WriteTimeout,
		IdleTimeout:           cfg.HTTP.IdleTimeout,
		BodyLimit:             cfg.HTTP.BodyLimitBytes,
		DisableStartupMessage: true,
		ErrorHandler:          apperrors.FiberErrorHandler(logger),
	})

	middleware.Register(app, middleware.Dependencies{
		Logger:       logger,
		AllowOrigins: cfg.CORS.AllowOrigins,
		TokenManager: tokenManager,
		SessionRepo:  sessionRepo,
	})

	healthHandler := handler.NewHealthHandler(cfg.App.Name, cfg.App.Env, dbPool)
	docsHandler := handler.NewDocsHandler()
	authHandler := handler.NewAuthHandler(authService, validator)
	userHandler := handler.NewUserHandler(userService)
	candidateProfileHandler := handler.NewCandidateProfileHandler(candidateProfileService, validator)
	recruiterProfileHandler := handler.NewRecruiterProfileHandler(recruiterProfileService, validator)
	companyHandler := handler.NewCompanyHandler(companyService, fileService, validator)
	securityHandler := handler.NewSecurityHandler(securityService, validator)
	vacancyHandler := handler.NewVacancyHandler(vacancyService, validator)
	applicationHandler := handler.NewApplicationHandler(applicationService, validator)
	savedJobHandler := handler.NewSavedJobHandler(savedJobService, validator)
	notificationHandler := handler.NewNotificationHandler(notificationService, validator)
	fileHandler := handler.NewFileHandler(fileService)
	adminHandler := handler.NewAdminHandler(adminService, validator)

	httptransport.RegisterRoutes(app, httptransport.Dependencies{
		HealthHandler:           healthHandler,
		DocsHandler:             docsHandler,
		AuthHandler:             authHandler,
		UserHandler:             userHandler,
		CandidateProfileHandler: candidateProfileHandler,
		RecruiterProfileHandler: recruiterProfileHandler,
		CompanyHandler:          companyHandler,
		SecurityHandler:         securityHandler,
		VacancyHandler:          vacancyHandler,
		ApplicationHandler:      applicationHandler,
		SavedJobHandler:         savedJobHandler,
		NotificationHandler:     notificationHandler,
		FileHandler:             fileHandler,
		AdminHandler:            adminHandler,
		AdminMiddleware:         middleware.RequireAdmin(cfg.Admin.Emails, userRepo),
		RateLimits:              rateLimits,
		FileStorageDir:          cfg.Storage.FileStorageDir,
	})

	return &Application{
		Config: cfg,
		Logger: logger,
		HTTP:   app,
		DB:     dbPool,
	}, nil
}

func (a *Application) Start() error {
	address := fmt.Sprintf("%s:%d", a.Config.HTTP.Host, a.Config.HTTP.Port)
	a.Logger.Info("starting HTTP server", zap.String("address", address))
	return a.HTTP.Listen(address)
}

func (a *Application) Shutdown(ctx context.Context) error {
	a.Logger.Info("shutting down HTTP server")

	if err := a.HTTP.ShutdownWithContext(ctx); err != nil {
		return fmt.Errorf("shutdown fiber app: %w", err)
	}

	a.DB.Close()
	return nil
}
