package config

import (
	"log/slog"
	"testing"
)

func TestLoadValoresPorDefecto(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("PORT", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.Addr != ":8082" {
		t.Errorf("Addr = %q, se esperaba \":8082\"", cfg.Addr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, se esperaba info", cfg.LogLevel)
	}
}

func TestLoadLeeElEntorno(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("AI_PROVIDER", "mock")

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
	if cfg.AIProvider != "mock" {
		t.Errorf("AIProvider = %q", cfg.AIProvider)
	}
}

func TestLoadRechazaNivelInvalido(t *testing.T) {
	t.Setenv("LOG_LEVEL", "verboso")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error por LOG_LEVEL inválido")
	}
}
