package config

import (
	"log/slog"
	"os"
	"strings"
)

// InitLogger inicializa el logger global según el entorno
func InitLogger(env string) *slog.Logger {
	var handler slog.Handler
	level := slog.LevelInfo

	if strings.ToLower(env) == "development" {
		level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     level,
			AddSource: true,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     level,
			AddSource: false,
		})
	}

	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}
