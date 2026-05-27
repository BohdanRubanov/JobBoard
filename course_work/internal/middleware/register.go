package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"

	"course_work/internal/domain"
	platformauth "course_work/internal/platform/auth"
)

type Dependencies struct {
	Logger       *zap.Logger
	AllowOrigins []string
	TokenManager platformauth.TokenManager
	SessionRepo  domain.SessionRepository
}

func Register(app *fiber.App, deps Dependencies) {
	app.Use(compress.New(compress.Config{Level: compress.LevelBestSpeed}))
	app.Use(RequestID())
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: strings.Join(deps.AllowOrigins, ","),
		AllowHeaders: strings.Join([]string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			HeaderRequestID,
		}, ","),
		AllowMethods: strings.Join([]string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodPut,
			fiber.MethodPatch,
			fiber.MethodDelete,
			fiber.MethodOptions,
		}, ","),
	}))
	app.Use(Logging(deps.Logger))
	app.Use(AuthParser(deps.TokenManager, deps.SessionRepo))
}
