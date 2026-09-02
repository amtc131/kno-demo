package config

import (
	"errors"
	"log/slog"
	"testing"
)

const testDSN = "postgres://kno:kno@localhost:5432/kno?sslmode=disable"

func TestLoadValoresPorDefecto(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("PORT", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")
	t.Setenv("DATABASE_URL", testDSN)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.Addr != ":8081" {
		t.Errorf("Addr = %q, se esperaba \":8081\"", cfg.Addr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, se esperaba info", cfg.LogLevel)
	}
	if cfg.DBConnectTimeout.String() != "10s" {
		t.Errorf("DBConnectTimeout = %v, se esperaba 10s", cfg.DBConnectTimeout)
	}
}

func TestLoadLeeElEntorno(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("DB_CONNECT_TIMEOUT", "3s")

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
	if cfg.DatabaseURL != testDSN {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.DBConnectTimeout.String() != "3s" {
		t.Errorf("DBConnectTimeout = %v", cfg.DBConnectTimeout)
	}
}

func TestLoadOrigenesCORS(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173, https://kno.mx ,")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("AllowedOrigins = %v, se esperaban 2", cfg.AllowedOrigins)
	}
	if cfg.AllowedOrigins[0] != "http://localhost:5173" || cfg.AllowedOrigins[1] != "https://kno.mx" {
		t.Errorf("AllowedOrigins = %v", cfg.AllowedOrigins)
	}
}

func TestLoadOrigenCORSPorDefecto(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("CORS_ALLOWED_ORIGINS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "http://localhost:5173" {
		t.Errorf("AllowedOrigins = %v, se esperaba el origen de desarrollo", cfg.AllowedOrigins)
	}
}

func TestLoadExigeDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("se esperaba ErrMissingDatabaseURL, se obtuvo %v", err)
	}
}

func TestLoadRechazaNivelInvalido(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("LOG_LEVEL", "verboso")

	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error por LOG_LEVEL inválido")
	}
}

func TestLoadServicioDeImagenesPorDefecto(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	// Nunca localhost: dentro de un contenedor apuntaría al propio contenedor.
	if cfg.ImageServiceURL != "http://image:8083" {
		t.Errorf("ImageServiceURL = %q", cfg.ImageServiceURL)
	}
	if cfg.ImageServiceTimeout.String() != "25s" {
		t.Errorf("ImageServiceTimeout = %v", cfg.ImageServiceTimeout)
	}
	if cfg.MaxUploadBytes != 5242880 {
		t.Errorf("MaxUploadBytes = %d", cfg.MaxUploadBytes)
	}
}

func TestLoadRechazaLimitesDeSubidaInvalidos(t *testing.T) {
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("MAX_UPLOAD_BYTES", "0")

	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error con MAX_UPLOAD_BYTES=0")
	}

	t.Setenv("MAX_UPLOAD_BYTES", "")
	t.Setenv("IMAGE_SERVICE_TIMEOUT", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error con IMAGE_SERVICE_TIMEOUT=0s")
	}
}
