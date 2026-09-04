package conversation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Varios campos en un mismo mensaje.
 *
 * El reloj del fixture está detenido el domingo 1 de marzo de 2026, en
 * America/Mexico_City. Los días abiertos que se ofrecen son lunes 2, martes 3,
 * miércoles 4, jueves 5 y viernes 6; el fin de semana el negocio cierra.
 */

func multiInput(t *testing.T, text string) Input {
	t.Helper()
	in := baseInput(text)
	in.ProfileName = "Ana"
	in.Services = []business.Service{
		{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, DurationMinutes: 30},
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, DurationMinutes: 30},
		{ID: "corte-barba", Name: "Barba y corte", PriceCents: 18000, DurationMinutes: 30},
	}
	return in
}

// --- servicio + fecha -------------------------------------------------------

func TestServicioYFechaEnUnMensaje(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := multiInput(t, "quiero corte moderno mañana")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	// Con servicio y día resueltos, lo que falta es la hora.
	if out.Next != StepSlot {
		t.Fatalf("debería saltar directo a la hora, está en %q", out.Next)
	}
	if !strings.Contains(out.Reply, "08:00") {
		t.Fatalf("debería ofrecer los horarios del lunes: %q", out.Reply)
	}
	if len(booker.created) != 0 {
		t.Fatal("no se crea nada antes de confirmar")
	}

	confirm := step(t, svc, in, "1")
	if !strings.Contains(confirm, "Corte moderno") || !strings.Contains(confirm, "lunes 2 de marzo") {
		t.Fatalf("debería confirmar servicio y día del primer mensaje: %q", confirm)
	}
}

// --- servicio + fecha + hora exacta -----------------------------------------

func TestLosTresCamposEnUnMensaje(t *testing.T) {
	svc, booker, loc := newFixture(t)
	in := multiInput(t, "corte moderno el martes a las 10:00")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if out.Next != StepConfirm {
		t.Fatalf("con los tres campos debería ir a confirmar, está en %q", out.Next)
	}
	if !strings.Contains(out.Reply, "Corte moderno") ||
		!strings.Contains(out.Reply, "martes 3 de marzo") ||
		!strings.Contains(out.Reply, "10:00") {
		t.Fatalf("la confirmación debería recoger los tres campos: %q", out.Reply)
	}
	if len(booker.created) != 0 {
		t.Fatal("ni con los tres campos se crea antes de confirmar")
	}

	step(t, svc, in, "sí")
	if len(booker.created) != 1 {
		t.Fatalf("debería crearse exactamente una cita, se crearon %d", len(booker.created))
	}
	got := booker.created[0]
	if got.ServiceID != "corte-moderno" {
		t.Errorf("servicio esperado corte-moderno, se obtuvo %q", got.ServiceID)
	}
	if want := time.Date(2026, 3, 3, 10, 0, 0, 0, loc); !got.StartsAt.Equal(want) {
		t.Errorf("hora esperada %s, se obtuvo %s", want, got.StartsAt)
	}
}

// --- servicio + fecha + hora aproximada -------------------------------------

func TestLosTresCamposConHoraAproximada(t *testing.T) {
	svc, booker, loc := newFixture(t)
	booker.step = 45 // huecos en 08:00, 08:45, 09:30, 10:15…

	in := multiInput(t, "quiero barba y corte pasado mañana como a las 10")
	in.Services = []business.Service{
		{ID: "corte-barba", Name: "Barba y corte", PriceCents: 18000, DurationMinutes: 45},
	}

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if out.Next != StepConfirm {
		t.Fatalf("debería llegar a confirmar: %q", out.Next)
	}
	if !strings.Contains(out.Reply, "Lo más cercano") || !strings.Contains(out.Reply, "10:15") {
		t.Fatalf("debería avisar de la aproximación y proponer 10:15: %q", out.Reply)
	}
	// Pasado mañana del domingo 1 es el martes 3.
	if !strings.Contains(out.Reply, "martes 3 de marzo") {
		t.Fatalf("pasado mañana es el martes 3: %q", out.Reply)
	}
	if len(booker.created) != 0 {
		t.Fatal("una hora aproximada tampoco crea antes de confirmar")
	}

	step(t, svc, in, "dale")
	if len(booker.created) != 1 {
		t.Fatalf("debería crearse una cita, se crearon %d", len(booker.created))
	}
	if want := time.Date(2026, 3, 3, 10, 15, 0, 0, loc); !booker.created[0].StartsAt.Equal(want) {
		t.Errorf("debería reservar el hueco propuesto %s, reservó %s", want, booker.created[0].StartsAt)
	}
}

// --- conservar lo que sí se entendió ----------------------------------------

/*
 * Servicio válido y fecha imposible.
 *
 * El sábado el negocio cierra, así que no está entre los días ofrecidos. El
 * servicio no se tira: se pregunta solo por la fecha.
 */
func TestFechaCerradaConservaElServicio(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := multiInput(t, "corte moderno el sábado")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if out.Next != StepDay {
		t.Fatalf("debería quedarse pidiendo la fecha, está en %q", out.Next)
	}
	if strings.Contains(out.Reply, "servicio") {
		t.Errorf("no debería volver a preguntar el servicio: %q", out.Reply)
	}
	if !strings.Contains(out.Reply, "lunes 2 de marzo") {
		t.Fatalf("debería ofrecer los días abiertos: %q", out.Reply)
	}

	// Y al dar una fecha válida, el servicio sigue siendo el de antes.
	step(t, svc, in, "martes")
	if confirm := step(t, svc, in, "1"); !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("el servicio del primer mensaje debería conservarse: %q", confirm)
	}
}

/*
 * La hora del mensaje original también sobrevive.
 *
 * "corte moderno el sábado a las 10" trae los tres campos pero el sábado está
 * cerrado. Al responder "martes", la hora ya no hace falta pedirla.
 */
func TestLaHoraSobreviveAUnaFechaCerrada(t *testing.T) {
	svc, _, loc := newFixture(t)
	in := multiInput(t, "corte moderno el sábado a las 10:00")

	out, _ := svc.Start(context.Background(), in)
	if out.Next != StepDay {
		t.Fatalf("debería pedir otra fecha: %q", out.Next)
	}

	confirm := step(t, svc, in, "martes")
	if !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("con la hora recordada debería ir directo a confirmar: %q", confirm)
	}
	if !strings.Contains(confirm, "10:00") {
		t.Fatalf("debería recordar la hora del primer mensaje: %q", confirm)
	}

	svcOut := step(t, svc, in, "confirmo")
	if !strings.Contains(svcOut, "Ana") {
		t.Fatalf("debería confirmar: %q", svcOut)
	}
	_ = loc
}

// Fecha válida y hora que no existe: se conserva la fecha y se pide la hora.
func TestHoraInvalidaConservaLaFecha(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := multiInput(t, "corte moderno el martes a las 22:00")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if out.Next != StepSlot {
		t.Fatalf("debería quedarse pidiendo la hora, está en %q", out.Next)
	}
	if !strings.Contains(out.Reply, "Horarios libres el martes 3") {
		t.Fatalf("debería conservar el martes y ofrecer sus horas: %q", out.Reply)
	}
}

/*
 * Servicio ambiguo con fecha buena.
 *
 * "corte" encaja con los tres. Se pregunta solo por el servicio, y el día que
 * venía en el mismo mensaje se aprovecha en cuanto se resuelve la duda.
 */
func TestServicioAmbiguoConservaLaFecha(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := multiInput(t, "quiero corte el martes")

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if out.Next != StepService {
		t.Fatalf("debería preguntar por el servicio, está en %q", out.Next)
	}
	if !strings.Contains(out.Reply, "¿Cuál de estos?") {
		t.Fatalf("debería pedir aclaración: %q", out.Reply)
	}
	if len(booker.created) != 0 {
		t.Fatal("una aclaración no crea nada")
	}

	// Al aclarar el servicio, el martes ya no se vuelve a preguntar.
	answer := step(t, svc, in, "moderno")
	if !strings.Contains(answer, "Horarios libres el martes 3") {
		t.Fatalf("debería recordar el martes del primer mensaje: %q", answer)
	}
}

// --- lo de siempre sigue funcionando ----------------------------------------

// Un mensaje con un solo campo se comporta como en V1.1.
func TestUnSoloCampoSigueFuncionando(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := multiInput(t, "quiero una cita")

	out, _ := svc.Start(context.Background(), in)
	if out.Next != StepService {
		t.Fatalf("sin datos debería preguntar el servicio: %q", out.Next)
	}
	if !strings.Contains(out.Reply, "Con gusto") {
		t.Fatalf("debería ser la pregunta de bienvenida: %q", out.Reply)
	}

	if answer := step(t, svc, in, "el moderno"); !strings.Contains(answer, "día") {
		t.Fatalf("debería avanzar al día: %q", answer)
	}
	if answer := step(t, svc, in, "mañana"); !strings.Contains(answer, "08:00") {
		t.Fatalf("debería avanzar a la hora: %q", answer)
	}
	if confirm := step(t, svc, in, "1"); !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("debería llegar a confirmar: %q", confirm)
	}
}

/*
 * El flujo puramente numérico de V1.0 no puede haberse roto.
 *
 * Es la comprobación de que un "1" sigue respondiendo solo a la pregunta que se
 * acaba de hacer, y no rellena de golpe servicio, día y hora.
 */
func TestFlujoNumericoIntacto(t *testing.T) {
	svc, booker, loc := newFixture(t)
	in := multiInput(t, "quiero una cita")

	out, _ := svc.Start(context.Background(), in)
	if out.Next != StepService {
		t.Fatalf("debería empezar por el servicio: %q", out.Next)
	}

	if answer := step(t, svc, in, "2"); !strings.Contains(answer, "¿Qué día") {
		t.Fatalf("el 2 elige servicio y pasa al día: %q", answer)
	}
	if answer := step(t, svc, in, "1"); !strings.Contains(answer, "Horarios libres el lunes 2") {
		t.Fatalf("el 1 elige día y pasa a la hora: %q", answer)
	}
	confirm := step(t, svc, in, "1")
	if !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("el 1 elige hora y pasa a confirmar: %q", confirm)
	}
	if !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("el servicio debería ser el 2 de la lista: %q", confirm)
	}
	if len(booker.created) != 0 {
		t.Fatal("no se crea nada antes de confirmar")
	}

	step(t, svc, in, "sí")
	if len(booker.created) != 1 {
		t.Fatalf("debería crearse exactamente una cita, se crearon %d", len(booker.created))
	}
	if want := time.Date(2026, 3, 2, 8, 0, 0, 0, loc); !booker.created[0].StartsAt.Equal(want) {
		t.Errorf("hora esperada %s, se obtuvo %s", want, booker.created[0].StartsAt)
	}
}

// Cancelar sigue funcionando aunque el primer mensaje trajera varios campos.
func TestCancelarTrasMensajeMultiCampo(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := multiInput(t, "corte moderno el martes a las 10:00")

	svc.Start(context.Background(), in)
	if answer := step(t, svc, in, "cancelar"); !strings.Contains(answer, "cancelé") {
		t.Fatalf("debería cancelar: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Error("cancelar no crea nada")
	}
}

// Y el aislamiento por negocio se mantiene con mensajes multi-campo.
func TestMultiCampoRespetaElNegocio(t *testing.T) {
	svc, booker, _ := newFixture(t)

	in := multiInput(t, "corte moderno el martes a las 10:00")
	in.Business = business.Business{
		ID: maria, Slug: maria, Name: "Salón María", Timezone: "America/Mexico_City",
	}

	svc.Start(context.Background(), in)
	step(t, svc, in, "sí")

	if len(booker.created) != 1 {
		t.Fatalf("debería crearse una cita, se crearon %d", len(booker.created))
	}
	if booker.created[0].BusinessID != maria {
		t.Errorf("la cita debería ser de %s, es de %s", maria, booker.created[0].BusinessID)
	}
}
