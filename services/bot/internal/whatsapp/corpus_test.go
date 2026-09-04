package whatsapp

import (
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Corpus de regresión del piloto.
 *
 * Frases reales del tipo que escribe un cliente de Yin Barber. Fija dos cosas
 * que no pueden romperse sin que nos enteremos: qué camino toma cada frase
 * —matcher o IA— y que la respuesta sale de los datos reales.
 *
 * Sin llamadas a Gemini: las frases ambiguas usan un intérprete falso con una
 * interpretación fija, que es lo que el modelo devolvería.
 */

// corpusHours es el horario real de Yin Barber: L-V de 8 a 5, fin de semana
// cerrado.
func corpusHours() []business.DayHours {
	return []business.DayHours{
		{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Tuesday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Wednesday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Thursday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Friday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Saturday, Closed: true},
		{Weekday: time.Sunday, Closed: true},
	}
}

// corpusContext reproduce lo que el handler carga de PostgreSQL para el negocio
// piloto, con un lunes a las 10:00 como "ahora".
func corpusContext(t *testing.T, text string) ReplyContext {
	t.Helper()

	return ReplyContext{
		Business: business.Business{
			ID: "yin-barber", Slug: "yin-barber", Name: "Yin Barber",
			BookingURL: "https://ejemplo.test/reservas",
			MapsURL:    "https://ejemplo.test/mapa",
			Timezone:   testTimezone,
		},
		Services: yinBarber(),
		Hours:    corpusHours(),
		Now:      mondayAt(t, 10, 0),
		Text:     text,
	}
}

/*
 * Qué frases resuelve el matcher, y con qué.
 *
 * Cada una que se mueva de aquí a la IA es coste y latencia que antes no había,
 * así que el reparto es parte del contrato.
 */
func TestCorpusPilotoMatcher(t *testing.T) {
	cases := []struct {
		texto  string
		espera string
	}{
		{"cuanto sale corte y barba", "Servicio de barba y corte cuesta $180 y dura 1 h."},
		{"quiero reservar mañana", bookingHeader + "\nhttps://ejemplo.test/reservas"},
		{"siguen abiertos ahora", "Sí, estamos abiertos ahora 💈 Cerramos a las 5:00 PM."},
		{"como llegar", locationHeader + "\nhttps://ejemplo.test/mapa"},
		{"mañana como a las 4 todavía alcanzo", "Mañana abrimos de 8:00 AM a 5:00 PM."},
	}

	for _, tc := range cases {
		t.Run(tc.texto, func(t *testing.T) {
			rc := corpusContext(t, tc.texto)

			answer, _, ok := fastReply(rc)
			if !ok {
				t.Fatalf("el matcher debía resolver %q sin IA", tc.texto)
			}
			if !strings.HasPrefix(answer, tc.espera) {
				t.Fatalf("respuesta = %q, se esperaba que empezara por %q", answer, tc.espera)
			}
		})
	}
}

/*
 * Qué frases necesitan al modelo.
 *
 * El matcher se declara incapaz y la interpretación entra por las mismas
 * funciones determinísticas: la respuesta sigue saliendo del catálogo real.
 */
func TestCorpusPilotoIA(t *testing.T) {
	cases := []struct {
		texto     string
		intent    string
		hint      string
		contiene  string
		noContine string
	}{
		{
			texto:  "ando buscando algo para el pelo",
			intent: "price", hint: "pelo",
			contiene: catalogHeader, // "pelo" no encaja con ningún servicio
		},
		{
			texto:    "que me recomiendas para verme mas fresh",
			intent:   "services",
			contiene: "Corte de cabello básico",
		},
		{
			// Hueco conocido del matcher: "opciones" no está en su vocabulario,
			// así que una pregunta de catálogo de lo más común acaba en la IA.
			// Documentado como deuda; no bloquea el piloto.
			texto:    "que opciones tienen",
			intent:   "services",
			contiene: catalogHeader,
		},
	}

	for _, tc := range cases {
		t.Run(tc.texto, func(t *testing.T) {
			rc := corpusContext(t, tc.texto)

			// El matcher no lo entiende: por eso interviene el modelo.
			if _, _, ok := fastReply(rc); ok {
				t.Fatalf("el matcher no debería resolver %q", tc.texto)
			}

			answer, ok := ReplyFor(rc, interpretacion(tc.intent, tc.hint))
			if !ok {
				t.Fatalf("la interpretación debía resolverse")
			}
			if !strings.Contains(answer, tc.contiene) {
				t.Fatalf("respuesta = %q, se esperaba que contuviera %q", answer, tc.contiene)
			}

			// Nada de lo que sugiera el modelo llega tal cual al cliente.
			for _, bad := range []string{"pelo", "fresh", "recomiendo"} {
				if strings.Contains(strings.ToLower(answer), bad) {
					t.Errorf("la respuesta repitió %q del modelo: %s", bad, answer)
				}
			}
		})
	}
}

// El corpus completo nunca produce una respuesta vacía ni un enlace inventado.
func TestCorpusPilotoNuncaInventa(t *testing.T) {
	frases := []string{
		"cuanto sale corte y barba", "quiero reservar mañana", "siguen abiertos ahora",
		"como llegar", "ando buscando algo para el pelo",
		"que me recomiendas para verme mas fresh",
		"mañana como a las 4 todavía alcanzo", "que opciones tienen",
	}

	for _, texto := range frases {
		t.Run(texto, func(t *testing.T) {
			answer := Reply(corpusContext(t, texto))

			if strings.TrimSpace(answer) == "" {
				t.Fatal("respuesta vacía")
			}
			// Los únicos enlaces posibles son los del negocio.
			for _, linea := range strings.Split(answer, "\n") {
				if !strings.Contains(linea, "http") {
					continue
				}
				if !strings.Contains(linea, "ejemplo.test/reservas") &&
					!strings.Contains(linea, "ejemplo.test/mapa") {
					t.Fatalf("enlace que no es del negocio: %q", linea)
				}
			}
		})
	}
}

// interpretacion arma lo que devolvería el modelo, ya validado.
func interpretacion(intent, hint string) ai.Interpretation {
	return ai.Interpretation{
		Intent:      ai.Intent(intent),
		ServiceHint: hint,
		Confidence:  0.9,
		Attempts:    1,
	}
}
