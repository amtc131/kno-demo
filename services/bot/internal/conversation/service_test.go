package conversation

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/booking"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Los tests van contra un Booker de mentira, que es la costura declarada del
 * paquete.
 *
 * Lo que se prueba aquí es la conversación: en qué paso está, qué pregunta y
 * cómo reacciona. Que un hueco sea válido, que respete el cierre o que dos
 * citas no se solapen ya está probado en internal/booking, contra PostgreSQL
 * incluido; repetirlo aquí no añadiría nada y ataría estos tests al reloj real.
 *
 * Fechas fijas: 2026-03-02 es lunes; 2026-03-01, domingo.
 */
const (
	yin      = "yin-barber"
	maria    = "salon-maria"
	phone    = "5215500000001"
	fallback = "Claro 💈 Puedes reservar tu cita aquí:\nhttps://ejemplo.test/"
)

func testLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatalf("no se pudo cargar la zona horaria: %v", err)
	}
	return loc
}

/*
 * fakeBooker imita al motor: media hora por cita, de 08:00 a 17:00, y respeta
 * lo que ya está ocupado. Suficiente para que la conversación tenga algo real
 * que enumerar.
 */
type fakeBooker struct {
	loc *time.Location
	// busy son los inicios ya ocupados.
	busy map[time.Time]bool
	// emptyDays fuerza un día sin huecos.
	emptyDays map[time.Time]bool
	// slotsErr y createErr fuerzan un fallo del motor.
	slotsErr  error
	createErr error

	// step es la duración del servicio en minutos, que es el paso de la rejilla
	// de huecos. Cambiarlo mueve los huecos a horas no redondas, que es donde
	// una hora aproximada tiene sentido.
	step int

	created []booking.NewAppointment
}

func newFakeBooker(loc *time.Location) *fakeBooker {
	return &fakeBooker{
		loc:       loc,
		busy:      map[time.Time]bool{},
		emptyDays: map[time.Time]bool{},
		step:      30,
	}
}

func (f *fakeBooker) GetAvailableSlots(_ context.Context, _, _ string, date time.Time) ([]booking.Slot, error) {
	if f.slotsErr != nil {
		return nil, f.slotsErr
	}
	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, f.loc)
	if f.emptyDays[day] {
		return nil, nil
	}

	step := f.step
	if step <= 0 {
		step = 30
	}

	var slots []booking.Slot
	for minutes := 8 * 60; minutes+step <= 17*60; minutes += step {
		start := day.Add(time.Duration(minutes) * time.Minute)
		if f.busy[start] {
			continue
		}
		slots = append(slots, booking.Slot{
			StartsAt: start,
			EndsAt:   start.Add(time.Duration(step) * time.Minute),
		})
	}
	return slots, nil
}

func (f *fakeBooker) CreateAppointment(_ context.Context, req booking.NewAppointment) (booking.Appointment, error) {
	if f.createErr != nil {
		return booking.Appointment{}, f.createErr
	}
	if f.busy[req.StartsAt] {
		return booking.Appointment{}, booking.ErrSlotTaken
	}

	f.busy[req.StartsAt] = true
	f.created = append(f.created, req)
	return booking.Appointment{
		ID: "apt-fake", BusinessID: req.BusinessID, ServiceID: req.ServiceID,
		CustomerName: req.CustomerName, CustomerPhone: req.CustomerPhone,
		StartsAt: req.StartsAt, EndsAt: req.StartsAt.Add(30 * time.Minute),
		Status: booking.StatusConfirmed,
	}, nil
}

func weekHours(opens, closes int) []business.DayHours {
	week := make([]business.DayHours, 0, 7)
	for d := time.Sunday; d <= time.Saturday; d++ {
		if d == time.Sunday || d == time.Saturday {
			week = append(week, business.DayHours{Weekday: d, Closed: true})
			continue
		}
		week = append(week, business.DayHours{Weekday: d, OpensMinutes: opens, ClosesMinutes: closes})
	}
	return week
}

func allClosed() []business.DayHours {
	week := make([]business.DayHours, 0, 7)
	for d := time.Sunday; d <= time.Saturday; d++ {
		week = append(week, business.DayHours{Weekday: d, Closed: true})
	}
	return week
}

func newFixture(t *testing.T) (*Service, *fakeBooker, *time.Location) {
	t.Helper()
	loc := testLocation(t)

	booker := newFakeBooker(loc)
	svc := NewService(booker, NewMemoryStore(DefaultTTL), nil)
	svc.now = func() time.Time { return time.Date(2026, 3, 1, 12, 0, 0, 0, loc) }

	return svc, booker, loc
}

func baseInput(text string) Input {
	return Input{
		Business: business.Business{ID: yin, Slug: yin, Name: "Yin Barber", Timezone: "America/Mexico_City"},
		Services: []business.Service{
			{ID: "corte", Name: "Corte", PriceCents: 10000, Duration: "30 min", DurationMinutes: 30},
			{ID: "barba", Name: "Barba", PriceCents: 8000, Duration: "30 min", DurationMinutes: 30},
		},
		Hours:    weekHours(8*60, 17*60),
		Phone:    phone,
		Text:     text,
		Fallback: fallback,
	}
}

// step manda un mensaje y exige que la conversación lo atienda.
func step(t *testing.T, svc *Service, in Input, text string) string {
	t.Helper()
	in.Text = text
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle(%q): %v", text, err)
	}
	if !out.Handled {
		t.Fatalf("Handle(%q): la conversación debería haberlo atendido", text)
	}
	return out.Reply
}

// --- recorrido completo -----------------------------------------------------

func TestReservaCompletaConNombreDePerfil(t *testing.T) {
	svc, booker, loc := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if !strings.Contains(out.Reply, "1. Corte") || !strings.Contains(out.Reply, "2. Barba") {
		t.Fatalf("debería enumerar los servicios: %q", out.Reply)
	}
	if out.Next != StepService {
		t.Errorf("debería dejar al cliente en el paso de servicio, está en %q", out.Next)
	}

	if answer := step(t, svc, in, "1"); !strings.Contains(answer, "lunes 2 de marzo") {
		t.Fatalf("debería ofrecer días abiertos: %q", answer)
	}
	if answer := step(t, svc, in, "1"); !strings.Contains(answer, "08:00") {
		t.Fatalf("debería ofrecer horarios: %q", answer)
	}

	// Con el nombre del perfil no se pregunta: se pasa directo a confirmar.
	confirm := step(t, svc, in, "1")
	if !strings.Contains(confirm, "Ana") || !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("debería pedir confirmación con el nombre del perfil: %q", confirm)
	}
	if !strings.Contains(confirm, "Corte") {
		t.Errorf("la confirmación debería nombrar el servicio: %q", confirm)
	}

	done := step(t, svc, in, "sí")
	if !strings.Contains(done, "Ana") || !strings.Contains(done, "08:00") {
		t.Fatalf("debería confirmar la cita: %q", done)
	}

	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	got := booker.created[0]
	want := booking.NewAppointment{
		BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: phone,
		StartsAt: time.Date(2026, 3, 2, 8, 0, 0, 0, loc),
	}
	if got.BusinessID != want.BusinessID || got.ServiceID != want.ServiceID ||
		got.CustomerName != want.CustomerName || got.CustomerPhone != want.CustomerPhone ||
		!got.StartsAt.Equal(want.StartsAt) {
		t.Errorf("la cita creada no coincide:\n  got  %+v\n  want %+v", got, want)
	}

	// La conversación quedó cerrada: el siguiente mensaje ya no es suya.
	if out, _ := svc.Handle(context.Background(), baseInput("hola")); out.Handled {
		t.Error("tras confirmar, la conversación debería estar cerrada")
	}
}

func TestPreguntaElNombreSiNoHayPerfil(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita") // sin ProfileName

	if _, started := svc.Start(context.Background(), in); !started {
		t.Fatal("la conversación debería arrancar")
	}
	step(t, svc, in, "1")
	step(t, svc, in, "1")

	askName := step(t, svc, in, "1")
	if !strings.Contains(askName, "nombre") {
		t.Fatalf("debería preguntar el nombre: %q", askName)
	}

	confirm := step(t, svc, in, "Beto")
	if !strings.Contains(confirm, "Beto") {
		t.Fatalf("debería usar el nombre dado: %q", confirm)
	}
	if done := step(t, svc, in, "si"); !strings.Contains(done, "Beto") {
		t.Fatalf("debería confirmar: %q", done)
	}
	if booker.created[0].CustomerName != "Beto" {
		t.Errorf("debería guardar el nombre preguntado: %q", booker.created[0].CustomerName)
	}
}

func TestUnSoloServicioSaltaElPrimerPaso(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	answer := out.Reply
	if out.Next != StepDay {
		t.Errorf("con un solo servicio debería saltar al paso de día, está en %q", out.Next)
	}
	if strings.Contains(answer, "1. Corte") {
		t.Fatalf("con un solo servicio no hay que preguntarlo: %q", answer)
	}
	if !strings.Contains(answer, "lunes 2 de marzo") {
		t.Fatalf("debería ir directo a los días: %q", answer)
	}
}

// Un servicio sin duración no se ofrece: el motor se negaría a calcular.
func TestSoloOfreceServiciosReservables(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = append(in.Services, business.Service{ID: "tinte", Name: "Tinte", Duration: "?"})

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	answer := out.Reply
	if strings.Contains(answer, "Tinte") {
		t.Errorf("no debe ofrecer un servicio sin duración: %q", answer)
	}
}

func TestOfreceCincoDiasAbiertos(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]

	out, _ := svc.Start(context.Background(), in)
	answer := out.Reply
	for _, want := range []string{"1. lunes 2", "2. martes 3", "3. miércoles 4", "4. jueves 5", "5. viernes 6"} {
		if !strings.Contains(answer, want) {
			t.Errorf("faltó %q en: %q", want, answer)
		}
	}
	if strings.Contains(answer, "sábado") || strings.Contains(answer, "domingo") {
		t.Errorf("no debe ofrecer días cerrados: %q", answer)
	}
	if strings.Contains(answer, "6.") {
		t.Errorf("solo deben ofrecerse 5 días: %q", answer)
	}
}

// Una jornada entera son demasiadas opciones para un mensaje.
func TestAcotaLaListaDeHorarios(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]

	svc.Start(context.Background(), in)
	answer := step(t, svc, in, "1")

	if !strings.Contains(answer, "10. ") {
		t.Errorf("debería ofrecer %d horarios: %q", slotsOffered, answer)
	}
	if strings.Contains(answer, "11. ") {
		t.Errorf("no debería pasar de %d horarios: %q", slotsOffered, answer)
	}
}

// --- confirmación explícita -------------------------------------------------

func TestNoCreaSinConfirmacion(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "1")
	step(t, svc, in, "1")
	step(t, svc, in, "1")

	answer := step(t, svc, in, "no")
	if !strings.Contains(answer, "no agendé") {
		t.Fatalf("debería decir que no agendó nada: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Fatalf("no debería crear nada sin confirmación: %+v", booker.created)
	}
}

func TestCancelarEnCualquierPaso(t *testing.T) {
	for _, pasos := range [][]string{{}, {"1"}, {"1", "1"}, {"1", "1", "1"}} {
		t.Run("tras-"+strings.Join(pasos, "-"), func(t *testing.T) {
			svc, booker, _ := newFixture(t)
			in := baseInput("quiero una cita")
			in.ProfileName = "Ana"

			svc.Start(context.Background(), in)
			for _, p := range pasos {
				step(t, svc, in, p)
			}

			answer := step(t, svc, in, "cancelar")
			if !strings.Contains(answer, "cancelé") {
				t.Fatalf("debería confirmar la cancelación: %q", answer)
			}
			if out, _ := svc.Handle(context.Background(), in); out.Handled {
				t.Error("tras cancelar no debería quedar conversación abierta")
			}
			if len(booker.created) != 0 {
				t.Errorf("cancelar no debe crear citas: %+v", booker.created)
			}
		})
	}
}

// --- entradas que no se entienden -------------------------------------------

func TestReintentaYLuegoCaeAlFallback(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")

	svc.Start(context.Background(), in)

	if answer := step(t, svc, in, "lo que sea"); !strings.Contains(answer, "No entendí") {
		t.Fatalf("el primer fallo debería reintentar: %q", answer)
	}
	if answer := step(t, svc, in, "99"); !strings.Contains(answer, "No entendí") {
		t.Fatalf("el segundo fallo debería reintentar: %q", answer)
	}

	// Al tercero se rinde y devuelve al cliente al camino de siempre.
	if answer := step(t, svc, in, "tampoco"); answer != fallback {
		t.Fatalf("al agotar los intentos debería devolver el fallback, dio: %q", answer)
	}
	if out, _ := svc.Handle(context.Background(), in); out.Handled {
		t.Error("tras rendirse no debería quedar conversación abierta")
	}
}

func TestAceptaNumeroConPuntoOParentesis(t *testing.T) {
	for _, entrada := range []string{"1.", "1)", " 1 "} {
		t.Run(entrada, func(t *testing.T) {
			svc, _, _ := newFixture(t)
			in := baseInput("quiero una cita")
			svc.Start(context.Background(), in)

			if answer := step(t, svc, in, entrada); strings.Contains(answer, "No entendí") {
				t.Fatalf("%q debería entenderse como la opción 1: %q", entrada, answer)
			}
		})
	}
}

// Un día sin huecos vuelve a ofrecer los días, no deja al cliente atascado.
func TestDiaSinHorariosVuelveAOfrecerDias(t *testing.T) {
	svc, booker, loc := newFixture(t)
	booker.emptyDays[time.Date(2026, 3, 2, 0, 0, 0, 0, loc)] = true

	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	svc.Start(context.Background(), in)

	answer := step(t, svc, in, "1")
	if !strings.Contains(answer, "ya no tiene horarios libres") {
		t.Fatalf("debería avisar y volver a los días: %q", answer)
	}
	if !strings.Contains(answer, "martes 3 de marzo") {
		t.Fatalf("debería volver a enumerar los días: %q", answer)
	}
	// Y el flujo continúa con otro día.
	if answer := step(t, svc, in, "2"); !strings.Contains(answer, "08:00") {
		t.Fatalf("debería ofrecer horarios del día elegido: %q", answer)
	}
}

// --- doble reserva en vivo --------------------------------------------------

/*
 * Otro cliente se lleva el hueco entre que se ofrece y se confirma.
 *
 * Es lo que protege la restricción de exclusión de PostgreSQL. La conversación
 * no debe propagar el error: vuelve a ofrecer las horas que quedan.
 */
func TestHuecoOcupadoEntreOfrecerYConfirmar(t *testing.T) {
	svc, booker, loc := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "1")
	step(t, svc, in, "1")
	step(t, svc, in, "1") // elige las 08:00 y pasa a confirmar

	// Alguien más se lleva ese hueco antes de que Ana confirme.
	booker.busy[time.Date(2026, 3, 2, 8, 0, 0, 0, loc)] = true

	answer := step(t, svc, in, "sí")
	if !strings.Contains(answer, "acaban de tomar") {
		t.Fatalf("debería avisar de que el hueco se ocupó: %q", answer)
	}
	if strings.Contains(answer, "1. 08:00") {
		t.Errorf("no debería volver a ofrecer el hueco ocupado: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Errorf("no debería haber creado nada: %+v", booker.created)
	}

	// Y se puede completar con otro horario.
	if answer := step(t, svc, in, "1"); !strings.Contains(answer, "Confirmo") {
		t.Fatalf("debería poder elegir otro horario: %q", answer)
	}
	if answer := step(t, svc, in, "sí"); !strings.Contains(answer, "Ana") {
		t.Fatalf("debería confirmar con el nuevo horario: %q", answer)
	}
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	if booker.created[0].StartsAt.Equal(time.Date(2026, 3, 2, 8, 0, 0, 0, loc)) {
		t.Error("la cita no debería ser la del hueco ocupado")
	}
}

// --- el negocio no puede reservar -------------------------------------------

/*
 * El otro interruptor.
 *
 * Con BOOKING_CONVERSATION_ENABLED=false el handler pasa nil y nunca se llega
 * aquí (eso se prueba en whatsapp). Lo que se prueba en este paquete es que
 * Start se niegue cuando al negocio le falta un dato: en los dos casos el
 * cliente acaba recibiendo el enlace externo de siempre.
 */
func TestNoArrancaSiFaltanDatosDelNegocio(t *testing.T) {
	cases := []struct {
		name  string
		mutar func(in *Input)
	}{
		{"sin zona horaria", func(in *Input) { in.Business.Timezone = "" }},
		{"sin horario publicado", func(in *Input) { in.Hours = nil }},
		{"cerrado todos los días", func(in *Input) { in.Hours = allClosed() }},
		{"sin servicios", func(in *Input) { in.Services = nil }},
		{"servicios sin duración", func(in *Input) {
			in.Services = []business.Service{{ID: "corte", Name: "Corte", Duration: "?"}}
		}},
		{"sin teléfono", func(in *Input) { in.Phone = "" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _ := newFixture(t)
			in := baseInput("quiero una cita")
			tc.mutar(&in)

			if _, started := svc.Start(context.Background(), in); started {
				t.Fatal("no debería arrancar: falta un dato para poder reservar")
			}
			// Y no deja estado a medias que atrape al cliente.
			if out, _ := svc.Handle(context.Background(), in); out.Handled {
				t.Error("no debería quedar conversación abierta")
			}
		})
	}
}

// Una zona horaria que el sistema no reconoce tampoco arranca.
func TestNoArrancaConZonaHorariaDesconocida(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Business.Timezone = "Marte/Olympus"

	if _, started := svc.Start(context.Background(), in); started {
		t.Fatal("no debería arrancar con una zona que no existe")
	}
}

// Sin conversación abierta, un mensaje cualquiera no es de este paquete.
func TestMensajeSinConversacionAbierta(t *testing.T) {
	svc, _, _ := newFixture(t)

	out, err := svc.Handle(context.Background(), baseInput("a qué hora abren"))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if out.Handled || out.Reply != "" {
		t.Fatalf("no debería atenderlo: handled=%v answer=%q", out.Handled, out.Reply)
	}
}

// --- aislamiento multi-tenant -----------------------------------------------

/*
 * El mismo teléfono hablando con dos negocios.
 *
 * Si el estado se guardara solo por teléfono, el "1" de una barbería avanzaría
 * la conversación de la otra.
 */
func TestConversacionesDeDosNegociosNoSeMezclan(t *testing.T) {
	svc, _, _ := newFixture(t)

	yinIn := baseInput("quiero una cita")
	yinIn.ProfileName = "Ana"

	mariaIn := yinIn
	mariaIn.Business = business.Business{ID: maria, Slug: maria, Name: "Salón María", Timezone: "America/Mexico_City"}
	mariaIn.Services = []business.Service{
		{ID: "peinado", Name: "Peinado", PriceCents: 20000, Duration: "30 min", DurationMinutes: 30},
	}

	if _, ok := svc.Start(context.Background(), yinIn); !ok {
		t.Fatal("yin debería arrancar")
	}
	if _, ok := svc.Start(context.Background(), mariaIn); !ok {
		t.Fatal("maria debería arrancar")
	}

	// maria tiene un solo servicio: su conversación ya está en el paso de días.
	if answer := step(t, svc, mariaIn, "1"); !strings.Contains(answer, "Horarios libres") {
		t.Fatalf("maria debería estar eligiendo hora: %q", answer)
	}

	// yin sigue en el paso de servicios, intacta.
	if answer := step(t, svc, yinIn, "1"); !strings.Contains(answer, "día") {
		t.Fatalf("yin debería seguir en su propio paso: %q", answer)
	}
}

// La cita se crea siempre para el negocio de la conversación.
func TestLaCitaSeCreaParaElNegocioCorrecto(t *testing.T) {
	svc, booker, _ := newFixture(t)

	in := baseInput("quiero una cita")
	in.Business = business.Business{ID: maria, Slug: maria, Name: "Salón María", Timezone: "America/Mexico_City"}
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "1")
	step(t, svc, in, "1")
	step(t, svc, in, "sí")

	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	if booker.created[0].BusinessID != maria {
		t.Errorf("la cita debería ser de %s, es de %s", maria, booker.created[0].BusinessID)
	}
}

// --- errores del motor ------------------------------------------------------

// Un fallo del motor devuelve al cliente al camino de siempre y deja subir el
// error para que el handler lo registre.
func TestFalloDelMotorCaeAlFallback(t *testing.T) {
	svc, booker, _ := newFixture(t)
	boom := errors.New("la base no responde")

	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	if _, ok := svc.Start(context.Background(), in); !ok {
		t.Fatal("la conversación debería arrancar: los datos del negocio están")
	}

	booker.slotsErr = boom
	in.Text = "1"
	out, err := svc.Handle(context.Background(), in)
	if !out.Handled {
		t.Fatal("debería atender el mensaje aunque el motor falle")
	}
	if out.Reply != fallback {
		t.Errorf("el cliente debería recibir el fallback, recibió: %q", out.Reply)
	}
	if !out.GaveUp {
		t.Error("debería marcarse como abandono para poder distinguirlo en el log")
	}
	if !errors.Is(err, boom) {
		t.Errorf("el error debería subir para poder registrarlo, subió: %v", err)
	}
	if out, _ := svc.Handle(context.Background(), baseInput("hola")); out.Handled {
		t.Error("tras el fallo no debería quedar conversación abierta")
	}
}

func TestFalloAlCrearCaeAlFallback(t *testing.T) {
	svc, booker, _ := newFixture(t)
	boom := errors.New("la base no responde")

	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "1")
	step(t, svc, in, "1")

	booker.createErr = boom
	in.Text = "sí"
	out, err := svc.Handle(context.Background(), in)
	if !out.Handled || out.Reply != fallback {
		t.Fatalf("el cliente debería recibir el fallback: handled=%v answer=%q", out.Handled, out.Reply)
	}
	if out.Appointment != nil {
		t.Error("un fallo al crear no debe reportar cita creada")
	}
	if !errors.Is(err, boom) {
		t.Errorf("el error debería subir, subió: %v", err)
	}
}

// --- Outcome: lo que alimenta el log operativo ------------------------------

/*
 * El Outcome tiene que contar el recorrido paso a paso.
 *
 * Es de lo que sale la traza del piloto: sin Step y Next no se puede saber en
 * qué punto abandona la gente.
 */
func TestOutcomeSigueLosPasos(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"

	out, started := svc.Start(context.Background(), in)
	if !started || out.Next != StepService {
		t.Fatalf("Start debería dejar al cliente en %q, dejó %q", StepService, out.Next)
	}

	cases := []struct {
		text string
		step Step
		next Step
	}{
		{"1", StepService, StepDay},
		{"1", StepDay, StepSlot},
		{"1", StepSlot, StepConfirm},
	}

	for _, tc := range cases {
		in.Text = tc.text
		out, err := svc.Handle(context.Background(), in)
		if err != nil {
			t.Fatalf("Handle(%q): %v", tc.text, err)
		}
		if out.Step != tc.step || out.Next != tc.next {
			t.Errorf("con %q se esperaba step=%q next=%q, se obtuvo step=%q next=%q",
				tc.text, tc.step, tc.next, out.Step, out.Next)
		}
		if out.GaveUp {
			t.Errorf("con %q no debería marcarse abandono", tc.text)
		}
	}

	// La confirmación cierra la conversación y reporta la cita.
	in.Text = "sí"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.Step != StepConfirm || out.Next != "" {
		t.Errorf("confirmar debería cerrar la conversación: step=%q next=%q", out.Step, out.Next)
	}
	if out.Appointment == nil {
		t.Fatal("el Outcome debería llevar la cita creada")
	}
	if out.Appointment.BusinessID != yin || out.Appointment.ServiceID != "corte" {
		t.Errorf("la cita reportada no coincide: %+v", out.Appointment)
	}
	if out.GaveUp {
		t.Error("una reserva completada no es un abandono")
	}
}

// Agotar los intentos se marca como abandono, no como éxito.
func TestOutcomeMarcaElAbandono(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	svc.Start(context.Background(), in)

	step(t, svc, in, "no entiendo")
	step(t, svc, in, "sigo sin entender")

	in.Text = "ni idea"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if !out.GaveUp {
		t.Error("agotar los intentos debería marcarse como abandono")
	}
	if out.Reply != fallback {
		t.Errorf("debería devolver el fallback: %q", out.Reply)
	}
	if out.Next != "" {
		t.Errorf("el abandono cierra la conversación, next=%q", out.Next)
	}
	if out.Appointment != nil {
		t.Error("un abandono no crea cita")
	}
}

// Cancelar no es abandono: el cliente decidió, no se rindió el bot.
func TestOutcomeCancelarNoEsAbandono(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	svc.Start(context.Background(), in)

	in.Text = "cancelar"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.GaveUp {
		t.Error("cancelar es decisión del cliente, no un abandono del bot")
	}
	if out.Step != StepService {
		t.Errorf("debería registrar el paso en el que se canceló, registró %q", out.Step)
	}
}
