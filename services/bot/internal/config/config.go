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

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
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

	// IA. Apagada por defecto: con AI_ENABLED=false el bot se comporta
	// exactamente como sin esta capa. Ver AIConfig.
	AI AIConfig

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

	/*
	 * BookingConversation activa la reserva dentro de WhatsApp. Apagada —que
	 * es lo de por defecto—, la intención de reservar sigue contestando el
	 * enlace externo del negocio, exactamente como antes.
	 *
	 * BookingConversationTTL es cuánto vive una conversación a medias antes de
	 * empezar de cero.
	 */
	BookingConversation    bool
	BookingConversationTTL time.Duration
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

	aiCfg, err := loadAI()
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
		AI:               aiCfg,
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

	conversationTTL, err := time.ParseDuration(env("CONVERSATION_TTL", "15m"))
	if err != nil {
		return WhatsAppConfig{}, fmt.Errorf("CONVERSATION_TTL inválido: %w", err)
	}
	if conversationTTL <= 0 {
		return WhatsAppConfig{}, fmt.Errorf(
			"CONVERSATION_TTL debe ser mayor que cero, es %s", conversationTTL)
	}

	cfg := WhatsAppConfig{
		Enabled:                enabled,
		BookingConversation:    env("BOOKING_CONVERSATION_ENABLED", "false") == "true",
		BookingConversationTTL: conversationTTL,
		VerifyToken:            os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		AccessToken:            os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		AppSecret:              os.Getenv("META_APP_SECRET"),
		GraphAPIVersion:        env("WHATSAPP_GRAPH_API_VERSION", "v21.0"),
		HTTPTimeout:            httpTimeout,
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

/*
 * AIConfig es la capa de interpretación.
 *
 * Enabled manda: apagada, el bot responde solo con su matcher determinístico,
 * que es lo que hace hoy. Encendida, el modelo únicamente clasifica mensajes
 * que el matcher no entiende; nunca escribe la respuesta al cliente.
 *
 * La API key no se registra nunca en el log.
 */
type AIConfig struct {
	Enabled bool
	// Provider elige la implementación: "mock" (reglas locales, sin red),
	// "gemini" u "openai". Es distinta de AI_PROVIDER, que configura el
	// proveedor de respuestas de la ruta de prueba /api/v1/messages/test.
	Provider string
	/*
	 * APIKey y Model son los del proveedor elegido, ya resueltos.
	 *
	 * Cada uno lee su propia variable —GEMINI_API_KEY y AI_MODEL, o
	 * OPENAI_API_KEY y OPENAI_MODEL—, para que tener las dos configuradas a la
	 * vez no obligue a recordar cuál gana. Cambiar de proveedor es cambiar
	 * AI_INTERPRETER y nada más.
	 */
	APIKey string
	// MaxRequestsPerMinute limita las llamadas reales al modelo. En memoria y
	// por instancia: ver ai.RateLimited.
	MaxRequestsPerMinute int
	// Model es el identificador del modelo del proveedor.
	Model string
	// ThinkingLevel ajusta el razonamiento del modelo. Vacío usa el mínimo que
	// fija el cliente; "none" no envía el campo.
	ThinkingLevel string
	// Timeout acota cada clasificación; MinConfidence es el umbral por debajo
	// del cual la interpretación se descarta.
	Timeout       time.Duration
	MinConfidence float64
}

// ErrMissingAIKey detiene el arranque cuando se pide un proveedor real sin
// credencial: es preferible no levantar a fallar en cada mensaje.
var ErrMissingAIKey = errors.New(
	"AI_ENABLED=true con AI_INTERPRETER=gemini exige GEMINI_API_KEY")

// ErrMissingOpenAIKey es lo mismo para el otro proveedor. Son errores distintos
// para que el mensaje diga qué variable falta.
var ErrMissingOpenAIKey = errors.New(
	"AI_ENABLED=true con AI_INTERPRETER=openai exige OPENAI_API_KEY")

// ErrUnknownAIProvider evita arrancar con un proveedor mal escrito.
var ErrUnknownAIProvider = errors.New("AI_INTERPRETER desconocido")

// loadAI lee la configuración del intérprete. Sin AI_ENABLED=true no se exige
// nada: la capa simplemente no existe.
func loadAI() (AIConfig, error) {
	cfg := AIConfig{
		Enabled:  env("AI_ENABLED", "false") == "true",
		Provider: env("AI_INTERPRETER", "mock"),
		// Vacío = el nivel por defecto del cliente; "none" no manda el campo.
		ThinkingLevel: os.Getenv("AI_THINKING_LEVEL"),
	}

	// La credencial y el modelo son los del proveedor elegido. "mock" no usa
	// ninguno de los dos, y toma los de Gemini por no dejar el campo vacío.
	switch cfg.Provider {
	case "openai":
		cfg.APIKey = os.Getenv("OPENAI_API_KEY")
		cfg.Model = env("OPENAI_MODEL", ai.DefaultOpenAIModel)
	default:
		cfg.APIKey = os.Getenv("GEMINI_API_KEY")
		cfg.Model = env("AI_MODEL", ai.DefaultModel)
	}

	timeout, err := time.ParseDuration(env("AI_TIMEOUT", "5s"))
	if err != nil {
		return AIConfig{}, fmt.Errorf("AI_TIMEOUT inválido: %w", err)
	}
	if timeout <= 0 {
		return AIConfig{}, fmt.Errorf("AI_TIMEOUT debe ser mayor que cero, es %s", timeout)
	}
	cfg.Timeout = timeout

	confidence, err := strconv.ParseFloat(env("AI_MIN_CONFIDENCE", "0.75"), 64)
	if err != nil {
		return AIConfig{}, fmt.Errorf("AI_MIN_CONFIDENCE inválido: %w", err)
	}
	if confidence <= 0 || confidence > 1 {
		return AIConfig{}, fmt.Errorf(
			"AI_MIN_CONFIDENCE debe estar en (0,1], es %v", confidence)
	}
	cfg.MinConfidence = confidence

	maxPerMinute, err := strconv.Atoi(env("AI_MAX_REQUESTS_PER_MINUTE", "20"))
	if err != nil {
		return AIConfig{}, fmt.Errorf("AI_MAX_REQUESTS_PER_MINUTE inválido: %w", err)
	}
	if maxPerMinute < 0 {
		return AIConfig{}, fmt.Errorf(
			"AI_MAX_REQUESTS_PER_MINUTE no puede ser negativo, es %d", maxPerMinute)
	}
	cfg.MaxRequestsPerMinute = maxPerMinute

	if !cfg.Enabled {
		return cfg, nil
	}

	switch cfg.Provider {
	case "mock":
	case "gemini":
		if cfg.APIKey == "" {
			return AIConfig{}, ErrMissingAIKey
		}
	case "openai":
		if cfg.APIKey == "" {
			return AIConfig{}, ErrMissingOpenAIKey
		}
	default:
		return AIConfig{}, fmt.Errorf("%w: %q", ErrUnknownAIProvider, cfg.Provider)
	}

	return cfg, nil
}
