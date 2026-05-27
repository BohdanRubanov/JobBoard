package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"course_work/internal/config"
	"course_work/internal/module"
	"go.uber.org/zap"
)

func main() {
	bootstrapLogger, _ := zap.NewProduction()
	defer func() {
		_ = bootstrapLogger.Sync()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		bootstrapLogger.Error("failed to load config", zap.Error(err))
		os.Exit(1)
	}

	app, err := module.NewApplication(ctx, cfg)
	if err != nil {
		bootstrapLogger.Error("failed to bootstrap application", zap.Error(err))
		os.Exit(1)
	}
	defer func() {
		_ = app.Logger.Sync()
	}()

	serverErrCh := make(chan error, 1)

	go func() {
		if err := app.Start(); err != nil {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	select {
	case <-ctx.Done():
		app.Logger.Info("shutdown signal received")
	case err, ok := <-serverErrCh:
		if ok && err != nil {
			app.Logger.Error("server exited with error", zap.Error(err))
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error("failed to shutdown cleanly", zap.Error(err))
		os.Exit(1)
	}

	app.Logger.Info(fmt.Sprintf("%s stopped", cfg.App.Name))
}
