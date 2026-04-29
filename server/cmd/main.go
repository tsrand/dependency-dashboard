package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/ts-alexandr/dependency-dashboard/config"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := initialize(ctx); err != nil {
		slog.With("error", err).Error("failed to initialize service")

		return
	}

	slog.Info("service started")

	<-ctx.Done()
	slog.Warn("service interrupted via signal")

	time.Sleep(config.ShutdownDelay)
	slog.Info("service gracefully stopped")
}
