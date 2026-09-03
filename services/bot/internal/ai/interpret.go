/*
 * Interpretación de mensajes: el modelo entiende, Go decide.
 *
 * Este archivo define lo único que el bot acepta de un LLM: una intención de
 * una lista cerrada y dos pistas de texto acotadas. El modelo nunca escribe la
 * respuesta al cliente, nunca ve el catálogo, los precios, el horario ni los
 * enlaces del negocio, y nada de lo que devuelva llega al cliente sin pasar
 * antes por los datos reales de PostgreSQL.
 *
 * Todo lo que no encaje exactamente en este contrato se degrada a
 * IntentUnknown, que para el bot significa "sigue como si no hubiera IA".
 */
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Intent es la intención reconocida. Lista cerrada: cualquier otro valor que
// devuelva el modelo se convierte en IntentUnknown.
type Intent string

const (
	IntentUnknown  Intent = "unknown"
	IntentGreeting Intent = "greeting"
	IntentServices Intent = "services"
	IntentPrice    Intent = "price"
	IntentBooking  Intent = "booking"
	IntentLocation Intent = "location"
	IntentHours    Intent = "hours"
	IntentOpenNow  Intent = "open_now"
)

// allowedIntents es la validación: lo que no está aquí no existe.
var allowedIntents = map[Intent]bool{
	IntentUnknown:  true,
	IntentGreeting: true,
	IntentServices: true,
	IntentPrice:    true,
	IntentBooking:  true,
	IntentLocation: true,
	IntentHours:    true,
	IntentOpenNow:  true,
}

// maxHintLen acota las pistas. Son palabras sueltas ("corte con barba",
// "sábado"), no texto libre: un valor largo es señal de que el modelo se salió
// del contrato y no se acepta.
const maxHintLen = 64

/*
 * Interpretation es lo que el bot acepta del modelo.
 *
 * ServiceHint y DayHint son *pistas*, no datos: Go las resuelve contra el
 * catálogo y el horario reales. Si no encajan con nada, no se inventa nada.
 */
type Interpretation struct {
	Intent      Intent
	ServiceHint string
	DayHint     string
	Confidence  float64

	// Usage es el consumo declarado por el proveedor, si lo informa. Solo sirve
	// para medir: no interviene en ninguna decisión.
	Usage Usage

	// Attempts son los intentos que costó obtenerla. Solo para el log.
	Attempts int
}

// Usage son los tokens consumidos por una clasificación.
type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

// Interpreter traduce el mensaje de un cliente en una intención. Es la única
// costura por la que entra un modelo de lenguaje al flujo de respuesta.
type Interpreter interface {
	Name() string
	Interpret(ctx context.Context, text string) (Interpretation, error)
}

// ErrInvalidInterpretation lo devuelve el parseo cuando la salida del modelo no
// cumple el contrato. Quien llama debe degradarse, nunca propagar el error al
// cliente.
var ErrInvalidInterpretation = errors.New("ai: interpretación inválida")

/*
 * SystemPrompt es la instrucción del clasificador.
 *
 * Escueto a propósito: cada palabra se paga en tokens de entrada en cada
 * mensaje, y lo que el esquema ya garantiza (formato, enum, campos
 * obligatorios) no hace falta repetirlo aquí.
 *
 * Lo que no se puede quitar son las tres reglas de seguridad: que clasifica y
 * no contesta, que no inventa datos del negocio, y qué valores se admiten. No
 * lleva catálogo, precios, horarios ni enlaces: eso vive en PostgreSQL.
 */
const SystemPrompt = `Clasificas mensajes de clientes de un negocio local.
No respondes al cliente. No inventas datos: ni precios, ni horarios, ni ubicación.

intent:
greeting: saluda.
services: qué ofrecen, o nombra servicios sin pedir cita.
price: cuánto cuesta algo.
booking: pide cita, agendar o reservar. Nombrar un servicio no es booking.
location: dónde están o cómo llegar.
hours: horario, qué días o a qué hora abren o cierran.
open_now: si están abiertos ahora.
unknown: otra cosa, o si dudas.

service_hint: el servicio que nombró el cliente, o "".
day_hint: hoy, manana, lunes, martes, miercoles, jueves, viernes, sabado, domingo, o "".
confidence: de 0 a 1.`

/*
 * ParseInterpretation valida la salida cruda del modelo.
 *
 * Es la frontera de confianza: a partir de aquí el bot solo maneja una
 * Interpretation validada. Los campos que el modelo añada de más se ignoran
 * (encoding/json los descarta), y cualquier incumplimiento del contrato es un
 * error, no un valor por defecto silencioso.
 */
func ParseInterpretation(raw string) (Interpretation, error) {
	payload := strings.TrimSpace(raw)
	if payload == "" {
		return Interpretation{}, fmt.Errorf("%w: respuesta vacía", ErrInvalidInterpretation)
	}

	// Algunos modelos envuelven el JSON en un bloque de código aunque se les
	// pida lo contrario. Se acepta el envoltorio, no el contenido: lo de dentro
	// se valida igual.
	payload = stripCodeFence(payload)

	var decoded struct {
		Intent      string   `json:"intent"`
		ServiceHint string   `json:"service_hint"`
		DayHint     string   `json:"day_hint"`
		Confidence  *float64 `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		return Interpretation{}, fmt.Errorf("%w: JSON ilegible", ErrInvalidInterpretation)
	}

	intent := Intent(strings.ToLower(strings.TrimSpace(decoded.Intent)))
	if !allowedIntents[intent] {
		return Interpretation{}, fmt.Errorf("%w: intención %q fuera del enum",
			ErrInvalidInterpretation, decoded.Intent)
	}

	if decoded.Confidence == nil {
		return Interpretation{}, fmt.Errorf("%w: falta confidence", ErrInvalidInterpretation)
	}
	confidence := *decoded.Confidence
	if confidence < 0 || confidence > 1 {
		return Interpretation{}, fmt.Errorf("%w: confidence fuera de [0,1]", ErrInvalidInterpretation)
	}

	serviceHint, err := cleanHint(decoded.ServiceHint)
	if err != nil {
		return Interpretation{}, fmt.Errorf("%w: service_hint: %s", ErrInvalidInterpretation, err)
	}
	dayHint, err := cleanHint(decoded.DayHint)
	if err != nil {
		return Interpretation{}, fmt.Errorf("%w: day_hint: %s", ErrInvalidInterpretation, err)
	}

	return Interpretation{
		Intent:      intent,
		ServiceHint: serviceHint,
		DayHint:     dayHint,
		Confidence:  confidence,
	}, nil
}

// cleanHint acota una pista: sin saltos de línea y con longitud limitada.
func cleanHint(raw string) (string, error) {
	hint := strings.TrimSpace(raw)
	if hint == "" {
		return "", nil
	}
	if utf8.RuneCountInString(hint) > maxHintLen {
		return "", fmt.Errorf("más de %d caracteres", maxHintLen)
	}
	if strings.ContainsAny(hint, "\n\r") {
		return "", errors.New("contiene saltos de línea")
	}
	return hint, nil
}

func stripCodeFence(payload string) string {
	if !strings.HasPrefix(payload, "```") {
		return payload
	}

	if _, rest, ok := strings.Cut(payload, "\n"); ok {
		payload = rest
	}
	if idx := strings.LastIndex(payload, "```"); idx >= 0 {
		payload = payload[:idx]
	}
	return strings.TrimSpace(payload)
}

/*
 * MockInterpreter clasifica con reglas fijas, sin llamar a ninguna API.
 *
 * Sirve para desarrollo y para los tests del handler: permite ejercitar el
 * camino de IA completo sin clave, sin red y sin costo.
 */
type MockInterpreter struct{}

func NewMockInterpreter() *MockInterpreter { return &MockInterpreter{} }

func (m *MockInterpreter) Name() string { return "mock" }

func (m *MockInterpreter) Interpret(_ context.Context, text string) (Interpretation, error) {
	t := strings.ToLower(strings.TrimSpace(text))

	switch {
	case containsAny(t, "pelo", "cortarme", "arreglarme"):
		return Interpretation{Intent: IntentPrice, ServiceHint: "pelo", Confidence: 0.9}, nil
	case containsAny(t, "manejan", "fresh", "ofrecen"):
		return Interpretation{Intent: IntentServices, Confidence: 0.85}, nil
	case containsAny(t, "llego", "llegar"):
		return Interpretation{Intent: IntentLocation, Confidence: 0.9}, nil
	default:
		return Interpretation{Intent: IntentUnknown, Confidence: 0}, nil
	}
}
