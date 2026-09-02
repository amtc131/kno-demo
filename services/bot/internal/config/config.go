// Package config carga la configuración del servicio desde variables de entorno.
package config

import (
	"errors"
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

	// PostgreSQL. Solo hace falta con WhatsApp activado: el bot resuelve ahí
	// el negocio al que pertenece cada mensaje.
	DatabaseURL      string
	DBConnectTimeout time.Duration

	// WhatsApp Cloud API. Ver WhatsAppConfig.
	WhatsApp WhatsAppConfig
}

/*
 * WhatsAppConfig son las credenciales de la integración con Meta.
 *
 * Enabled manda: mientras esté en falso, el servicio funciona como hasta ahora
 * y no monta el webhook. Al activarlo, los tres secretos son obligatorios —un
 * webhook público sin App Secret aceptaría peticiones de cualquiera— y el
 * servicio no arranca sin ellos.
 *
 * Ninguno de estos valores se registra nunca en el log.
 */
type WhatsAppConfig struct {
	Enabled bool
	// VerifyToken es el secreto compartido del alta del webhook (GET).
	VerifyToken string
	// AccessToken autentica las llamadas a Graph API.
	AccessToken string
	// AppSecret firma las notificaciones que manda Meta (POST).
	AppSecret string
	// GraphAPIVersion se configura porque Meta la va moviendo.
	GraphAPIVersion string
	// HTTPTimeout acota cada llamada a Graph API.
	HTTPTimeout time.Duration
}

// ErrMissingDatabaseURL detiene el arranque cuando el webhook está activo pero
// no hay base: sin ella no se puede resolver el negocio de un mensaje, y
// responder sin saber de quién es el número sería romper el aislamiento.
var ErrMissingDatabaseURL = errors.New(
	"WHATSAPP_ENABLED=true exige DATABASE_URL: el bot resuelve el negocio por phone_number_id")

// ErrMissingWhatsAppSecrets detiene el arranque cuando la integración está
// activada pero le falta algún secreto.
var ErrMissingWhatsAppSecrets = errors.New(
	"WHATSAPP_ENABLED=true exige WHATSAPP_VERIFY_TOKEN, WHATSAPP_ACCESS_TOKEN y META_APP_SECRET")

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

	whatsapp, err := loadWhatsApp()
	if err != nil {
		return Config{}, err
	}

	connectTimeout, err := time.ParseDuration(env("DB_CONNECT_TIMEOUT", "10s"))
	if err != nil {
		return Config{}, fmt.Errorf("DB_CONNECT_TIMEOUT inválido: %w", err)
	}

	// Sin WhatsApp el bot sigue funcionando sin base, como hasta ahora.
	databaseURL := os.Getenv("DATABASE_URL")
	if whatsapp.Enabled && databaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}

	return Config{
		ServiceName:      env("SERVICE_NAME", "kno-bot"),
		Addr:             ":" + env("PORT", "8082"),
		LogLevel:         level,
		AIProvider:       env("AI_PROVIDER", "mock"),
		ShutdownTimeout:  timeout,
		DatabaseURL:      databaseURL,
		DBConnectTimeout: connectTimeout,
		WhatsApp:         whatsapp,
	}, nil
}

// loadWhatsApp lee la configuración de Meta. Sin WHATSAPP_ENABLED=true no se
// exige nada: la integración simplemente no existe.
func loadWhatsApp() (WhatsAppConfig, error) {
	enabled := env("WHATSAPP_ENABLED", "false") == "true"

	httpTimeout, err := time.ParseDuration(env("WHATSAPP_HTTP_TIMEOUT", "5s"))
	if err != nil {
		return WhatsAppConfig{}, fmt.Errorf("WHATSAPP_HTTP_TIMEOUT inválido: %w", err)
	}
	if httpTimeout <= 0 {
		return WhatsAppConfig{}, fmt.Errorf(
			"WHATSAPP_HTTP_TIMEOUT debe ser mayor que cero, es %s", httpTimeout)
	}

	cfg := WhatsAppConfig{
		Enabled:         enabled,
		VerifyToken:     os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		AccessToken:     os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		AppSecret:       os.Getenv("META_APP_SECRET"),
		GraphAPIVersion: env("WHATSAPP_GRAPH_API_VERSION", "v21.0"),
		HTTPTimeout:     httpTimeout,
	}

	// Activado sin secretos sería un webhook abierto: mejor no arrancar.
	if cfg.Enabled && (cfg.VerifyToken == "" || cfg.AccessToken == "" || cfg.AppSecret == "") {
		return WhatsAppConfig{}, ErrMissingWhatsAppSecrets
	}

	return cfg, nil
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
