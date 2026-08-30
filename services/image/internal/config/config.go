// Package config carga la configuración del servicio desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// ErrMissingDatabaseURL detiene el arranque cuando falta la conexión.
var ErrMissingDatabaseURL = errors.New("DATABASE_URL es obligatorio")

// Config es todo lo que el servicio necesita saber del entorno.
type Config struct {
	ServiceName     string
	Addr            string
	LogLevel        slog.Level
	MaxUploadBytes  int64
	ShutdownTimeout time.Duration

	// Conexión a PostgreSQL, donde vive la metadata de las imágenes.
	DatabaseURL      string
	DBConnectTimeout time.Duration

	// Directorio raíz del almacenamiento local.
	StorageDir string
	// Prefijo de las URLs públicas. Vacío las deja relativas.
	PublicBaseURL string

	// Caja máxima de la versión optimizada y lado máximo del thumbnail.
	MaxWidth  int
	MaxHeight int
	ThumbMax  int
	// Calidad WebP, de 1 a 100.
	Quality float32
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

	maxUpload, err := strconv.ParseInt(env("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	if err != nil {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES inválido: %w", err)
	}

	maxWidth, err := positiveInt("IMAGE_MAX_WIDTH", "2000")
	if err != nil {
		return Config{}, err
	}
	maxHeight, err := positiveInt("IMAGE_MAX_HEIGHT", "2000")
	if err != nil {
		return Config{}, err
	}
	thumbMax, err := positiveInt("IMAGE_THUMB_MAX", "400")
	if err != nil {
		return Config{}, err
	}
	quality, err := positiveInt("IMAGE_WEBP_QUALITY", "80")
	if err != nil {
		return Config{}, err
	}
	if quality > 100 {
		return Config{}, fmt.Errorf("IMAGE_WEBP_QUALITY debe estar entre 1 y 100, es %d", quality)
	}

	connectTimeout, err := time.ParseDuration(env("DB_CONNECT_TIMEOUT", "10s"))
	if err != nil {
		return Config{}, fmt.Errorf("DB_CONNECT_TIMEOUT inválido: %w", err)
	}

	// Mismo patrón que services/api: sin base de datos el servicio no arranca,
	// porque una subida que no deja metadata no está realmente completa.
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}

	return Config{
		ServiceName:      env("SERVICE_NAME", "kno-image"),
		Addr:             ":" + env("PORT", "8083"),
		LogLevel:         level,
		MaxUploadBytes:   maxUpload,
		ShutdownTimeout:  timeout,
		DatabaseURL:      databaseURL,
		DBConnectTimeout: connectTimeout,
		StorageDir:       env("IMAGE_STORAGE_DIR", "data/images"),
		PublicBaseURL:    strings.TrimRight(os.Getenv("IMAGE_PUBLIC_BASE_URL"), "/"),
		MaxWidth:         maxWidth,
		MaxHeight:        maxHeight,
		ThumbMax:         thumbMax,
		Quality:          float32(quality),
	}, nil
}

// positiveInt lee un entero mayor que cero, o falla explicando cuál.
func positiveInt(key, fallback string) (int, error) {
	value, err := strconv.Atoi(env(key, fallback))
	if err != nil {
		return 0, fmt.Errorf("%s inválido: %w", key, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s debe ser mayor que cero, es %d", key, value)
	}
	return value, nil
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
