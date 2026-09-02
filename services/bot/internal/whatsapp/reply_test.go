package whatsapp

import (
	"strings"
	"testing"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

// yinBarber es el catálogo real que hay hoy en PostgreSQL para el negocio
// piloto. Ningún nombre ni precio está escrito dentro de Reply.
func yinBarber() []business.Service {
	return []business.Service{
		{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, Duration: "30 min"},
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, Duration: "45 min"},
		{ID: "corte-barba", Name: "Servicio de barba y corte", PriceCents: 18000, Duration: "1 h"},
	}
}

func reply(text string, services []business.Service) string {
	return Reply(ReplyContext{
		Business: business.Business{ID: "yin-barber", Slug: "yin-barber", Name: "Yin Barber"},
		Services: services,
		Text:     text,
	})
}

func TestReplyPingSigueRespondiendoPong(t *testing.T) {
	cases := []string{"ping", "PING", "  Ping  "}

	for _, text := range cases {
		if got := reply(text, yinBarber()); got != pongReply {
			t.Errorf("Reply(%q) = %q, se esperaba %q", text, got, pongReply)
		}
	}
}

func TestReplyListaElCatalogo(t *testing.T) {
	services := yinBarber()

	cases := []string{
		"servicios",
		"qué servicios tienen",
		"que servicios tienen",
		"precios",
		"¿Cuáles son sus precios?",
	}

	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			got := reply(text, services)

			if !strings.HasPrefix(got, catalogHeader) {
				t.Fatalf("Reply(%q) no empieza por el encabezado del catálogo: %q", text, got)
			}
			for _, s := range services {
				if !strings.Contains(got, s.Name) {
					t.Errorf("falta el servicio %q en la respuesta", s.Name)
				}
				if !strings.Contains(got, s.Duration) {
					t.Errorf("falta la duración de %q", s.Name)
				}
			}
			for _, want := range []string{"$100", "$120", "$180"} {
				if !strings.Contains(got, want) {
					t.Errorf("falta el precio %s en la respuesta", want)
				}
			}
		})
	}
}

func TestReplyServicioConcreto(t *testing.T) {
	services := yinBarber()

	cases := []struct{ name, text, want string }{
		{"corte moderno", "corte moderno", "Corte moderno"},
		{"barba y corte", "barba y corte", "Servicio de barba y corte"},
		{"corte con barba", "corte con barba", "Servicio de barba y corte"},
		{"precio del corte moderno", "precio del corte moderno", "Corte moderno"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reply(tc.text, services)

			if !strings.HasPrefix(got, tc.want+" cuesta ") {
				t.Fatalf("Reply(%q) = %q, se esperaba la ficha de %q", tc.text, got, tc.want)
			}
			// Solo el servicio preguntado: no se cuela el resto del catálogo.
			for _, s := range services {
				if s.Name != tc.want && strings.Contains(got, s.Name) {
					t.Errorf("la respuesta menciona además %q: %q", s.Name, got)
				}
			}
		})
	}
}

func TestReplyServicioConcretoLlevaPrecioYDuracion(t *testing.T) {
	got := reply("corte moderno", yinBarber())

	want := "Corte moderno cuesta $120 y dura 45 min."
	if got != want {
		t.Fatalf("Reply = %q, se esperaba %q", got, want)
	}
}

/*
 * "corte" encaja con los tres servicios y no hay forma honesta de adivinar
 * cuál quiso decir el cliente: se muestran todos los que coinciden.
 */
func TestReplyCorteGenericoMuestraLasOpciones(t *testing.T) {
	services := yinBarber()

	for _, text := range []string{"cuánto cuesta el corte", "cuanto cuesta el corte", "precio del corte"} {
		t.Run(text, func(t *testing.T) {
			got := reply(text, services)

			if !strings.HasPrefix(got, matchesHeader) {
				t.Fatalf("Reply(%q) = %q, se esperaba la lista de coincidencias", text, got)
			}
			for _, s := range services {
				if !strings.Contains(got, s.Name) {
					t.Errorf("falta la opción %q", s.Name)
				}
			}
		})
	}
}

func TestReplySinServiciosNoInventaCatalogo(t *testing.T) {
	for _, text := range []string{"servicios", "precios", "qué servicios tienen", "cuánto cuesta"} {
		t.Run(text, func(t *testing.T) {
			if got := reply(text, nil); got != noCatalogReply {
				t.Fatalf("Reply(%q) = %q, se esperaba la respuesta segura", text, got)
			}
		})
	}
}

/*
 * Sin catálogo, un nombre de servicio suelto no se distingue de cualquier otro
 * texto: no hay contra qué compararlo. Cae en el saludo, que es la respuesta
 * segura para lo que no se entiende.
 */
func TestReplySinServiciosYSinPalabrasDeCatalogo(t *testing.T) {
	if got := reply("corte moderno", nil); got != defaultReply {
		t.Fatalf("Reply = %q, se esperaba el saludo por defecto", got)
	}
}

// Lo que no se reconoce sigue recibiendo el saludo de siempre: esta versión no
// improvisa respuestas.
func TestReplyMensajeNoReconocido(t *testing.T) {
	for _, text := range []string{"hola", "buenos días", "gracias", ""} {
		if got := reply(text, yinBarber()); got != defaultReply {
			t.Errorf("Reply(%q) = %q, se esperaba el saludo por defecto", text, got)
		}
	}
}

/*
 * Aislamiento: Reply solo puede hablar del catálogo que recibe.
 *
 * Si el handler entrega los servicios de otro negocio, Reply los usará —por eso
 * la frontera está en quien los carga por business_id—, pero nunca puede añadir
 * nada que no venga en el contexto.
 */
func TestReplySoloUsaLosServiciosRecibidos(t *testing.T) {
	otroNegocio := []business.Service{
		{ID: "tinte", Name: "Tinte de color", PriceCents: 45000, Duration: "2 h"},
	}

	got := reply("servicios", otroNegocio)

	if !strings.Contains(got, "Tinte de color") || !strings.Contains(got, "$450") {
		t.Fatalf("no se listó el catálogo recibido: %q", got)
	}
	for _, s := range yinBarber() {
		if strings.Contains(got, s.Name) {
			t.Fatalf("la respuesta filtró el servicio %q de otro negocio", s.Name)
		}
	}
}

func TestFormatPrice(t *testing.T) {
	cases := []struct {
		name  string
		cents int
		want  string
	}{
		{"pesos exactos", 10000, "$100"},
		{"otro precio entero", 12000, "$120"},
		{"con centavos", 10550, "$105.50"},
		{"centavos de una cifra", 10005, "$100.05"},
		{"menos de un peso", 50, "$0.50"},
		{"cero", 0, "$0"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatPrice(tc.cents); got != tc.want {
				t.Fatalf("FormatPrice(%d) = %q, se esperaba %q", tc.cents, got, tc.want)
			}
		})
	}
}
