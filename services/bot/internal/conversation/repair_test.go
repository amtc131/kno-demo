package conversation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Corregir una reserva que todavía no existe.
 *
 * Todo lo de aquí ocurre antes de CreateAppointment. La cita creada no se toca
 * en ningún test porque este paquete no sabe hacerlo: cambiarla o cancelarla es
 * Appointment Management V2.
 *
 * Fechas fijas, como en el resto del paquete: el reloj se para el domingo
 * 2026-03-01, así que los días abiertos son lunes 2, martes 3, miércoles 4,
 * jueves 5 y viernes 6 de marzo. Sábado y domingo cierran.
 */

// repairInput tiene un catálogo con nombres que se solapan a propósito: "corte"
// solo no distingue nada, y hace falta para probar que no se adivina.
func repairInput(text string) Input {
	return Input{
		Business: business.Business{ID: yin, Slug: yin, Name: "Yin Barber", Timezone: "America/Mexico_City"},
		Services: []business.Service{
			{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, Duration: "30 min", DurationMinutes: 30},
			{ID: "corte-basico", Name: "Corte básico", PriceCents: 10000, Duration: "30 min", DurationMinutes: 30},
			{ID: "barba", Name: "Barba", PriceCents: 8000, Duration: "30 min", DurationMinutes: 30},
			{ID: "corte-barba", Name: "Corte y barba", PriceCents: 18000, Duration: "60 min", DurationMinutes: 60},
		},
		Hours:       weekHours(8*60, 17*60),
		Phone:       phone,
		ProfileName: "Ana",
		Text:        text,
		Fallback:    fallback,
	}
}

// enConfirmacion deja una reserva completa esperando el sí, que es donde vive
// esta funcionalidad.
func enConfirmacion(t *testing.T, opening string) (*Service, *fakeBooker, Input, *time.Location) {
	t.Helper()
	return enConfirmacionCon(t, repairInput(opening))
}

func enConfirmacionCon(t *testing.T, in Input) (*Service, *fakeBooker, Input, *time.Location) {
	t.Helper()

	svc, booker, loc := newFixture(t)

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if !strings.Contains(out.Reply, "Confirmo tu cita") {
		t.Fatalf("el mensaje de apertura debería llegar a la confirmación: %q", out.Reply)
	}
	return svc, booker, in, loc
}

// listo abre la conversación en el caso de siempre: corte moderno, lunes, 10:00.
func listo(t *testing.T) (*Service, *fakeBooker, Input, *time.Location) {
	t.Helper()
	return enConfirmacion(t, "quiero corte moderno mañana a las 10")
}

func exigeSinCitas(t *testing.T, booker *fakeBooker) {
	t.Helper()
	if len(booker.created) != 0 {
		t.Fatalf("una corrección no puede crear la cita: se crearon %d", len(booker.created))
	}
}

func exigeContiene(t *testing.T, reply string, partes ...string) {
	t.Helper()
	for _, parte := range partes {
		if !strings.Contains(reply, parte) {
			t.Fatalf("la respuesta debería contener %q: %q", parte, reply)
		}
	}
}

// --- 1. cambiar solo el día -------------------------------------------------

/*
 * "mejor el martes" conserva el servicio y suelta la hora.
 *
 * La hora no se arrastra: la disponibilidad del martes no es la del lunes, y
 * dar por buena la de ayer sería confirmar algo que nadie ha validado.
 */
func TestCorreccionSoloDia(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor el martes")
	exigeContiene(t, reply, "martes 3 de marzo")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("no debería confirmar sin una hora revalidada: %q", reply)
	}
	exigeSinCitas(t, booker)

	// El servicio sobrevivió al cambio de día: no se vuelve a preguntar.
	confirm := step(t, svc, in, "10:30")
	exigeContiene(t, confirm, "Confirmo tu cita", "Corte moderno", "martes 3 de marzo", "10:30")
	exigeSinCitas(t, booker)
}

// --- 2. cambiar solo la hora ------------------------------------------------

func TestCorreccionSoloHora(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor a las 11")
	exigeContiene(t, reply, "Perfecto, lo cambio.", "Confirmo tu cita",
		"Corte moderno", "lunes 2 de marzo", "11:00")
	exigeSinCitas(t, booker)
}

// --- 3. cambiar solo el servicio --------------------------------------------

/*
 * Cambiar el servicio revalida la hora contra la disponibilidad del servicio
 * nuevo. Si esa hora sigue existiendo se conserva; conservarla sin comprobarlo
 * es lo que no se hace.
 */
func TestCorreccionSoloServicio(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor corte básico")
	exigeContiene(t, reply, "Confirmo tu cita", "Corte básico", "lunes 2 de marzo", "10:00")
	if strings.Contains(reply, "Corte moderno") {
		t.Fatalf("debería haber cambiado el servicio: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// La hora no se conserva si el servicio nuevo no la tiene libre.
func TestCorreccionServicioConHoraYaOcupada(t *testing.T) {
	svc, booker, in, loc := listo(t)
	booker.busy[time.Date(2026, 3, 2, 10, 0, 0, 0, loc)] = true

	reply := step(t, svc, in, "mejor corte básico")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("no debería confirmar una hora que ya no está libre: %q", reply)
	}
	exigeContiene(t, reply, "Horarios libres", "lunes 2 de marzo")
	if strings.Contains(reply, "10:00") {
		t.Fatalf("no debería ofrecer la hora ocupada: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- 4. servicio + día ------------------------------------------------------

func TestCorreccionServicioYDia(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor corte básico el jueves")
	exigeContiene(t, reply, "jueves 5 de marzo")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("cambiar el día obliga a elegir hora otra vez: %q", reply)
	}
	exigeSinCitas(t, booker)

	confirm := step(t, svc, in, "a las 9")
	exigeContiene(t, confirm, "Confirmo tu cita", "Corte básico", "jueves 5 de marzo", "09:00")
	exigeSinCitas(t, booker)
}

// --- 5. día + hora ----------------------------------------------------------

// El caso que motivó todo: la frase llegaba a la confirmación y se contestaba
// "responde sí o no".
func TestCorreccionDiaYHora(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor el martes a las 10:30")
	exigeContiene(t, reply, "Perfecto, lo cambio.", "Confirmo tu cita",
		"Corte moderno", "martes 3 de marzo", "10:30", "Ana")
	if strings.Contains(reply, "Responde *sí* para confirmar o *no* para cancelar") {
		t.Fatalf("una corrección no es una respuesta inválida: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- 6. servicio + día + hora -----------------------------------------------

func TestCorreccionLosTresCampos(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor corte básico el jueves a las 11")
	exigeContiene(t, reply, "Confirmo tu cita", "Corte básico", "jueves 5 de marzo", "11:00")
	exigeSinCitas(t, booker)
}

// --- 7. día cerrado ---------------------------------------------------------

/*
 * "mejor el sábado" se entiende perfectamente: lo que pasa es que no se abre.
 * Decir "no entendí qué día" sería mentir y dejar al cliente probando a ciegas.
 */
func TestCorreccionADiaCerrado(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor el sábado")
	exigeContiene(t, reply, "No abrimos el sábado", "lunes 2 de marzo")
	if strings.Contains(reply, "No entendí") {
		t.Fatalf("el día se entendió: el problema es que está cerrado: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// La misma distinción, fuera de una corrección: es la deuda conocida de
// "pasado mañana" cuando cae en un día cerrado.
func TestPasadoMananaCerradoSeExplica(t *testing.T) {
	svc, _, loc := newFixture(t)
	// Viernes: pasado mañana es domingo, y el negocio cierra.
	svc.now = func() time.Time { return time.Date(2026, 3, 6, 12, 0, 0, 0, loc) }

	in := repairInput("quiero corte moderno pasado mañana a las 10")
	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	exigeContiene(t, out.Reply, "No abrimos pasado mañana")
	if strings.Contains(out.Reply, "No entendí") {
		t.Fatalf("pasado mañana se entiende: está cerrado, que no es lo mismo: %q", out.Reply)
	}
}

// --- 8. hora no disponible --------------------------------------------------

func TestCorreccionAHoraNoDisponible(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor a las 23:00")
	if strings.Contains(reply, "23:00") {
		t.Fatalf("no debería aceptar una hora que no existe: %q", reply)
	}
	exigeContiene(t, reply, "Horarios libres el lunes 2 de marzo", "08:00")
	exigeSinCitas(t, booker)
}

// --- 9. corrección ambigua --------------------------------------------------

// "corte" nombra a tres servicios del catálogo. No se elige por el cliente.
func TestCorreccionAmbiguaNoAdivina(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor corte")
	exigeContiene(t, reply, "¿Cuál de estos?", "Corte moderno", "Corte básico", "Corte y barba")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("no puede confirmar sin saber qué servicio: %q", reply)
	}
	exigeSinCitas(t, booker)

	// Y al aclararlo, sigue por donde iba: el día se conservó y toca la hora.
	reply = step(t, svc, in, "corte y barba")
	exigeContiene(t, reply, "Horarios libres el lunes 2 de marzo")
	exigeSinCitas(t, booker)

	confirm := step(t, svc, in, "a las 11")
	exigeContiene(t, confirm, "Confirmo tu cita", "Corte y barba", "lunes 2 de marzo", "11:00")
	exigeSinCitas(t, booker)
}

// --- 10. el sí posterior crea exactamente lo corregido ----------------------

func TestSiPosteriorCreaLaCitaCorregida(t *testing.T) {
	svc, booker, in, loc := listo(t)

	step(t, svc, in, "mejor corte básico el jueves a las 11")
	done := step(t, svc, in, "sí")
	exigeContiene(t, done, "Ana", "11:00")

	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	got := booker.created[0]
	want := time.Date(2026, 3, 5, 11, 0, 0, 0, loc)
	if got.ServiceID != "corte-basico" {
		t.Errorf("debería crear el servicio corregido, creó %q", got.ServiceID)
	}
	if !got.StartsAt.Equal(want) {
		t.Errorf("debería crear la hora corregida:\n  got  %s\n  want %s", got.StartsAt, want)
	}
	if got.BusinessID != yin || got.CustomerPhone != phone {
		t.Errorf("la cita se salió de su negocio o su teléfono: %+v", got)
	}
}

// --- 11. ninguna corrección crea nada por sí sola ---------------------------

func TestCorreccionNuncaCreaCita(t *testing.T) {
	frases := []string{
		"mejor el martes",
		"mejor a las 11",
		"mejor corte básico",
		"mejor corte básico el jueves",
		"mejor el martes a las 10:30",
		"mejor corte básico el jueves a las 11",
		"mejor el sábado",
		"mejor a las 23:00",
		"mejor corte",
		"más tarde",
		"más temprano",
		"cámbialo por corte y barba",
	}

	for _, frase := range frases {
		t.Run(frase, func(t *testing.T) {
			svc, booker, in, _ := listo(t)
			step(t, svc, in, frase)
			exigeSinCitas(t, booker)
		})
	}
}

// --- 12 y 13. sí y no siguen siendo lo que eran -----------------------------

func TestNoSigueCancelando(t *testing.T) {
	svc, booker, in, _ := listo(t)

	out, err := svc.Handle(context.Background(), withText(in, "no"))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if !out.Handled {
		t.Fatal("debería atenderlo")
	}
	exigeContiene(t, out.Reply, "no agendé nada")
	if out.Next != "" {
		t.Errorf("la conversación debería quedar cerrada, quedó en %q", out.Next)
	}
	exigeSinCitas(t, booker)
}

// "mejor no" empieza por una marca de corrección y sigue siendo cancelar: el no
// se mira antes.
func TestMejorNoSigueSiendoNo(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "mejor no")
	exigeContiene(t, reply, "no agendé nada")
	exigeSinCitas(t, booker)
}

func TestSiSinCorreccionSigueConfirmando(t *testing.T) {
	svc, booker, in, loc := listo(t)

	done := step(t, svc, in, "sí")
	exigeContiene(t, done, "Ana", "10:00")

	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	if want := time.Date(2026, 3, 2, 10, 0, 0, 0, loc); !booker.created[0].StartsAt.Equal(want) {
		t.Errorf("debería crear lo que se confirmó: %s, creó %s", want, booker.created[0].StartsAt)
	}
}

// --- 14. concurrencia después de una corrección -----------------------------

/*
 * La protección de PostgreSQL no se debilita por haber corregido: entre la
 * confirmación nueva y el sí, otro cliente puede ganar el hueco.
 */
func TestSlotTakenDespuesDeCorreccion(t *testing.T) {
	svc, booker, in, loc := listo(t)

	step(t, svc, in, "mejor a las 11")

	// Alguien se lleva las 11:00 justo antes del sí.
	booker.busy[time.Date(2026, 3, 2, 11, 0, 0, 0, loc)] = true

	reply := step(t, svc, in, "sí")
	exigeContiene(t, reply, "acaban de tomar ese horario")
	exigeSinCitas(t, booker)
	if strings.Contains(reply, "11:00") {
		t.Fatalf("no debería volver a ofrecer el hueco perdido: %q", reply)
	}

	// Y se puede seguir desde ahí, sin arrastrar la hora vieja.
	confirm := step(t, svc, in, "a las 12")
	exigeContiene(t, confirm, "Confirmo tu cita", "12:00")

	done := step(t, svc, in, "sí")
	exigeContiene(t, done, "12:00")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una sola cita, se crearon %d", len(booker.created))
	}
	if want := time.Date(2026, 3, 2, 12, 0, 0, 0, loc); !booker.created[0].StartsAt.Equal(want) {
		t.Errorf("creó %s, se esperaba %s", booker.created[0].StartsAt, want)
	}
}

// --- 15, 16 y 17. más tarde / más temprano ----------------------------------

func TestMasTarde(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "más tarde")
	exigeContiene(t, reply, "Confirmo tu cita", "10:30", "lunes 2 de marzo", "Corte moderno")
	exigeSinCitas(t, booker)
}

func TestMasTempranoConMatices(t *testing.T) {
	svc, booker, in, _ := listo(t)

	reply := step(t, svc, in, "un poco más temprano")
	exigeContiene(t, reply, "Confirmo tu cita", "09:30")
	exigeSinCitas(t, booker)
}

// El salto es al hueco libre contiguo, no al de al lado en la rejilla.
func TestMasTardeSaltaLoOcupado(t *testing.T) {
	svc, booker, in, loc := listo(t)
	booker.busy[time.Date(2026, 3, 2, 10, 30, 0, 0, loc)] = true

	reply := step(t, svc, in, "más tarde")
	exigeContiene(t, reply, "11:00")
	exigeSinCitas(t, booker)
}

// ocupaDesde llena el resto del día, para poder probar el borde: que no quede
// ningún hueco más tarde.
func ocupaDesde(booker *fakeBooker, day time.Time, fromMinutes int) {
	for m := fromMinutes; m < 24*60; m += 30 {
		booker.busy[day.Add(time.Duration(m)*time.Minute)] = true
	}
}

func TestNoHaySlotPosterior(t *testing.T) {
	svc, booker, loc := newFixture(t)
	ocupaDesde(booker, time.Date(2026, 3, 2, 0, 0, 0, 0, loc), 13*60)

	in := repairInput("quiero corte moderno mañana a las 12:30")
	out, started := svc.Start(context.Background(), in)
	if !started || !strings.Contains(out.Reply, "Confirmo tu cita") {
		t.Fatalf("debería llegar a la confirmación: %q", out.Reply)
	}

	reply := step(t, svc, in, "más tarde")
	exigeContiene(t, reply, "No me queda nada más tarde", "Confirmo tu cita", "12:30")
	exigeSinCitas(t, booker)

	// La reserva sigue en pie tal cual: el sí crea lo que ya estaba.
	step(t, svc, in, "sí")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	if got := booker.created[0].StartsAt; got.Hour() != 12 || got.Minute() != 30 {
		t.Errorf("la hora no debería haberse movido: %s", got)
	}
}

func TestNoHaySlotAnterior(t *testing.T) {
	svc, booker, in, _ := enConfirmacion(t, "quiero corte moderno mañana a las 8:00")

	reply := step(t, svc, in, "más temprano")
	exigeContiene(t, reply, "No me queda nada más temprano", "Confirmo tu cita", "08:00")
	exigeSinCitas(t, booker)
}

// --- 18. aislamiento entre negocios -----------------------------------------

/*
 * El catálogo con el que se interpreta una corrección es el del negocio que
 * recibe el mensaje. Un servicio de otro tenant no existe aquí.
 */
func TestCorreccionNoResuelveServiciosDeOtroTenant(t *testing.T) {
	svc, booker, loc := newFixture(t)
	_ = loc

	in := Input{
		Business: business.Business{ID: maria, Slug: maria, Name: "Salón María", Timezone: "America/Mexico_City"},
		Services: []business.Service{
			{ID: "manicura", Name: "Manicura", PriceCents: 15000, Duration: "30 min", DurationMinutes: 30},
			{ID: "pedicura", Name: "Pedicura", PriceCents: 20000, Duration: "30 min", DurationMinutes: 30},
		},
		Hours:       weekHours(8*60, 17*60),
		Phone:       phone,
		ProfileName: "Ana",
		Text:        "quiero manicura mañana a las 10",
		Fallback:    fallback,
	}

	out, started := svc.Start(context.Background(), in)
	if !started || !strings.Contains(out.Reply, "Confirmo tu cita") {
		t.Fatalf("debería llegar a la confirmación: %q", out.Reply)
	}

	// "corte moderno" es de Yin: aquí no significa nada.
	reply := step(t, svc, in, "mejor corte moderno")
	exigeContiene(t, reply, "Responde *sí* para confirmar")
	if strings.Contains(reply, "Corte") {
		t.Fatalf("no puede resolver el catálogo de otro negocio: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- 19. los números siguen siendo números ----------------------------------

/*
 * En la confirmación "1" y "2" son sí y no, y ningún otro número se reinterpreta
 * como servicio ni como hora. Es la forma en que ya responde la gente y no se
 * toca.
 */
func TestNumerosNoSeReinterpretanComoCorreccion(t *testing.T) {
	t.Run("un número suelto no cambia el servicio", func(t *testing.T) {
		svc, booker, in, _ := listo(t)

		reply := step(t, svc, in, "3")
		exigeContiene(t, reply, "Responde *sí* para confirmar")
		if strings.Contains(reply, "Barba") {
			t.Fatalf("el 3 no es el tercer servicio del catálogo: %q", reply)
		}
		exigeSinCitas(t, booker)
	})

	t.Run("el 1 sigue confirmando", func(t *testing.T) {
		svc, booker, in, _ := listo(t)

		step(t, svc, in, "1")
		if len(booker.created) != 1 {
			t.Fatalf("el 1 debería confirmar: se crearon %d citas", len(booker.created))
		}
	})

	t.Run("la selección por número sigue funcionando", func(t *testing.T) {
		svc, booker, _ := newFixture(t)
		in := repairInput("quiero una cita")

		out, started := svc.Start(context.Background(), in)
		if !started {
			t.Fatal("la conversación debería arrancar")
		}
		exigeContiene(t, out.Reply, "1. Corte moderno")

		exigeContiene(t, step(t, svc, in, "1"), "lunes 2 de marzo")
		exigeContiene(t, step(t, svc, in, "1"), "08:00")
		exigeContiene(t, step(t, svc, in, "1"), "Confirmo tu cita", "Corte moderno", "08:00")

		step(t, svc, in, "sí")
		if len(booker.created) != 1 {
			t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
		}
	})
}

// --- 20. Pending no sobrevive a una corrección ------------------------------

/*
 * Pending es el mensaje a medias del turno anterior. Si sobreviviera a una
 * corrección, la hora de aquel mensaje rellenaría en silencio el hueco que la
 * corrección acaba de abrir, y se confirmaría algo que el cliente no pidió.
 */
func TestCorreccionNoArrastraPending(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := repairInput("quiero corte moderno el sábado a las 10")

	// El sábado está cerrado: el mensaje queda pendiente con servicio y hora.
	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	exigeContiene(t, out.Reply, "No abrimos el sábado")

	// Al dar un día bueno, la hora pendiente completa la reserva. Esto es V1.2
	// y tiene que seguir pasando.
	confirm := step(t, svc, in, "el lunes")
	exigeContiene(t, confirm, "Confirmo tu cita", "lunes 2 de marzo", "10:00")

	// Y ahora la corrección: el Pending viejo no puede volver a colarse.
	reply := step(t, svc, in, "mejor el martes")
	exigeContiene(t, reply, "martes 3 de marzo", "Horarios libres")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("la hora del mensaje viejo no puede rellenar la corrección: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- corrección fuera de la confirmación ------------------------------------

// En mitad de la lista de horas, "mejor el martes" habla del día. Antes se
// contestaba "no entendí la hora".
func TestCorreccionEnElPasoDeHora(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := repairInput("quiero corte moderno mañana")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	exigeContiene(t, out.Reply, "Horarios libres el lunes 2 de marzo")

	reply := step(t, svc, in, "mejor el martes")
	exigeContiene(t, reply, "martes 3 de marzo")
	if strings.Contains(reply, "No entendí la hora") {
		t.Fatalf("el mensaje hablaba del día, no de la hora: %q", reply)
	}
	exigeSinCitas(t, booker)
}

/*
 * En el paso del nombre, cualquier texto se tomaría por un nombre. Sin esto, la
 * cita quedaría a nombre de "mejor el martes".
 */
func TestCorreccionEnElPasoDelNombre(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := repairInput("quiero corte moderno mañana a las 10")
	in.ProfileName = "" // sin nombre de perfil, se pregunta

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	exigeContiene(t, out.Reply, "¿A nombre de quién")

	reply := step(t, svc, in, "mejor el martes a las 10:30")
	exigeContiene(t, reply, "martes 3 de marzo", "¿A nombre de quién")
	exigeSinCitas(t, booker)

	// Y un nombre normal sigue siendo un nombre.
	confirm := step(t, svc, in, "Alex")
	exigeContiene(t, confirm, "Confirmo tu cita", "Alex", "martes 3 de marzo", "10:30")

	step(t, svc, in, "sí")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	if booker.created[0].CustomerName != "Alex" {
		t.Errorf("la cita debería ir a nombre de Alex, fue a %q", booker.created[0].CustomerName)
	}
}

// --- unidades ---------------------------------------------------------------

// detectRepair es puro: se puede probar frase a frase.
func TestDetectRepair(t *testing.T) {
	services := repairInput("").Services
	// Domingo 2026-03-01, igual que el resto del paquete.
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		text    string
		service bool
		day     bool
		clock   bool
		shift   int
	}{
		{text: "mejor el martes", day: true},
		{text: "mejor mañana", day: true},
		{text: "mejor a las 11", clock: true},
		{text: "a las 12 mejor", clock: true},
		{text: "mejor corte básico", service: true},
		{text: "cámbialo por corte y barba", service: true},
		{text: "mejor el martes a las 10:30", day: true, clock: true},
		{text: "mejor corte básico el jueves", service: true, day: true},
		{text: "mejor corte básico el jueves a las 11", service: true, day: true, clock: true},
		{text: "más tarde", shift: 1},
		{text: "un poco más temprano", shift: -1},

		// Nada de esto es una corrección.
		{text: "sí"},
		{text: "no"},
		{text: "1"},
		{text: "3"},
		{text: "gracias"},
		{text: "no entiendo nada"},
		{text: "Alex"},
	}

	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			got := detectRepair(c.text, services, now)
			if got.Service != c.service || got.Day != c.day || got.Time != c.clock || got.Shift != c.shift {
				t.Errorf("detectRepair(%q) = servicio:%v día:%v hora:%v shift:%d;"+
					" se esperaba servicio:%v día:%v hora:%v shift:%d",
					c.text, got.Service, got.Day, got.Time, got.Shift,
					c.service, c.day, c.clock, c.shift)
			}
		})
	}
}

// applyRepair es la regla de invalidación, sin nada más alrededor.
func TestApplyRepairInvalidaLoQueDepende(t *testing.T) {
	loc := testLocation(t)
	base := State{
		Step:      StepConfirm,
		ServiceID: "corte-moderno",
		Day:       time.Date(2026, 3, 2, 0, 0, 0, 0, loc),
		SlotStart: time.Date(2026, 3, 2, 10, 0, 0, 0, loc),
		Slots:     []time.Time{time.Date(2026, 3, 2, 10, 0, 0, 0, loc)},
		Pending:   "algo viejo",
		Attempts:  2,
	}

	t.Run("la hora siempre se suelta", func(t *testing.T) {
		for _, intent := range []repairIntent{{Service: true}, {Day: true}, {Time: true}} {
			got := applyRepair(base, intent)
			if !got.SlotStart.IsZero() || got.Slots != nil {
				t.Errorf("%+v debería soltar la hora: %+v", intent, got)
			}
			if got.Pending != "" {
				t.Errorf("%+v debería tirar el Pending viejo: %q", intent, got.Pending)
			}
			if got.Attempts != 0 {
				t.Errorf("%+v debería reiniciar los intentos: %d", intent, got.Attempts)
			}
		}
	})

	t.Run("cambiar la hora conserva servicio y día", func(t *testing.T) {
		got := applyRepair(base, repairIntent{Time: true})
		if got.ServiceID != base.ServiceID {
			t.Errorf("el servicio debería conservarse, quedó %q", got.ServiceID)
		}
		if !got.Day.Equal(base.Day) {
			t.Errorf("el día debería conservarse, quedó %s", got.Day)
		}
	})

	t.Run("cambiar el día conserva el servicio", func(t *testing.T) {
		got := applyRepair(base, repairIntent{Day: true})
		if got.ServiceID != base.ServiceID {
			t.Errorf("el servicio debería conservarse, quedó %q", got.ServiceID)
		}
		if !got.Day.IsZero() || got.Days != nil {
			t.Errorf("el día debería soltarse: %+v", got)
		}
	})

	t.Run("cambiar el servicio conserva el día", func(t *testing.T) {
		got := applyRepair(base, repairIntent{Service: true})
		if got.ServiceID != "" || got.ServiceIDs != nil {
			t.Errorf("el servicio debería soltarse: %+v", got)
		}
		if !got.Day.Equal(base.Day) {
			t.Errorf("el día debería conservarse, quedó %s", got.Day)
		}
	})
}

func TestNeighbourSlot(t *testing.T) {
	loc := testLocation(t)
	at := func(h, m int) time.Time { return time.Date(2026, 3, 2, h, m, 0, 0, loc) }
	slots := []time.Time{at(8, 0), at(9, 0), at(10, 0), at(11, 0)}

	if got, ok := neighbourSlot(slots, at(9, 0), 1); !ok || !got.Equal(at(10, 0)) {
		t.Errorf("el siguiente a las 09:00 debería ser 10:00, fue %s (ok=%v)", got, ok)
	}
	if got, ok := neighbourSlot(slots, at(9, 0), -1); !ok || !got.Equal(at(8, 0)) {
		t.Errorf("el anterior a las 09:00 debería ser 08:00, fue %s (ok=%v)", got, ok)
	}
	if _, ok := neighbourSlot(slots, at(11, 0), 1); ok {
		t.Error("no debería haber nada después del último hueco")
	}
	if _, ok := neighbourSlot(slots, at(8, 0), -1); ok {
		t.Error("no debería haber nada antes del primer hueco")
	}
}

// withText es azúcar para reutilizar el mismo Input con otro mensaje.
func withText(in Input, text string) Input {
	in.Text = text
	return in
}
