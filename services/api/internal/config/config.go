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

	"github.com/amtc131/kno-demo/services/api/internal/auth"
)

// Config es todo lo que el servicio necesita saber del entorno.
type Config struct {
	ServiceName      string
	Addr             string
	LogLevel         slog.Level
	DatabaseURL      string
	DBConnectTimeout time.Duration
	ShutdownTimeout  time.Duration
	// Orígenes exactos que pueden llamar a la API desde un navegador.
	// Sin comodines: ver httpx.WithCORS.
	AllowedOrigins []string

	// Host del servicio de imágenes. Se antepone a las rutas guardadas para
	// componer las URLs al responder; vacío las deja relativas.
	ImageBaseURL string

	/*
	 * Servicio de imágenes visto desde la API (red interna), que no tiene por
	 * qué coincidir con ImageBaseURL: esa es la que usa el navegador para
	 * *leer* las imágenes, y esta la que usa la API para *escribirlas*. En
	 * compose son "http://image:8083" y "http://localhost:8083".
	 */
	ImageServiceURL     string
	ImageServiceTimeout time.Duration
	// Tamaño máximo de una subida al panel. Debe ser <= MAX_UPLOAD_BYTES del
	// servicio de imágenes: la API reempaqueta el multipart y añade unos bytes.
	MaxUploadBytes int64

	// Vigencia de la sesión, y si la cookie exige HTTPS. En desarrollo se sirve
	// por http://localhost, así que Secure va en falso; en producción, true.
	SessionTTL          time.Duration
	SessionCookieSecure bool
	// Coste de bcrypt al derivar contraseñas.
	BcryptCost int

	// Límite de intentos de login dentro de LoginRateWindow.
	LoginRateIPAttempts    int
	LoginRateEmailAttempts int
	LoginRateWindow        time.Duration
	// Cuántos proxies de confianza hay delante. 0 = ninguno, se ignora
	// X-Forwarded-For. Ver httpx.ClientIP.
	TrustedProxies int
}

// ErrMissingDatabaseURL detiene el arranque cuando falta la conexión. Es
// deliberado: sin base de datos la API no debe levantar sirviendo datos de
// ejemplo, porque eso se vería igual que funcionar bien.
var ErrMissingDatabaseURL = errors.New("DATABASE_URL es obligatorio")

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

	connectTimeout, err := time.ParseDuration(env("DB_CONNECT_TIMEOUT", "10s"))
	if err != nil {
		return Config{}, fmt.Errorf("DB_CONNECT_TIMEOUT inválido: %w", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}

	// 25s cubre de sobra el procesamiento síncrono de una imagen de 5 MB y
	// queda por debajo del WriteTimeout del servidor (30s): así el 504 lo da la
	// API en vez de cortarse la respuesta a medias.
	imageTimeout, err := time.ParseDuration(env("IMAGE_SERVICE_TIMEOUT", "25s"))
	if err != nil {
		return Config{}, fmt.Errorf("IMAGE_SERVICE_TIMEOUT inválido: %w", err)
	}
	if imageTimeout <= 0 {
		return Config{}, fmt.Errorf("IMAGE_SERVICE_TIMEOUT debe ser mayor que cero, es %s", imageTimeout)
	}

	maxUpload, err := strconv.ParseInt(env("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	if err != nil {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES inválido: %w", err)
	}
	if maxUpload <= 0 {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES debe ser mayor que cero, es %d", maxUpload)
	}

	sessionTTL, err := time.ParseDuration(env("SESSION_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL inválido: %w", err)
	}

	bcryptCost, err := strconv.Atoi(env("BCRYPT_COST", strconv.Itoa(auth.DefaultCost)))
	if err != nil {
		return Config{}, fmt.Errorf("BCRYPT_COST inválido: %w", err)
	}

	rateWindow, err := time.ParseDuration(env("LOGIN_RATE_WINDOW", "15m"))
	if err != nil {
		return Config{}, fmt.Errorf("LOGIN_RATE_WINDOW inválido: %w", err)
	}

	ipAttempts, err := strconv.Atoi(env("LOGIN_RATE_IP_ATTEMPTS", "20"))
	if err != nil {
		return Config{}, fmt.Errorf("LOGIN_RATE_IP_ATTEMPTS inválido: %w", err)
	}

	emailAttempts, err := strconv.Atoi(env("LOGIN_RATE_EMAIL_ATTEMPTS", "5"))
	if err != nil {
		return Config{}, fmt.Errorf("LOGIN_RATE_EMAIL_ATTEMPTS inválido: %w", err)
	}

	/*
	 * Cuántos proxies de confianza hay delante. 0 (por defecto) ignora
	 * X-Forwarded-For y usa la dirección de la conexión: es lo correcto cuando
	 * el servicio se expone directamente, como en docker compose. Detrás de un
	 * balanceador o un CDN hay que declarar cuántos son, o el límite de
	 * intentos se saltaría inventando la cabecera.
	 */
	trustedProxies, err := strconv.Atoi(env("TRUSTED_PROXIES", "0"))
	if err != nil {
		return Config{}, fmt.Errorf("TRUSTED_PROXIES inválido: %w", err)
	}
	if trustedProxies < 0 {
		return Config{}, fmt.Errorf("TRUSTED_PROXIES no puede ser negativo, es %d", trustedProxies)
	}

	return Config{
		ServiceName:      env("SERVICE_NAME", "kno-api"),
		Addr:             ":" + env("PORT", "8081"),
		LogLevel:         level,
		DatabaseURL:      databaseURL,
		DBConnectTimeout: connectTimeout,
		ShutdownTimeout:  timeout,
		AllowedOrigins:   splitOrigins(env("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		ImageBaseURL:     strings.TrimRight(os.Getenv("IMAGE_PUBLIC_BASE_URL"), "/"),
		// Por defecto, el nombre del servicio en compose: nunca localhost, que
		// dentro de un contenedor apunta al propio contenedor.
		ImageServiceURL:     strings.TrimRight(env("IMAGE_SERVICE_URL", "http://image:8083"), "/"),
		ImageServiceTimeout: imageTimeout,
		MaxUploadBytes:      maxUpload,
		SessionTTL:          sessionTTL,
		SessionCookieSecure: env("SESSION_COOKIE_SECURE", "false") == "true",
		BcryptCost:          bcryptCost,

		LoginRateIPAttempts:    ipAttempts,
		LoginRateEmailAttempts: emailAttempts,
		LoginRateWindow:        rateWindow,
		TrustedProxies:         trustedProxies,
	}, nil
}

// splitOrigins parte la lista separada por comas y descarta los vacíos.
func splitOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if o := strings.TrimSpace(part); o != "" {
			origins = append(origins, o)
		}
	}
	return origins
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
