package logger

import (
	"log/slog"
	"os"

	"zerebro/internal/enums"
)

// Init configures the global slog logger (JSON in production, text in development).
func Init(env string) {
	var handler slog.Handler
	if env == enums.EnvProduction {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	slog.SetDefault(slog.New(handler))
}
