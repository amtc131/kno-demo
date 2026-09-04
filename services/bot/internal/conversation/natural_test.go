package conversation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Natural Input dentro del flujo.
 *
 * Los resolvers se prueban frase a frase en resolve_test.go. Aquí se comprueba
 * que están conectados a la máquina de estados y —lo que más importa— que
 * responder con lenguaje natural no salta ningún paso: la cita sigue sin
 * existir hasta que el cliente confirma.
 *
 * El reloj del fixture está detenido el domingo 1 de marzo de 2026, así que
 * "mañana" es el lunes 2, el primer día abierto que se ofrece.
 */

func catalogoDosServicios() []business.Service {
	return []business.Service{
		{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, Duration: "30 min", DurationMinutes: 30},
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, Duration: "30 min", DurationMinutes: 30},
	}
}

// Una reserva entera sin escribir un solo número.
func TestReservaNaturalSinNumeros(t *testing.T) {
	svc, booker, loc := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"
	in.Services = catalogoDosServicios()

	if _, started := svc.Start(context.Background(), in); !started {
		t.Fatal("la conversación debería arrancar")
	}

	if answer := step(t, svc, in, "el moderno"); !strings.Contains(answer, "lunes 2 de marzo") {
		t.Fatalf("debería aceptar el servicio por su palabra distintiva: %q", answer)
	}
	if answer := step(t, svc, in, "el lunes"); !strings.Contains(answer, "08:00") {
		t.Fatalf("debería aceptar el día por su nombre: %q", answer)
	}

	confirm := step(t, svc, in, "a las 9:30")
	if !strings.Contains(confirm, "09:30") || !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("debería aceptar la hora exacta y pedir confirmación: %q", confirm)
	}
	if !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("debería confirmar el servicio elegido: %q", confirm)
	}

	// Nada creado hasta el sí.
	if len(booker.created) != 0 {
		t.Fatalf("no debería existir cita antes de confirmar: %+v", booker.created)
	}

	if done := step(t, svc, in, "confirmar"); !strings.Contains(done, "Ana") {
		t.Fatalf("debería confirmar: %q", done)
	}
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	got := booker.created[0]
	if got.ServiceID != "corte-moderno" {
		t.Errorf("servicio esperado corte-moderno, se obtuvo %q", got.ServiceID)
	}
	if want := time.Date(2026, 3, 2, 9, 30, 0, 0, loc); !got.StartsAt.Equal(want) {
		t.Errorf("hora esperada %s, se obtuvo %s", want, got.StartsAt)
	}
}

// El servicio ambiguo vuelve a preguntar con los candidatos, y solo con ellos.
func TestServicioAmbiguoPreguntaSoloLosCandidatos(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"
	in.Services = append(catalogoDosServicios(),
		business.Service{ID: "tinte", Name: "Tinte", PriceCents: 45000, DurationMinutes: 30})

	svc.Start(context.Background(), in)

	answer := step(t, svc, in, "corte")
	if !strings.Contains(answer, "¿Cuál de estos?") {
		t.Fatalf("debería pedir aclaración: %q", answer)
	}
	if !strings.Contains(answer, "Corte de cabello básico") || !strings.Contains(answer, "Corte moderno") {
		t.Errorf("debería listar los dos candidatos: %q", answer)
	}
	if strings.Contains(answer, "Tinte") {
		t.Errorf("no debería listar servicios que no encajan: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Error("pedir una aclaración no crea nada")
	}

	// El número responde contra la lista reducida: 2 = Corte moderno.
	if answer := step(t, svc, in, "2"); !strings.Contains(answer, "día") {
		t.Fatalf("debería avanzar al día: %q", answer)
	}
	step(t, svc, in, "1")
	if confirm := step(t, svc, in, "1"); !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("el 2 debía señalar al candidato de la lista reducida: %q", confirm)
	}
}

func TestServicioPorPrecioEnElFlujo(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"
	in.Services = catalogoDosServicios()

	svc.Start(context.Background(), in)
	if answer := step(t, svc, in, "el de 120"); !strings.Contains(answer, "día") {
		t.Fatalf("debería resolver por precio y avanzar: %q", answer)
	}
	step(t, svc, in, "1")
	if confirm := step(t, svc, in, "1"); !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("$120 es el Corte moderno: %q", confirm)
	}
}

func TestDiaManana(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	if answer := step(t, svc, in, "mañana"); !strings.Contains(answer, "08:00") {
		t.Fatalf("mañana es el lunes 2 y debería ofrecer sus horarios: %q", answer)
	}
}

func TestDiaPorNombreEnElFlujo(t *testing.T) {
	svc, _, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	if answer := step(t, svc, in, "el martes"); !strings.Contains(answer, "martes 3") {
		t.Fatalf("debería elegir el martes: %q", answer)
	}
}

/*
 * Hora aproximada.
 *
 * Con un servicio de 45 minutos los huecos caen en 08:00, 08:45, 09:30, 10:15…
 * "como a las 10" no coincide con ninguno, así que se propone el más cercano
 * —10:15— y se dice que es una aproximación. La cita sigue sin existir.
 */
func TestHoraAproximadaProponeYSigueConfirmando(t *testing.T) {
	svc, booker, loc := newFixture(t)
	booker.step = 45

	in := baseInput("quiero una cita")
	in.ProfileName = "Ana"
	in.Services = []business.Service{
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, DurationMinutes: 45},
	}

	svc.Start(context.Background(), in)
	step(t, svc, in, "1")

	confirm := step(t, svc, in, "como a las 10")
	if !strings.Contains(confirm, "Lo más cercano") {
		t.Fatalf("debería avisar de que es una aproximación: %q", confirm)
	}
	if !strings.Contains(confirm, "10:15") {
		t.Fatalf("debería proponer el hueco más cercano: %q", confirm)
	}
	if !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("una hora aproximada no salta la confirmación: %q", confirm)
	}
	if len(booker.created) != 0 {
		t.Fatal("una aproximación no puede crear la cita")
	}

	step(t, svc, in, "va")
	if len(booker.created) != 1 {
		t.Fatalf("debería crearse tras confirmar, se crearon %d", len(booker.created))
	}
	if want := time.Date(2026, 3, 2, 10, 15, 0, 0, loc); !booker.created[0].StartsAt.Equal(want) {
		t.Errorf("debería reservar el hueco propuesto %s, reservó %s", want, booker.created[0].StartsAt)
	}
}

// Una entrada que no se entiende conserva el estado: se sigue en el mismo paso.
func TestEntradaInvalidaConservaElEstado(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)

	in.Text = "cuando sea"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.Step != StepDay || out.Next != StepDay {
		t.Fatalf("debería seguir en el paso de día: step=%q next=%q", out.Step, out.Next)
	}
	if out.Appointment != nil || len(booker.created) != 0 {
		t.Error("no debería crear nada")
	}

	// Y desde ahí se continúa con normalidad.
	if answer := step(t, svc, in, "mañana"); !strings.Contains(answer, "08:00") {
		t.Errorf("debería poder continuar: %q", answer)
	}
}

// Las confirmaciones que la gente escribe de verdad.
func TestConfirmacionesNaturales(t *testing.T) {
	for _, palabra := range []string{"sí", "si", "confirmo", "confirmar", "dale", "va", "claro", "perfecto"} {
		t.Run(palabra, func(t *testing.T) {
			svc, booker, _ := newFixture(t)
			in := baseInput("quiero una cita")
			in.Services = in.Services[:1]
			in.ProfileName = "Ana"

			svc.Start(context.Background(), in)
			step(t, svc, in, "1")
			step(t, svc, in, "1")

			if done := step(t, svc, in, palabra); !strings.Contains(done, "Ana") {
				t.Fatalf("%q debería confirmar: %q", palabra, done)
			}
			if len(booker.created) != 1 {
				t.Errorf("%q debería crear la cita", palabra)
			}
		})
	}
}

// Natural Input no puede colarse por delante de la confirmación.
func TestNaturalNoSaltaLaConfirmacion(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "mañana")
	confirm := step(t, svc, in, "a las 8")

	if !strings.Contains(confirm, "Confirmo") {
		t.Fatalf("debería pedir confirmación: %q", confirm)
	}
	if len(booker.created) != 0 {
		t.Fatal("elegir la hora en lenguaje natural no crea la cita")
	}

	// Y un "no" en ese punto sigue cancelando.
	if answer := step(t, svc, in, "no"); !strings.Contains(answer, "no agendé") {
		t.Fatalf("debería poder rechazar: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Error("rechazar no crea nada")
	}
}

// Cancelar sigue funcionando con Natural Input por medio.
func TestCancelarTrasEntradaNatural(t *testing.T) {
	svc, booker, _ := newFixture(t)
	in := baseInput("quiero una cita")
	in.Services = in.Services[:1]
	in.ProfileName = "Ana"

	svc.Start(context.Background(), in)
	step(t, svc, in, "mañana")

	if answer := step(t, svc, in, "cancelar"); !strings.Contains(answer, "cancelé") {
		t.Fatalf("debería cancelar: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Error("cancelar no crea nada")
	}
}
