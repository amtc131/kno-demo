// Package config carga la configuración del servicio desde variables de entorno.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Config es todo lo que el servicio necesita saber del entorno.
type Config struct {
	ServiceName     string
	Addr            string
	LogLevel        slog.Level
	AIProvider      string
	ShutdownTimeout time.Duration
}

// Load lee el entorno y aplica valores por defecto aptos para desarrollo.
func Load() (Config, error) {
	level, err := parseLevel(env("LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}

	timeout, err := time.ParseDuration(env("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT inválido: %w", err)
	}

	return Config{
		ServiceName:     env("SERVICE_NAME", "kno-bot"),
		Addr:            ":" + env("PORT", "8082"),
		LogLevel:        level,
		AIProvider:      env("AI_PROVIDER", "mock"),
		ShutdownTimeout: timeout,
	}, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL inválido: %q", raw)
	}
}
