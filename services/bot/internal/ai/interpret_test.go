package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParseInterpretationValida(t *testing.T) {
	raw := `{"intent":"price","service_hint":"corte con barba","day_hint":"","confidence":0.94}`

	got, err := ParseInterpretation(raw)
	if err != nil {
		t.Fatalf("ParseInterpretation devolvió error: %v", err)
	}
	if got.Intent != IntentPrice {
		t.Errorf("Intent = %q", got.Intent)
	}
	if got.ServiceHint != "corte con barba" {
		t.Errorf("ServiceHint = %q", got.ServiceHint)
	}
	if got.Confidence != 0.94 {
		t.Errorf("Confidence = %v", got.Confidence)
	}
}

// Los campos que el modelo añada de más no pueden romper el bot.
func TestParseInterpretationIgnoraCamposExtra(t *testing.T) {
	raw := `{"intent":"booking","service_hint":"","day_hint":"","confidence":0.8,
		"reply":"Te agendo ahora mismo","precio":"$999","nota":{"a":1}}`

	got, err := ParseInterpretation(raw)
	if err != nil {
		t.Fatalf("ParseInterpretation devolvió error: %v", err)
	}
	if got.Intent != IntentBooking {
		t.Fatalf("Intent = %q", got.Intent)
	}
}

// Algunos modelos envuelven el JSON en un bloque de código.
func TestParseInterpretationAceptaBloqueDeCodigo(t *testing.T) {
	raw := "```json\n{\"intent\":\"location\",\"service_hint\":\"\",\"day_hint\":\"\",\"confidence\":0.9}\n```"

	got, err := ParseInterpretation(raw)
	if err != nil {
		t.Fatalf("ParseInterpretation devolvió error: %v", err)
	}
	if got.Intent != IntentLocation {
		t.Fatalf("Intent = %q", got.Intent)
	}
}

func TestParseInterpretationRechaza(t *testing.T) {
	cases := []struct{ name, raw string }{
		{"vacío", ""},
		{"no es JSON", "claro, el corte cuesta $150"},
		{"JSON truncado", `{"intent":"price","confidence":`},
		{"intención fuera del enum", `{"intent":"descuento","confidence":0.9}`},
		{"intención inventada", `{"intent":"delete_database","confidence":1}`},
		{"sin confidence", `{"intent":"price"}`},
		{"confidence negativa", `{"intent":"price","confidence":-0.1}`},
		{"confidence mayor que uno", `{"intent":"price","confidence":1.5}`},
		{"confidence como texto", `{"intent":"price","confidence":"alta"}`},
		{"service_hint larguísimo", `{"intent":"price","confidence":0.9,"service_hint":"` +
			strings.Repeat("a", maxHintLen+1) + `"}`},
		{"day_hint con saltos de línea", `{"intent":"hours","confidence":0.9,"day_hint":"lunes\nmartes"}`},
		{"un array en vez de objeto", `[{"intent":"price","confidence":0.9}]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseInterpretation(tc.raw); !errors.Is(err, ErrInvalidInterpretation) {
				t.Fatalf("se esperaba ErrInvalidInterpretation, se obtuvo %v", err)
			}
		})
	}
}

// "unknown" es válido: es como el modelo dice que no está seguro.
func TestParseInterpretationAceptaUnknown(t *testing.T) {
	got, err := ParseInterpretation(`{"intent":"unknown","confidence":0}`)
	if err != nil {
		t.Fatalf("ParseInterpretation devolvió error: %v", err)
	}
	if got.Intent != IntentUnknown {
		t.Fatalf("Intent = %q", got.Intent)
	}
}

// El prompt no puede llevar datos del negocio: precios, horarios y enlaces
// viven en PostgreSQL y el modelo no los necesita para clasificar.
func TestSystemPromptNoLlevaDatosDelNegocio(t *testing.T) {
	prohibido := []string{
		"setmore", "maps.app.goo.gl", "yin barber", "$", "08:00", "17:00",
		"corte de cabello", "america/mexico_city", "1356378820884738",
	}

	prompt := strings.ToLower(SystemPrompt)
	for _, bad := range prohibido {
		if strings.Contains(prompt, bad) {
			t.Errorf("el system prompt contiene %q", bad)
		}
	}
}

func TestMockInterpreter(t *testing.T) {
	m := NewMockInterpreter()

	got, err := m.Interpret(context.Background(), "como cuanto sale arreglarme el pelo?")
	if err != nil {
		t.Fatalf("Interpret devolvió error: %v", err)
	}
	if got.Intent != IntentPrice || got.ServiceHint != "pelo" {
		t.Fatalf("interpretación = %+v", got)
	}

	if got, _ := m.Interpret(context.Background(), "algo sin sentido"); got.Intent != IntentUnknown {
		t.Fatalf("Intent = %q, se esperaba unknown", got.Intent)
	}
}

/*
 * El prompt puede encoger, pero no perder sus tres reglas de seguridad.
 *
 * Cada palabra se paga en cada mensaje, así que acortarlo es deseable; lo que
 * no puede desaparecer es que clasifica sin contestar, que no inventa datos, y
 * qué valores se admiten.
 */
func TestSystemPromptConservaLasReglasDeSeguridad(t *testing.T) {
	prompt := strings.ToLower(SystemPrompt)

	if !strings.Contains(prompt, "no respondes al cliente") {
		t.Error("falta la regla de que no contesta al cliente")
	}
	if !strings.Contains(prompt, "no inventas datos") {
		t.Error("falta la regla de que no inventa datos")
	}
}

// Las intenciones del prompt y las que valida Go son la misma lista.
func TestSystemPromptListaTodasLasIntenciones(t *testing.T) {
	prompt := strings.ToLower(SystemPrompt)

	for intent := range allowedIntents {
		if !strings.Contains(prompt, string(intent)) {
			t.Errorf("el prompt no menciona la intención %q", intent)
		}
	}
}

// Los días admitidos siguen acotados y sin acentos, como los produce tokenize.
func TestSystemPromptAcotaLosDias(t *testing.T) {
	prompt := strings.ToLower(SystemPrompt)

	for _, dia := range []string{
		"hoy", "manana", "lunes", "martes", "miercoles",
		"jueves", "viernes", "sabado", "domingo",
	} {
		if !strings.Contains(prompt, dia) {
			t.Errorf("el prompt no admite el día %q", dia)
		}
	}
	if strings.Contains(prompt, "miércoles") || strings.Contains(prompt, "sábado") {
		t.Error("los días deben ir sin acentos, como los normaliza tokenize")
	}
}

/*
 * El prompt se mantiene corto.
 *
 * No es cosmética: con ~390 tokens de entrada por clasificar una frase de diez
 * palabras, la mayor parte del coste era el prompt. El tope es una alarma para
 * que no vuelva a crecer sin que nadie se dé cuenta.
 */
func TestSystemPromptSigueSiendoCorto(t *testing.T) {
	const maxPalabras = 120

	if palabras := len(strings.Fields(SystemPrompt)); palabras > maxPalabras {
		t.Fatalf("el prompt tiene %d palabras, el tope es %d", palabras, maxPalabras)
	}
}
