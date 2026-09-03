package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
)

// respuesta arma un cuerpo de Gemini con el texto indicado.
func respuesta(text, finishReason string) string {
	return `{"candidates":[{"content":{"parts":[{"text":` + quote(text) +
		`}]},"finishReason":"` + finishReason + `"}],` +
		`"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":20,"totalTokenCount":120}}`
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// probeContra levanta un servidor, corre el probe y devuelve lo que imprimió.
func probeContra(t *testing.T, timeout time.Duration, handler http.HandlerFunc) string {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	interpreter, err := ai.NewGeminiInterpreter(ai.GeminiConfig{
		APIKey: "AIzaSyFAKEKEYFAKEKEYFAKEKEYFAKEKEY1234", Timeout: timeout, BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewGeminiInterpreter: %v", err)
	}

	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	runProbe(interpreter, "quiero quedar fresh, qué manejan?", timeout)

	w.Close()
	os.Stdout = original

	salida, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("leyendo la salida: %v", err)
	}
	return string(salida)
}

/*
 * Las exigencias suben con lo que se envía.
 *
 * Es el fallo que tenía el probe: pedirle JSON a una capa que no lo pidió.
 */
func TestCapasExigenSegunLoQueEnvian(t *testing.T) {
	for _, c := range capas() {
		t.Run(c.nombre, func(t *testing.T) {
			switch {
			case strings.HasPrefix(c.nombre, "A"), strings.HasPrefix(c.nombre, "B"),
				strings.HasPrefix(c.nombre, "C"), strings.HasPrefix(c.nombre, "D"):
				if c.requiereJSON || c.requiereInterpretation {
					t.Errorf("%s no debe exigir JSON ni Interpretation", c.nombre)
				}
			case strings.HasPrefix(c.nombre, "E"), strings.HasPrefix(c.nombre, "F"):
				if !c.requiereJSON || !c.requiereInterpretation {
					t.Errorf("%s debe exigir JSON e Interpretation", c.nombre)
				}
			default:
				t.Fatalf("capa inesperada: %s", c.nombre)
			}
		})
	}

	// La capa D pide JSON por mime type aunque no lo exija como requisito.
	for _, c := range capas() {
		if strings.HasPrefix(c.nombre, "D") && !c.features.JSONMimeType {
			t.Error("la capa D debe enviar responseMimeType")
		}
		if strings.HasPrefix(c.nombre, "E") && !c.features.ResponseSchema {
			t.Error("la capa E debe enviar responseSchema")
		}
		if strings.HasPrefix(c.nombre, "F") && c.features.ThinkingLevel == "" {
			t.Error("la capa F debe enviar thinkingLevel")
		}
	}
}

func TestIncumple(t *testing.T) {
	libre := capa{nombre: "A"}
	estricta := capa{nombre: "E", requiereJSON: true, requiereInterpretation: true}

	cases := []struct {
		name                string
		c                   capa
		textReceived        bool
		jsonValid           string
		interpretationValid string
		quiereMotivo        bool
	}{
		{"A con texto libre cumple", libre, true, "n/a", "n/a", false},
		{"A sin texto no cumple", libre, false, "n/a", "n/a", true},
		{"E con interpretación válida cumple", estricta, true, "true", "true", false},
		{"E sin JSON no cumple", estricta, true, "false", "false", true},
		{"E con JSON que no es del contrato no cumple", estricta, true, "true", "false", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			motivo := incumple(tc.c, tc.textReceived, tc.jsonValid, tc.interpretationValid)
			if (motivo != "") != tc.quiereMotivo {
				t.Fatalf("motivo = %q, se esperaba incumplimiento=%v", motivo, tc.quiereMotivo)
			}
		})
	}
}

/*
 * Texto libre con 200 en las capas sin contrato es un éxito.
 *
 * Es el caso real que el probe anterior marcaba como "JSON ilegible": la API
 * respondía perfectamente y el diagnóstico decía que fallaba.
 */
func TestProbeAceptaTextoLibreEnLasCapasSinContrato(t *testing.T) {
	const libre = "¡Claro! Con gusto te cuento sobre nuestros servicios de barbería."

	salida := probeContra(t, 2*time.Second, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, respuesta(libre, "STOP"))
	})

	for _, capa := range []string{"A contents", "B + systemInstruction", "C + temperature"} {
		linea := lineaDe(t, salida, capa)
		if !strings.Contains(linea, "transport=ok") {
			t.Errorf("%s: se esperaba transport=ok, línea: %s", capa, linea)
		}
		if !strings.Contains(linea, "text_received=true") {
			t.Errorf("%s: se esperaba text_received=true, línea: %s", capa, linea)
		}
	}

	// A/B/C no evalúan JSON: no era lo que pedían.
	if !strings.Contains(lineaDe(t, salida, "A contents"), "json_valid=n/a") {
		t.Error("la capa A no debe evaluar JSON")
	}

	// Con texto libre, la primera capa que sí exige contrato es donde para.
	if !strings.Contains(salida, "se detiene en: E + responseSchema") {
		t.Errorf("se esperaba parar en E, salida:\n%s", salida)
	}

	// El texto generado no se imprime nunca.
	if strings.Contains(salida, libre) || strings.Contains(salida, "barbería") {
		t.Fatalf("el probe imprimió el texto del modelo:\n%s", salida)
	}
}

// Con una respuesta que sí cumple el contrato, todas las capas pasan.
func TestProbeConRespuestaValidaPasaTodasLasCapas(t *testing.T) {
	const valido = `{"intent":"services","service_hint":"","day_hint":"","confidence":0.9}`

	salida := probeContra(t, 2*time.Second, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, respuesta(valido, "STOP"))
	})

	if !strings.Contains(salida, "todas las capas cumplen") {
		t.Fatalf("se esperaba que pasaran todas, salida:\n%s", salida)
	}
	if !strings.Contains(lineaDe(t, salida, "E + responseSchema"), "interpretation_valid=true") {
		t.Error("la capa E debía validar la interpretación")
	}
	if !strings.Contains(lineaDe(t, salida, "D + responseMimeType"), "json_valid=true") {
		t.Error("la capa D debía informar del JSON")
	}
	// El JSON del modelo tampoco se vuelca.
	if strings.Contains(salida, "service_hint") {
		t.Fatalf("el probe imprimió la respuesta cruda:\n%s", salida)
	}
}

// La capa D informa del JSON pero no exige el contrato completo.
func TestProbeCapaDNoExigeContrato(t *testing.T) {
	// JSON válido que no es una Interpretation.
	const otroJSON = `{"respuesta":"cortes y barba"}`

	salida := probeContra(t, 2*time.Second, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, respuesta(otroJSON, "STOP"))
	})

	linea := lineaDe(t, salida, "D + responseMimeType")
	if !strings.Contains(linea, "json_valid=true") {
		t.Errorf("la capa D debía reportar json_valid=true: %s", linea)
	}
	if !strings.Contains(salida, "se detiene en: E + responseSchema") {
		t.Errorf("debía parar en E, no antes:\n%s", salida)
	}
}

func TestProbeErrorDelProveedor(t *testing.T) {
	const clave = "AIzaSyD3sT0nlyF4k3K3yF0rT3st1ng1234567"

	salida := probeContra(t, 2*time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error":{"message":"model not found for key `+clave+`"}}`)
	})

	if !strings.Contains(salida, "transport=error") || !strings.Contains(salida, "status=404") {
		t.Fatalf("se esperaba el error del proveedor con su código:\n%s", salida)
	}
	if !strings.Contains(salida, "model not found") {
		t.Errorf("el mensaje útil debía conservarse:\n%s", salida)
	}
	if strings.Contains(salida, clave) {
		t.Fatalf("el probe filtró la credencial:\n%s", salida)
	}
	if !strings.Contains(salida, "se detiene en: A contents") {
		t.Errorf("debía detenerse en la primera capa:\n%s", salida)
	}
}

func TestProbeTimeout(t *testing.T) {
	salida := probeContra(t, 40*time.Millisecond, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(400 * time.Millisecond)
		io.WriteString(w, respuesta("tarde", "STOP"))
	})

	if !strings.Contains(salida, "error=timeout") {
		t.Fatalf("se esperaba un timeout:\n%s", salida)
	}
	if !strings.Contains(salida, "timeout_source=context") {
		t.Errorf("debía identificar el origen del corte:\n%s", salida)
	}
	if !strings.Contains(salida, "se detiene en: A contents") {
		t.Errorf("debía detenerse en la capa que cortó:\n%s", salida)
	}
}

func TestTimeoutSource(t *testing.T) {
	timeout := 3 * time.Second

	cases := []struct {
		name    string
		latency time.Duration
		want    string
	}{
		{"cortó el contexto", 3 * time.Second, "context"},
		{"cortó el cliente", 5 * time.Second, "http_client"},
		{"ninguno de los dos", 30 * time.Second, "unknown"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := timeoutSource(tc.latency, timeout); got != tc.want {
				t.Fatalf("timeoutSource(%v) = %q, se esperaba %q", tc.latency, got, tc.want)
			}
		})
	}
}

// lineaDe devuelve la línea de salida de una capa concreta.
func lineaDe(t *testing.T, salida, capa string) string {
	t.Helper()

	for _, linea := range strings.Split(salida, "\n") {
		if strings.HasPrefix(strings.TrimSpace(linea), capa) {
			return linea
		}
	}
	t.Fatalf("no se encontró la línea de %q en:\n%s", capa, salida)
	return ""
}
