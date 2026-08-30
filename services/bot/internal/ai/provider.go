// Package ai abstrae al proveedor de lenguaje del bot.
//
// El bot no sabe qué modelo hay detrás. Hoy solo existe MockProvider; conectar
// OpenAI o Gemini será añadir un tipo que cumpla Provider, sin tocar los
// handlers.
package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrMissingBusinessID protege el aislamiento: no se responde a nadie sin saber
// de qué negocio se está hablando.
var ErrMissingBusinessID = errors.New("ai: la petición no tiene businessId")

// Request es lo que llega desde un canal (hoy solo la ruta de prueba).
type Request struct {
	BusinessID string
	From       string
	Text       string
}

// Response es lo que el bot devolvería al cliente final.
type Response struct {
	Text     string `json:"text"`
	Provider string `json:"provider"`
	// Confidence deja sitio a los modelos reales; el mock siempre responde 1.
	Confidence float64 `json:"confidence"`
}

// Provider genera la respuesta a un mensaje.
type Provider interface {
	Name() string
	Reply(ctx context.Context, req Request) (Response, error)
}

// MockProvider responde con reglas fijas. No hay ninguna API conectada: sirve
// para probar el flujo completo (HTTP → provider → evento) sin costo ni claves.
type MockProvider struct{}

func NewMockProvider() *MockProvider { return &MockProvider{} }

func (p *MockProvider) Name() string { return "mock" }

func (p *MockProvider) Reply(_ context.Context, req Request) (Response, error) {
	if req.BusinessID == "" {
		return Response{}, ErrMissingBusinessID
	}

	return Response{
		Text:       p.answer(req.Text),
		Provider:   p.Name(),
		Confidence: 1,
	}, nil
}

// answer imita la lógica por palabras clave que el frontend ya usa: responde
// solo lo que un negocio habría declarado, y lo dice cuando no sabe.
func (p *MockProvider) answer(text string) string {
	t := strings.ToLower(strings.TrimSpace(text))

	switch {
	case t == "":
		return "No recibí ningún mensaje. ¿En qué puedo ayudarte?"
	case containsAny(t, "precio", "cuesta", "costo", "cuanto", "cuánto"):
		return "Puedo consultar los precios del negocio. (respuesta simulada)"
	case containsAny(t, "horario", "hora", "abren", "cierran"):
		return "Puedo consultar los horarios del negocio. (respuesta simulada)"
	case containsAny(t, "cita", "agendar", "reservar"):
		return "Puedo ayudarte a agendar una cita. (respuesta simulada)"
	case containsAny(t, "hola", "buenas", "buenos días"):
		return "¡Hola! ¿En qué puedo ayudarte? (respuesta simulada)"
	default:
		return fmt.Sprintf("No tengo esa información disponible. (respuesta simulada a %q)", text)
	}
}

func containsAny(text string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}
