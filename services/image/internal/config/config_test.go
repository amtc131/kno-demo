package config

import (
	"errors"
	"log/slog"
	"testing"
)

const testDSN = "postgres://kno:kno@localhost:5432/kno?sslmode=disable"

func TestLoadValoresPorDefecto(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("PORT", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.Addr != ":8083" {
		t.Errorf("Addr = %q, se esperaba \":8083\"", cfg.Addr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, se esperaba info", cfg.LogLevel)
	}
}

func TestLoadLeeElEntorno(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("PORT", "9999")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("MAX_UPLOAD_BYTES", "1024")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.Addr != ":9999" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, se esperaba debug", cfg.LogLevel)
	}
	if cfg.MaxUploadBytes != 1024 {
		t.Errorf("MaxUploadBytes = %d", cfg.MaxUploadBytes)
	}
}

func TestLoadRechazaNivelInvalido(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("LOG_LEVEL", "verboso")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error por LOG_LEVEL inválido")
	}
}

func TestLoadExigeDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("se esperaba ErrMissingDatabaseURL, se obtuvo %v", err)
	}
}
