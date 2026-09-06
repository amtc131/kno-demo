package main

import (
	"errors"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/config"
)

/*
 * El wiring del intérprete.
 *
 * Elegir proveedor es configuración y nada más: ni conversation, ni el handler,
 * ni BookingService saben cuál hay detrás. Aquí se comprueba justo eso —que la
 * elección ocurre en este punto y produce el intérprete correcto— y que la pila
 * de decoradores es la misma para los dos.
 */
func TestNewInterpreterEligeElProveedor(t *testing.T) {
	cases := []struct {
		nombre   string
		cfg      config.AIConfig
		wantName string
	}{
		{
			nombre:   "gemini",
			cfg:      config.AIConfig{Provider: "gemini", APIKey: "clave", Timeout: time.Second},
			wantName: "gemini",
		},
		{
			nombre:   "openai",
			cfg:      config.AIConfig{Provider: "openai", APIKey: "clave", Timeout: time.Second},
			wantName: "openai",
		},
		{
			nombre:   "mock",
			cfg:      config.AIConfig{Provider: "mock", Timeout: time.Second},
			wantName: "mock",
		},
	}

	for _, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			interpreter, err := newInterpreter(c.cfg)
			if err != nil {
				t.Fatalf("newInterpreter: %v", err)
			}
			if got := interpreter.Name(); got != c.wantName {
				t.Fatalf("Name = %q, se esperaba %q", got, c.wantName)
			}
		})
	}
}

// El modelo elegido llega hasta el log a través de los decoradores.
func TestNewInterpreterConservaElModelo(t *testing.T) {
	cases := map[string]struct {
		cfg  config.AIConfig
		want string
	}{
		"gemini por defecto": {
			config.AIConfig{Provider: "gemini", APIKey: "clave", Timeout: time.Second},
			ai.DefaultModel,
		},
		"openai por defecto": {
			config.AIConfig{Provider: "openai", APIKey: "clave", Timeout: time.Second},
			ai.DefaultOpenAIModel,
		},
		"openai configurado": {
			config.AIConfig{Provider: "openai", APIKey: "clave", Model: "gpt-5-mini", Timeout: time.Second},
			"gpt-5-mini",
		},
	}

	for nombre, c := range cases {
		t.Run(nombre, func(t *testing.T) {
			interpreter, err := newInterpreter(c.cfg)
			if err != nil {
				t.Fatalf("newInterpreter: %v", err)
			}
			if got := ai.ModelOf(interpreter); got != c.want {
				t.Fatalf("ModelOf = %q, se esperaba %q", got, c.want)
			}
		})
	}
}

// Sin credencial no se arranca: es preferible no levantar a fallar en cada
// mensaje del cliente.
func TestNewInterpreterExigeCredencial(t *testing.T) {
	if _, err := newInterpreter(config.AIConfig{
		Provider: "openai", Timeout: time.Second,
	}); !errors.Is(err, ai.ErrMissingOpenAIKey) {
		t.Errorf("openai sin clave: %v", err)
	}

	if _, err := newInterpreter(config.AIConfig{
		Provider: "gemini", Timeout: time.Second,
	}); !errors.Is(err, ai.ErrMissingAPIKey) {
		t.Errorf("gemini sin clave: %v", err)
	}
}

func TestNewInterpreterRechazaProveedorDesconocido(t *testing.T) {
	if _, err := newInterpreter(config.AIConfig{
		Provider: "chatgpt", APIKey: "clave", Timeout: time.Second,
	}); err == nil {
		t.Fatal("un proveedor desconocido no debería construirse")
	}
}
