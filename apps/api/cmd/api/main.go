package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"zerebro/internal/adapter/config"
	httphandler "zerebro/internal/adapter/handler/http"
	"zerebro/internal/adapter/logger"
	"zerebro/internal/adapter/server"
	"zerebro/internal/enums"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.App.Env)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := server.Build(ctx, cfg)
	defer app.Close()

	router := httphandler.NewRouter(cfg)
	httphandler.RegisterRoutes(router, app.Handlers)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTP.Port,
		Handler: router,
	}

	go func() {
		slog.Info("zerebro-api listening", "port", cfg.HTTP.Port, "env", cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down zerebro-api")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), enums.DefaultShutdownTimeoutSec*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced server shutdown", "error", err)
	}
}
