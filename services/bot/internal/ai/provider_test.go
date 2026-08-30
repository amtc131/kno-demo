package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMockProviderExigeBusinessID(t *testing.T) {
	_, err := NewMockProvider().Reply(context.Background(), Request{Text: "hola"})
	if !errors.Is(err, ErrMissingBusinessID) {
		t.Fatalf("se esperaba ErrMissingBusinessID, se obtuvo %v", err)
	}
}

func TestMockProviderRespondePorIntencion(t *testing.T) {
	p := NewMockProvider()

	cases := map[string]string{
		"¿cuánto cuesta un corte?": "precios",
		"¿a qué hora abren?":       "horarios",
		"quiero una cita":          "agendar",
	}

	for question, expected := range cases {
		res, err := p.Reply(context.Background(), Request{BusinessID: "yin-barber", Text: question})
		if err != nil {
			t.Fatalf("Reply(%q) devolvió error: %v", question, err)
		}
		if !strings.Contains(res.Text, expected) {
			t.Errorf("Reply(%q) = %q, se esperaba que mencionara %q", question, res.Text, expected)
		}
		if res.Provider != "mock" {
			t.Errorf("Provider = %q", res.Provider)
		}
	}
}

func TestMockProviderNoInventaCuandoNoSabe(t *testing.T) {
	res, err := NewMockProvider().Reply(context.Background(), Request{
		BusinessID: "yin-barber",
		Text:       "¿venden refacciones de motocicleta?",
	})
	if err != nil {
		t.Fatalf("Reply devolvió error: %v", err)
	}
	if !strings.Contains(res.Text, "No tengo esa información") {
		t.Errorf("respuesta inesperada: %q", res.Text)
	}
}

// El bot depende de la interfaz, no del mock: si MockProvider dejara de
// cumplirla, esto no compila.
var _ Provider = (*MockProvider)(nil)
