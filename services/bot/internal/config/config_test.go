package config

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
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
	t.Setenv("AI_INTERPRETER", "mock")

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

// Por defecto la IA está apagada y el bot no exige nada del proveedor.
func TestLoadAIApagadaPorDefecto(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Enabled {
		t.Error("AI debería estar apagada por defecto")
	}
	if cfg.AI.Timeout.String() != "5s" {
		t.Errorf("Timeout = %v, se esperaba 5s", cfg.AI.Timeout)
	}
	if cfg.AI.MinConfidence != 0.75 {
		t.Errorf("MinConfidence = %v, se esperaba 0.75", cfg.AI.MinConfidence)
	}
}

// Un proveedor real sin credencial no debe arrancar: fallaría en cada mensaje.
func TestLoadAIGeminiExigeClave(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_INTERPRETER", "gemini")

	if _, err := Load(); !errors.Is(err, ErrMissingAIKey) {
		t.Fatalf("error = %v, se esperaba ErrMissingAIKey", err)
	}

	t.Setenv("GEMINI_API_KEY", "clave-de-prueba")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if !cfg.AI.Enabled || cfg.AI.Provider != "gemini" {
		t.Errorf("AI = %+v", cfg.AI)
	}
}

/*
 * El segundo proveedor se elige igual: cambiando AI_INTERPRETER.
 *
 * Cada uno lee su propia credencial y su propio modelo, así que tener las dos
 * claves configuradas a la vez no cambia nada: manda AI_INTERPRETER.
 */
func TestLoadAIOpenAIExigeSuPropiaClave(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_INTERPRETER", "openai")

	// Tener la de Gemini no vale para OpenAI.
	t.Setenv("GEMINI_API_KEY", "clave-de-gemini")
	if _, err := Load(); !errors.Is(err, ErrMissingOpenAIKey) {
		t.Fatalf("error = %v, se esperaba ErrMissingOpenAIKey", err)
	}

	t.Setenv("OPENAI_API_KEY", "clave-de-openai")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Provider != "openai" {
		t.Errorf("Provider = %q", cfg.AI.Provider)
	}
	if cfg.AI.APIKey != "clave-de-openai" {
		t.Error("debería usarse OPENAI_API_KEY, no la de Gemini")
	}
	if cfg.AI.Model != ai.DefaultOpenAIModel {
		t.Errorf("Model = %q, se esperaba %q", cfg.AI.Model, ai.DefaultOpenAIModel)
	}
}

// Y al revés: con gemini se usa GEMINI_API_KEY aunque esté la de OpenAI.
func TestLoadAIGeminiNoUsaLaClaveDeOpenAI(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_INTERPRETER", "gemini")
	t.Setenv("OPENAI_API_KEY", "clave-de-openai")

	if _, err := Load(); !errors.Is(err, ErrMissingAIKey) {
		t.Fatalf("error = %v, se esperaba ErrMissingAIKey", err)
	}

	t.Setenv("GEMINI_API_KEY", "clave-de-gemini")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.APIKey != "clave-de-gemini" {
		t.Error("debería usarse GEMINI_API_KEY")
	}
	if cfg.AI.Model != ai.DefaultModel {
		t.Errorf("Model = %q, se esperaba el de Gemini", cfg.AI.Model)
	}
}

// OPENAI_MODEL sobrescribe el modelo por defecto de ese proveedor.
func TestLoadAIOpenAIModeloConfigurable(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_INTERPRETER", "openai")
	t.Setenv("OPENAI_API_KEY", "clave-de-openai")
	t.Setenv("OPENAI_MODEL", "gpt-5-mini")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Model != "gpt-5-mini" {
		t.Fatalf("Model = %q", cfg.AI.Model)
	}

	// AI_MODEL es de Gemini y no se cuela en OpenAI.
	t.Setenv("AI_MODEL", "gemini-3.5-flash-lite")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Model != "gpt-5-mini" {
		t.Fatalf("AI_MODEL no debería aplicar a OpenAI: %q", cfg.AI.Model)
	}
}

func TestLoadAIOpenAIModeloPorDefectoEsGPT5Nano(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_INTERPRETER", "openai")
	t.Setenv("OPENAI_API_KEY", "clave-de-openai")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Model != "gpt-5-nano" {
		t.Fatalf("Model = %q, se esperaba gpt-5-nano", cfg.AI.Model)
	}
}

// El proveedor mock no necesita clave: sirve para probar el flujo sin costo.
func TestLoadAIMockNoExigeClave(t *testing.T) {
	t.Setenv("AI_ENABLED", "true")
	t.Setenv("AI_PROVIDER", "mock")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if !cfg.AI.Enabled {
		t.Error("AI debería estar activada")
	}
}

func TestLoadAIRechazaValoresInvalidos(t *testing.T) {
	t.Run("proveedor desconocido", func(t *testing.T) {
		t.Setenv("AI_ENABLED", "true")
		t.Setenv("AI_INTERPRETER", "chatgpt")
		if _, err := Load(); !errors.Is(err, ErrUnknownAIProvider) {
			t.Fatalf("error = %v, se esperaba ErrUnknownAIProvider", err)
		}
	})

	t.Run("timeout inválido", func(t *testing.T) {
		t.Setenv("AI_TIMEOUT", "no-es-una-duracion")
		if _, err := Load(); err == nil {
			t.Fatal("se esperaba error")
		}
	})

	t.Run("timeout de cero", func(t *testing.T) {
		t.Setenv("AI_TIMEOUT", "0s")
		if _, err := Load(); err == nil {
			t.Fatal("se esperaba error")
		}
	})

	t.Run("confianza fuera de rango", func(t *testing.T) {
		t.Setenv("AI_MIN_CONFIDENCE", "1.5")
		if _, err := Load(); err == nil {
			t.Fatal("se esperaba error")
		}
	})
}

// La clave solo es obligatoria cuando Gemini está encendido de verdad.
func TestLoadAIGeminiSinClaveNoImportaSiEstaApagada(t *testing.T) {
	t.Setenv("AI_ENABLED", "false")
	t.Setenv("AI_INTERPRETER", "gemini")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("con la IA apagada no debe exigirse la clave: %v", err)
	}
	if cfg.AI.Enabled {
		t.Error("AI debería estar apagada")
	}
}

func TestLoadAIModeloYLimitePorDefecto(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Model != ai.DefaultModel {
		t.Errorf("Model = %q", cfg.AI.Model)
	}
	if cfg.AI.MaxRequestsPerMinute != 20 {
		t.Errorf("MaxRequestsPerMinute = %d, se esperaba 20", cfg.AI.MaxRequestsPerMinute)
	}
}

func TestLoadAIRechazaLimiteInvalido(t *testing.T) {
	t.Run("no es un número", func(t *testing.T) {
		t.Setenv("AI_MAX_REQUESTS_PER_MINUTE", "muchas")
		if _, err := Load(); err == nil {
			t.Fatal("se esperaba error")
		}
	})

	t.Run("negativo", func(t *testing.T) {
		t.Setenv("AI_MAX_REQUESTS_PER_MINUTE", "-1")
		if _, err := Load(); err == nil {
			t.Fatal("se esperaba error")
		}
	})
}

// El presupuesto de una interpretación cubre los dos intentos y la espera de
// en medio: cinco segundos con una llamada real medida en ~3.3 s.
func TestLoadAITimeoutPorDefectoEsCinco(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Timeout != 5*time.Second {
		t.Fatalf("Timeout = %v, se esperaba 5s", cfg.AI.Timeout)
	}
}

// El modelo por defecto sale de internal/ai, no de una cadena suelta aquí.
func TestLoadAIModeloPorDefectoEsElDelPaqueteAI(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load devolvió error: %v", err)
	}
	if cfg.AI.Model != ai.DefaultModel {
		t.Fatalf("Model = %q, se esperaba %q", cfg.AI.Model, ai.DefaultModel)
	}
	if cfg.AI.Model != "gemini-3.5-flash-lite" {
		t.Fatalf("el default cambió sin actualizar el benchmark: %q", cfg.AI.Model)
	}
}
