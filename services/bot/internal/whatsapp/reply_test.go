package whatsapp

import (
	"strings"
	"testing"
	"time"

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

// yinBarberHours es el horario real: lunes a viernes de 8 a 5, fin de semana
// cerrado. Deliberadamente desordenado para comprobar que Reply lo ordena.
func yinBarberHours() []business.DayHours {
	return []business.DayHours{
		{Weekday: time.Saturday, Closed: true},
		{Weekday: time.Wednesday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Sunday, Closed: true},
		{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Friday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Tuesday, OpensMinutes: 480, ClosesMinutes: 1020},
		{Weekday: time.Thursday, OpensMinutes: 480, ClosesMinutes: 1020},
	}
}

func testBusiness() business.Business {
	return business.Business{
		ID: "yin-barber", Slug: "yin-barber", Name: "Yin Barber",
		BookingURL: "https://ejemplo.test/reservas",
		MapsURL:    "https://ejemplo.test/mapa",
	}
}

func reply(text string, services []business.Service) string {
	return Reply(ReplyContext{
		Business: testBusiness(),
		Services: services,
		Hours:    yinBarberHours(),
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

// --- Reservas -------------------------------------------------------------

func TestReplyReservaDevuelveElEnlaceDelNegocio(t *testing.T) {
	cases := []string{
		"quiero una cita", "agendar", "reservar", "hacer una cita",
		"sacar cita", "cita", "reservación", "quiero apartar un turno",
	}

	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			got := reply(text, yinBarber())

			if !strings.HasPrefix(got, bookingHeader) {
				t.Fatalf("Reply(%q) = %q, se esperaba la respuesta de reserva", text, got)
			}
			if !strings.Contains(got, testBusiness().BookingURL) {
				t.Fatalf("no aparece el enlace del negocio: %q", got)
			}
		})
	}
}

// El enlace sale del Business recibido, no de una constante: otro negocio
// devuelve el suyo.
func TestReplyReservaUsaElEnlaceRecibido(t *testing.T) {
	const otroEnlace = "https://otro-negocio.test/agenda"

	got := Reply(ReplyContext{
		Business: business.Business{ID: "otro", BookingURL: otroEnlace},
		Text:     "quiero una cita",
	})

	if !strings.Contains(got, otroEnlace) {
		t.Fatalf("Reply = %q, se esperaba el enlace %q", got, otroEnlace)
	}
}

func TestReplyReservaSinEnlaceNoInventaURL(t *testing.T) {
	got := Reply(ReplyContext{
		Business: business.Business{ID: "yin-barber"},
		Services: yinBarber(),
		Hours:    yinBarberHours(),
		Text:     "quiero una cita",
	})

	if got != noBookingReply {
		t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
	}
	if strings.Contains(got, "http") {
		t.Fatal("no debe aparecer ninguna URL cuando el negocio no la tiene")
	}
}

/*
 * Prioridad: quien pide cita quiere el enlace, no el precio.
 *
 * "agendar un corte" contiene un servicio reconocible, pero la intención de
 * reservar gana. Es la colisión más probable entre intenciones.
 */
func TestReplyReservaTienePrioridadSobreServicios(t *testing.T) {
	cases := []string{
		"quiero agendar un corte",
		"agendar un corte moderno",
		"cita para corte y barba",
	}

	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			got := reply(text, yinBarber())

			if !strings.HasPrefix(got, bookingHeader) {
				t.Fatalf("Reply(%q) = %q, se esperaba la reserva", text, got)
			}
			if strings.Contains(got, "cuesta") || strings.Contains(got, catalogHeader) {
				t.Fatalf("se coló la respuesta de precios: %q", got)
			}
		})
	}
}

// --- Ubicación ------------------------------------------------------------

func TestReplyUbicacionDevuelveElMapa(t *testing.T) {
	cases := []string{
		"ubicación", "ubicacion", "dónde están", "donde estan",
		"cómo llegar", "como llegar", "dirección", "direccion",
	}

	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			got := reply(text, yinBarber())

			if !strings.HasPrefix(got, locationHeader) {
				t.Fatalf("Reply(%q) = %q, se esperaba la ubicación", text, got)
			}
			if !strings.Contains(got, testBusiness().MapsURL) {
				t.Fatalf("no aparece el enlace de mapas: %q", got)
			}
		})
	}
}

func TestReplyUbicacionSinMapaNoInventaDireccion(t *testing.T) {
	got := Reply(ReplyContext{
		Business: business.Business{ID: "yin-barber", BookingURL: "https://ejemplo.test/reservas"},
		Text:     "cómo llegar",
	})

	if got != noMapsReply {
		t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
	}
	if strings.Contains(got, "http") {
		t.Fatal("no debe aparecer ninguna URL cuando el negocio no la tiene")
	}
}

// --- Horario --------------------------------------------------------------

var diasDeLaSemana = []string{
	"Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo",
}

func TestReplyHorarioDevuelveLaSemanaCompleta(t *testing.T) {
	cases := []string{
		"horario", "horarios", "a qué hora abren", "a que hora abren",
		"a qué hora cierran", "cuando abren", "qué días abren",
	}

	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			got := reply(text, yinBarber())

			if !strings.HasPrefix(got, hoursHeader) {
				t.Fatalf("Reply(%q) = %q, se esperaba el horario", text, got)
			}
			for _, d := range diasDeLaSemana {
				if !strings.Contains(got, d+":") {
					t.Errorf("falta el día %q en la respuesta", d)
				}
			}
		})
	}
}

// Se lee de lunes a domingo aunque el repositorio los entregue desordenados.
func TestReplyHorarioSeOrdenaDeLunesADomingo(t *testing.T) {
	got := reply("horario", yinBarber())

	pos := -1
	for _, d := range diasDeLaSemana {
		i := strings.Index(got, d+":")
		if i <= pos {
			t.Fatalf("el día %q aparece fuera de orden en: %s", d, got)
		}
		pos = i
	}
}

func TestReplyHorarioMuestraCerradoYHoras(t *testing.T) {
	got := reply("horarios", yinBarber())

	want := []string{
		"Lunes: 8:00 AM – 5:00 PM",
		"Viernes: 8:00 AM – 5:00 PM",
		"Sábado: " + closedLabel,
		"Domingo: " + closedLabel,
	}

	for _, line := range want {
		if !strings.Contains(got, line) {
			t.Errorf("falta la línea %q en: %s", line, got)
		}
	}
}

func TestReplyHorarioSinDatosNoInventa(t *testing.T) {
	got := Reply(ReplyContext{
		Business: testBusiness(),
		Services: yinBarber(),
		Text:     "horario",
	})

	if got != noHoursReply {
		t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
	}
}

// El horario mostrado es el que se recibe: otro negocio, otra semana.
func TestReplyHorarioUsaElRecibido(t *testing.T) {
	got := Reply(ReplyContext{
		Business: business.Business{ID: "otro"},
		Hours: []business.DayHours{
			{Weekday: time.Saturday, OpensMinutes: 600, ClosesMinutes: 1200},
		},
		Text: "horario",
	})

	if !strings.Contains(got, "Sábado: 10:00 AM – 8:00 PM") {
		t.Fatalf("no se usó el horario recibido: %q", got)
	}
	if strings.Contains(got, "Lunes") {
		t.Fatalf("aparecen días que no venían en el contexto: %q", got)
	}
}

// --- Formateadores puros --------------------------------------------------

func TestFormatClock(t *testing.T) {
	cases := []struct {
		name    string
		minutes int
		want    string
	}{
		{"apertura", 480, "8:00 AM"},
		{"cierre", 1020, "5:00 PM"},
		{"mediodía", 720, "12:00 PM"},
		{"medianoche", 0, "12:00 AM"},
		{"con minutos", 570, "9:30 AM"},
		{"última hora del día", 1439, "11:59 PM"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatClock(tc.minutes); got != tc.want {
				t.Fatalf("FormatClock(%d) = %q, se esperaba %q", tc.minutes, got, tc.want)
			}
		})
	}
}

func TestWeekdayName(t *testing.T) {
	cases := map[time.Weekday]string{
		time.Sunday:   "Domingo",
		time.Monday:   "Lunes",
		time.Saturday: "Sábado",
	}

	for day, want := range cases {
		if got := WeekdayName(day); got != want {
			t.Errorf("WeekdayName(%v) = %q, se esperaba %q", day, got, want)
		}
	}
	if got := WeekdayName(time.Weekday(9)); got != "" {
		t.Errorf("un día fuera de rango debe dar cadena vacía, dio %q", got)
	}
}

/*
 * Ningún dato de Yin Barber está escrito dentro de Reply.
 *
 * Con un negocio completamente distinto, la respuesta no puede contener nada
 * del negocio piloto: ni enlaces, ni servicios, ni precios.
 */
func TestReplyNoLlevaDatosDeYinBarberDentro(t *testing.T) {
	otro := ReplyContext{
		Business: business.Business{
			ID: "otro", Name: "Otro Negocio",
			BookingURL: "https://otro.test/agenda",
			MapsURL:    "https://otro.test/mapa",
		},
		Services: []business.Service{
			{ID: "manicure", Name: "Manicure", PriceCents: 25000, Duration: "1 h"},
		},
		Hours: []business.DayHours{
			{Weekday: time.Tuesday, OpensMinutes: 600, ClosesMinutes: 1200},
		},
	}

	prohibido := []string{
		"setmore", "maps.app.goo.gl", "efrain",
		"Corte de cabello básico", "Corte moderno", "Servicio de barba y corte",
		"$100", "$120", "$180",
	}

	for _, text := range []string{"servicios", "cita", "ubicación", "horario", "hola"} {
		otro.Text = text
		got := strings.ToLower(Reply(otro))

		for _, bad := range prohibido {
			if strings.Contains(got, strings.ToLower(bad)) {
				t.Errorf("Reply(%q) filtró %q: %s", text, bad, got)
			}
		}
	}
}
