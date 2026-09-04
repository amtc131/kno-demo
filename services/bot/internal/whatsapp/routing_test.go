package whatsapp

import (
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Routing de entrada: qué mensajes abren una reserva y cuáles siguen siendo
 * preguntas de horario.
 *
 * Estos tests están al nivel del webhook, no del paquete conversation, porque
 * el fallo que los motivó era justo ese: los tests de conversation estaban
 * verdes y el E2E real fallaba, porque el mensaje ni siquiera llegaba a la
 * conversación —el matcher lo resolvía antes como intent hours—.
 */

// routingBusinesses tiene el catálogo con nombres distinguibles y abre todos
// los días, para que el routing no dependa de qué día se ejecute el test.
func routingBusinesses() *business.MemoryRepository {
	week := make([]business.DayHours, 0, 7)
	for d := time.Sunday; d <= time.Saturday; d++ {
		week = append(week, business.DayHours{Weekday: d, OpensMinutes: 540, ClosesMinutes: 720})
	}

	return business.NewMemoryRepository(
		map[string]business.Business{
			testPhoneID: {
				ID: testBusinessID, Slug: testBusinessID, Name: "Yin Barber",
				BookingURL: "https://ejemplo.test/reservas",
				MapsURL:    "https://ejemplo.test/mapa",
				Timezone:   "America/Mexico_City",
			},
		},
		map[string][]business.Service{
			testBusinessID: {
				{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000,
					Duration: "30 min", DurationMinutes: 30},
				{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000,
					Duration: "30 min", DurationMinutes: 30},
				{ID: "corte-barba", Name: "Barba y corte", PriceCents: 18000,
					Duration: "30 min", DurationMinutes: 30},
			},
		},
		map[string][]business.DayHours{testBusinessID: week},
	)
}

// esHorario reconoce una respuesta del intent hours.
func esHorario(reply string) bool {
	return strings.Contains(reply, "abrimos") || strings.Contains(reply, "cerramos") ||
		strings.Contains(reply, "estamos cerrados") || strings.Contains(reply, "Nuestro horario")
}

// esReserva reconoce que se abrió la conversación de reserva.
func esReserva(reply string) bool {
	return strings.Contains(reply, "¿Qué servicio") ||
		strings.Contains(reply, "¿Qué día") ||
		strings.Contains(reply, "Horarios libres") ||
		strings.Contains(reply, "Confirmo tu cita") ||
		strings.Contains(reply, "¿Cuál de estos")
}

/*
 * Los tres mensajes del E2E real que no llegaban a la reserva.
 *
 * Con el matcher anterior, "mañana" y "el martes" mandaban el mensaje a la
 * rama temporal y el cliente recibía el horario del negocio.
 */
func TestRoutingFrasesDelE2EAbrenReserva(t *testing.T) {
	cases := []string{
		"Quiero un corte moderno para pasado mañana",
		"Quiero un corte moderno el martes a las 10:30",
		"Quiero corte moderno mañana como a mas 10",
		"quiero corte moderno mañana",
		"quiero corte moderno el martes a las 10:30",
		"quiero corte moderno mañana como a las 10",
	}

	for i, texto := range cases {
		t.Run(texto, func(t *testing.T) {
			mux, client, _ := newBookingHandler(t, routingBusinesses(), true)
			post(mux, textPayload("wamid.routing.booking."+itoa(i), texto), "auto")

			reply := lastReply(t, client)
			if esHorario(reply) {
				t.Fatalf("se resolvió como horario en vez de abrir la reserva: %q", reply)
			}
			if strings.Contains(reply, "https://ejemplo.test/reservas") {
				t.Fatalf("cayó al enlace externo en vez de abrir la conversación: %q", reply)
			}
			if !esReserva(reply) {
				t.Fatalf("debería abrir la conversación de reserva: %q", reply)
			}
		})
	}
}

// Las frases de reserva de toda la vida siguen funcionando.
func TestRoutingFrasesDeReservaClasicas(t *testing.T) {
	for i, texto := range []string{"quiero una cita", "quiero reservar", "puedo agendar", "quiero un turno"} {
		t.Run(texto, func(t *testing.T) {
			mux, client, _ := newBookingHandler(t, routingBusinesses(), true)
			post(mux, textPayload("wamid.routing.clasica."+itoa(i), texto), "auto")

			if reply := lastReply(t, client); !esReserva(reply) {
				t.Fatalf("debería abrir la conversación de reserva: %q", reply)
			}
		})
	}
}

/*
 * El contraste: una pregunta genuina por el horario sigue siendo horario.
 *
 * Es la mitad que protege el arreglo de haberse pasado de largo. "mañana", un
 * día de la semana o una hora no convierten una pregunta en una reserva.
 */
func TestRoutingPreguntasDeHorarioSiguenSiendoHorario(t *testing.T) {
	cases := []string{
		"¿a qué hora abren?",
		"¿abren mañana?",
		"horario de mañana",
		"¿a qué hora cierran el martes?",
		"qué horario tienen",
		"a qué hora abren el sábado",
		"siguen abiertos?",
	}

	for i, texto := range cases {
		t.Run(texto, func(t *testing.T) {
			mux, client, _ := newBookingHandler(t, routingBusinesses(), true)
			post(mux, textPayload("wamid.routing.horario."+itoa(i), texto), "auto")

			reply := lastReply(t, client)
			if esReserva(reply) {
				t.Fatalf("una pregunta de horario no debe abrir una reserva: %q", reply)
			}
			if !esHorario(reply) {
				t.Fatalf("debería responder el horario: %q", reply)
			}
		})
	}
}

// Una pregunta de precio sigue respondiendo el precio, no abriendo una reserva.
func TestRoutingPreguntaDePrecioNoAbreReserva(t *testing.T) {
	mux, client, _ := newBookingHandler(t, routingBusinesses(), true)
	post(mux, textPayload("wamid.routing.precio.1", "cuánto cuesta el corte moderno"), "auto")

	reply := lastReply(t, client)
	if esReserva(reply) {
		t.Fatalf("una pregunta de precio no debe abrir una reserva: %q", reply)
	}
	if !strings.Contains(reply, "Corte moderno") {
		t.Fatalf("debería responder por el servicio: %q", reply)
	}
}

/*
 * Precio con un día nombrado: tampoco abre una reserva.
 *
 * Hoy esta frase se contesta con el horario de ese día, porque en el matcher la
 * rama del día con nombre va antes que la de servicios. Es anterior a este
 * arreglo —"cuánto" nunca fue una palabra de reserva— y se deja como está: lo
 * que aquí se fija es que el routing nuevo no la convierta en una reserva.
 */
func TestRoutingPrecioConDiaNoAbreReserva(t *testing.T) {
	mux, client, booker := newBookingHandler(t, routingBusinesses(), true)
	post(mux, textPayload("wamid.routing.precio.2", "cuánto cuesta el corte moderno el martes"), "auto")

	if reply := lastReply(t, client); esReserva(reply) {
		t.Fatalf("no debe abrir una reserva: %q", reply)
	}
	if len(booker.created) != 0 {
		t.Error("no debería crearse nada")
	}
}

// Ubicación y saludo no cambian.
func TestRoutingOtrasIntencionesIntactas(t *testing.T) {
	mux, client, _ := newBookingHandler(t, routingBusinesses(), true)

	post(mux, textPayload("wamid.routing.otras.1", "donde estan"), "auto")
	if reply := lastReply(t, client); !strings.Contains(reply, "https://ejemplo.test/mapa") {
		t.Errorf("ubicación debería responder igual: %q", reply)
	}

	post(mux, textPayload("wamid.routing.otras.2", "hola"), "auto")
	if reply := lastReply(t, client); esReserva(reply) || esHorario(reply) {
		t.Errorf("un saludo no abre reserva ni contesta horario: %q", reply)
	}
}

/*
 * Con la conversación desactivada, el routing nuevo no cambia nada visible:
 * el cliente recibe el enlace externo, como antes del flag.
 */
func TestRoutingConReservaDesactivadaCaeAlEnlace(t *testing.T) {
	mux, client, booker := newBookingHandler(t, routingBusinesses(), false)

	post(mux, textPayload("wamid.routing.off.1", "quiero corte moderno mañana"), "auto")

	reply := lastReply(t, client)
	if !strings.Contains(reply, "https://ejemplo.test/reservas") {
		t.Fatalf("con la conversación apagada debería mandar el enlace: %q", reply)
	}
	if esHorario(reply) {
		t.Errorf("tampoco apagada debería contestar el horario: %q", reply)
	}
	if len(booker.created) != 0 {
		t.Error("no debería crearse nada")
	}
}

/*
 * Una conversación abierta sigue teniendo prioridad sobre el matcher.
 *
 * Es el invariante que el arreglo no podía romper: dentro de una reserva, un
 * "mañana" es la respuesta al paso de fecha, no una pregunta de horario.
 */
func TestRoutingConversacionActivaGanaAlMatcher(t *testing.T) {
	mux, client, _ := newBookingHandler(t, routingBusinesses(), true)

	post(mux, textPayload("wamid.routing.activa.1", "quiero una cita"), "auto")
	if reply := lastReply(t, client); !strings.Contains(reply, "¿Qué servicio") {
		t.Fatalf("debería preguntar el servicio: %q", reply)
	}

	post(mux, textPayload("wamid.routing.activa.2", "2"), "auto")
	post(mux, textPayload("wamid.routing.activa.3", "mañana"), "auto")

	reply := lastReply(t, client)
	if esHorario(reply) {
		t.Fatalf("dentro de una reserva, \"mañana\" es la fecha, no el horario: %q", reply)
	}
	if !strings.Contains(reply, "Horarios libres") {
		t.Fatalf("debería ofrecer los horarios del día elegido: %q", reply)
	}
}

/*
 * Una corrección en mitad de la reserva llega antes que el matcher.
 *
 * "mejor a las 11" tiene una hora dentro, y fuera de una conversación el
 * matcher la leería como una pregunta de horario. Dentro, es la hora de la
 * cita, y la conversación tiene que verla primero.
 */
func TestRoutingCorreccionDuranteLaReserva(t *testing.T) {
	correcciones := []struct {
		texto  string
		espera string
	}{
		{texto: "mejor a las 11", espera: "11:00"},
		{texto: "mejor barba y corte", espera: "Barba y corte"},
		{texto: "mejor mañana a las 11", espera: "11:00"},
		{texto: "cambiar la hora", espera: ""},
	}

	for i, c := range correcciones {
		t.Run(c.texto, func(t *testing.T) {
			mux, client, booker := newBookingHandler(t, routingBusinesses(), true)

			post(mux, textPayload("wamid.routing.rep."+itoa(i)+".1",
				"quiero corte moderno mañana a las 10"), "auto")
			if reply := lastReply(t, client); !strings.Contains(reply, "Confirmo tu cita") {
				t.Fatalf("debería llegar a la confirmación: %q", reply)
			}

			post(mux, textPayload("wamid.routing.rep."+itoa(i)+".2", c.texto), "auto")

			reply := lastReply(t, client)
			if esHorario(reply) {
				t.Fatalf("dentro de una reserva esto no es una pregunta de horario: %q", reply)
			}
			if strings.Contains(reply, "https://ejemplo.test/reservas") {
				t.Fatalf("no debería caer al enlace externo: %q", reply)
			}
			if c.espera != "" && !strings.Contains(reply, c.espera) {
				t.Fatalf("debería recoger la corrección (%q): %q", c.espera, reply)
			}
			if len(booker.created) != 0 {
				t.Fatalf("una corrección no crea la cita: se crearon %d", len(booker.created))
			}
		})
	}
}

/*
 * El límite de V1.3, escrito como test para que se vea.
 *
 * Con la cita ya creada la conversación se cerró, y "quiero cambiar la hora"
 * vuelve a ser un mensaje suelto. Lo único que se exige aquí es que **no finja**
 * que puede mover la cita que ya existe: cambiarla o cancelarla es Appointment
 * Management V2, y hasta entonces esto no promete lo que no puede cumplir.
 */
func TestRoutingCambiarCitaYaCreadaNoPrometeNada(t *testing.T) {
	mux, client, booker := newBookingHandler(t, routingBusinesses(), true)

	post(mux, textPayload("wamid.routing.v2.1", "quiero corte moderno mañana a las 10"), "auto")
	post(mux, textPayload("wamid.routing.v2.2", "sí"), "auto")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado la cita, se crearon %d", len(booker.created))
	}

	post(mux, textPayload("wamid.routing.v2.3", "quiero cambiar la hora de mi cita"), "auto")

	reply := lastReply(t, client)
	if strings.Contains(reply, "Confirmo tu cita") || strings.Contains(reply, "lo cambio") {
		t.Fatalf("no puede dar a entender que movió una cita ya creada: %q", reply)
	}
	if len(booker.created) != 1 {
		t.Fatalf("no puede tocar la cita ya creada: hay %d", len(booker.created))
	}
}

// itoa evita importar strconv solo para numerar los wamid de prueba.
func itoa(n int) string {
	return string(rune('a' + n))
}
