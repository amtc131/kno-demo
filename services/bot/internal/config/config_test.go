package config

import (
	"errors"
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

func TestLoadSinWhatsAppNoExigeNada(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.WhatsApp.Enabled {
		t.Error("WhatsApp debería estar desactivado por defecto")
	}
	if cfg.WhatsApp.GraphAPIVersion != "v21.0" {
		t.Errorf("GraphAPIVersion = %q", cfg.WhatsApp.GraphAPIVersion)
	}
	if cfg.WhatsApp.HTTPTimeout.String() != "5s" {
		t.Errorf("HTTPTimeout = %v", cfg.WhatsApp.HTTPTimeout)
	}
}

func TestLoadWhatsAppActivadoExigeLosSecretos(t *testing.T) {
	// Activado y sin secretos: el servicio no debe arrancar, o quedaría un
	// webhook público que no puede comprobar si quien llama es Meta.
	t.Setenv("WHATSAPP_ENABLED", "true")

	if _, err := Load(); !errors.Is(err, ErrMissingWhatsAppSecrets) {
		t.Fatalf("error = %v, se esperaba ErrMissingWhatsAppSecrets", err)
	}

	t.Setenv("WHATSAPP_VERIFY_TOKEN", "verify")
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "access")
	if _, err := Load(); !errors.Is(err, ErrMissingWhatsAppSecrets) {
		t.Fatal("sin META_APP_SECRET tampoco debería arrancar")
	}

	t.Setenv("META_APP_SECRET", "secret")
	// Con los secretos puestos falta todavía la base: el bot no puede
	// resolver el negocio de un mensaje sin ella.
	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("error = %v, se esperaba ErrMissingDatabaseURL", err)
	}

	t.Setenv("DATABASE_URL", "postgres://kno:kno@localhost:5432/kno?sslmode=disable")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if !cfg.WhatsApp.Enabled || cfg.WhatsApp.AppSecret != "secret" {
		t.Errorf("WhatsApp = %+v", cfg.WhatsApp)
	}
}

func TestLoadRechazaTimeoutDeWhatsAppInvalido(t *testing.T) {
	t.Setenv("WHATSAPP_HTTP_TIMEOUT", "0s")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error con WHATSAPP_HTTP_TIMEOUT=0s")
	}

	t.Setenv("WHATSAPP_HTTP_TIMEOUT", "no-es-una-duracion")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error con un timeout ilegible")
	}
}

// Sin WhatsApp el bot sigue arrancando sin base, como antes de V1.
func TestLoadSinWhatsAppNoExigeBase(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.DatabaseURL != "" {
		t.Errorf("DatabaseURL = %q, se esperaba vacía", cfg.DatabaseURL)
	}
	if cfg.DBConnectTimeout.String() != "10s" {
		t.Errorf("DBConnectTimeout = %v, se esperaba 10s", cfg.DBConnectTimeout)
	}
}

func TestLoadRechazaTimeoutDeConexionInvalido(t *testing.T) {
	t.Setenv("DB_CONNECT_TIMEOUT", "no-es-una-duracion")
	if _, err := Load(); err == nil {
		t.Fatal("se esperaba error con DB_CONNECT_TIMEOUT inválido")
	}
}
