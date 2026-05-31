package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"course_work/internal/config"
	"course_work/internal/platform/db"
	platformlogger "course_work/internal/platform/logger"
	"go.uber.org/zap"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	steps := flag.Int("steps", 0, "number of steps to apply; 0 means all for up, 1 for down")
	flag.Parse()

	bootstrapLogger, _ := zap.NewProduction()
	defer func() {
		_ = bootstrapLogger.Sync()
	}()

	cfg, err := config.Load()
	if err != nil {
		bootstrapLogger.Error("failed to load config", zap.Error(err))
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger, err := platformlogger.New(cfg.App)
	if err != nil {
		bootstrapLogger.Error("failed to create logger", zap.Error(err))
		os.Exit(1)
	}
	defer func() {
		_ = logger.Sync()
	}()
	ctx := context.Background()

	pool, err := db.NewPool(ctx, cfg.DB)
	if err != nil {
		logger.Error("failed to connect to database", zap.Error(err))
		os.Exit(1)
	}
	defer pool.Close()

	migrator := db.NewMigrator(pool, cfg.DB.MigrationsDir)
	logger.Info("starting migrations", zap.String("direction", *direction), zap.Int("steps", *steps))

	switch *direction {
	case string(db.DirectionUp):
		if err := migrator.Up(ctx, *steps); err != nil {
			logger.Error("failed to apply migrations", zap.String("direction", *direction), zap.Int("steps", *steps), zap.Error(err))
			os.Exit(1)
		}
	case string(db.DirectionDown):
		effectiveSteps := *steps
		if effectiveSteps == 0 {
			effectiveSteps = 1
		}

		if err := migrator.Down(ctx, effectiveSteps); err != nil {
			logger.Error("failed to rollback migrations", zap.String("direction", *direction), zap.Int("steps", effectiveSteps), zap.Error(err))
			os.Exit(1)
		}
	default:
		logger.Error("invalid migration direction", zap.String("direction", *direction))
		os.Exit(1)
	}

	logger.Info("migrations completed", zap.String("direction", *direction), zap.Int("steps", *steps))
}
