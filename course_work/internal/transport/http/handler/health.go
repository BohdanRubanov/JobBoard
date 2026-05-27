package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	appName string
	env     string
	db      *pgxpool.Pool
}

func NewHealthHandler(appName string, env string, db *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{
		appName: appName,
		env:     env,
		db:      db,
	}
}

func (h *HealthHandler) Handle(c *fiber.Ctx) error {
	return h.Ready(c)
}

func (h *HealthHandler) Live(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
		"app":    h.appName,
		"env":    h.env,
		"time":   time.Now().UTC(),
	})
}

func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unhealthy",
			"app":    h.appName,
			"env":    h.env,
			"time":   time.Now().UTC(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
		"app":    h.appName,
		"env":    h.env,
		"time":   time.Now().UTC(),
	})
}
