package conversation

import (
	"context"
	"strings"
	"testing"
	"time"
)

/*
 * Lo que sobrevive de un mensaje que llegó demasiado pronto.
 *
 * fill va en orden y se para en el primer campo que no puede resolver, así que
 * un mensaje puede traer un dato bueno de un campo posterior y morir antes de
 * que nadie lo mire. "hoy tienes chance" no dice qué servicio, pero el "hoy" es
 * información válida y el cliente no debería tener que repetirla.
 *
 * El reloj se para el lunes 2 de marzo de 2026 a las 08:00, para que "hoy" sea
 * un día que el negocio abre: con el domingo del resto del paquete, "hoy" no
 * resolvería y el caso no probaría nada.
 */
func enLunes(t *testing.T) (*Service, *fakeBooker, Input) {
	t.Helper()

	svc, booker, loc := newFixture(t)
	svc.now = func() time.Time { return time.Date(2026, 3, 2, 8, 0, 0, 0, loc) }

	in := repairInput("quiero una cita")
	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}
	if !strings.Contains(out.Reply, "¿Qué servicio quieres?") {
		t.Fatalf("debería empezar preguntando el servicio: %q", out.Reply)
	}
	return svc, booker, in
}

// estado lee el estado guardado, que es donde vive Pending.
func estado(t *testing.T, svc *Service, in Input) State {
	t.Helper()

	state, ok, err := svc.store.Get(context.Background(), in.Business.ID, in.Phone)
	if err != nil {
		t.Fatalf("no se pudo leer el estado: %v", err)
	}
	if !ok {
		t.Fatal("debería haber una conversación abierta")
	}
	return state
}

// --- 1 y 2. el caso real ----------------------------------------------------

/*
 * El caso que motivó el arreglo. El mensaje no dice qué servicio y se sigue
 * preguntando por él, pero el "hoy" ya no se tira.
 */
func TestPendingConservaElDiaAunqueFalteElServicio(t *testing.T) {
	svc, booker, in := enLunes(t)

	reply := step(t, svc, in, "hoy tienes chance")
	if !strings.Contains(reply, "No entendí cuál") {
		t.Fatalf("debería seguir pidiendo el servicio: %q", reply)
	}
	if pending := estado(t, svc, in).Pending; pending == "" {
		t.Fatal("el mensaje traía un día válido: debería haberse conservado")
	}

	// Y al decir el servicio, el día ya no se pregunta: se ofrecen las horas
	// del día que el cliente había dicho.
	reply = step(t, svc, in, "Corte moderno")
	if strings.Contains(reply, "¿Qué día te viene bien?") {
		t.Fatalf("el día ya se había dicho: no debería volver a preguntarse: %q", reply)
	}
	exigeContiene(t, reply, "Horarios libres el lunes 2 de marzo")
	exigeSinCitas(t, booker)
}

// --- 3 y 4. día y hora en el mismo mensaje ----------------------------------

func TestPendingConservaDiaYHora(t *testing.T) {
	svc, booker, in := enLunes(t)

	reply := step(t, svc, in, "mañana como a las 10")
	if !strings.Contains(reply, "No entendí cuál") {
		t.Fatalf("debería seguir pidiendo el servicio: %q", reply)
	}
	exigeContiene(t, estado(t, svc, in).Pending, "10")

	// Los dos datos se reutilizan: la reserva queda completa de un tirón.
	reply = step(t, svc, in, "Corte moderno")
	exigeContiene(t, reply, "Confirmo tu cita", "Corte moderno", "martes 3 de marzo", "10:00")
	exigeSinCitas(t, booker)

	// Consumido, Pending se limpia: no puede volver a aplicarse.
	if pending := estado(t, svc, in).Pending; pending != "" {
		t.Errorf("Pending debería limpiarse al consumirse, quedó %q", pending)
	}
}

// --- 5. el ruido no se guarda -----------------------------------------------

/*
 * La otra mitad del caso real. Sin día ni hora reconocibles no hay nada que
 * conservar, y guardarlo por si acaso llenaría Pending de texto que luego
 * compite con lo que el cliente diga después.
 */
func TestPendingNoGuardaRuido(t *testing.T) {
	svc, _, in := enLunes(t)

	frases := []string{
		"tienes chance para darme una vuelta",
		"no sé",
		"hola qué tal",
	}

	for _, frase := range frases {
		t.Run(frase, func(t *testing.T) {
			svc, _, in := enLunes(t)
			step(t, svc, in, frase)
			if pending := estado(t, svc, in).Pending; pending != "" {
				t.Errorf("no traía día ni hora: no debería guardarse, quedó %q", pending)
			}
		})
	}

	// Y el ruido tampoco desplaza a lo bueno que ya estaba guardado.
	step(t, svc, in, "hoy tienes chance")
	bueno := estado(t, svc, in).Pending
	step(t, svc, in, "tienes chance para darme una vuelta")
	if got := estado(t, svc, in).Pending; got != bueno {
		t.Errorf("el ruido no puede desplazar al mensaje bueno: %q -> %q", bueno, got)
	}
}

// --- 6. los números no se propagan ------------------------------------------

/*
 * Un número suelto es la opción de la lista que se acaba de enseñar y nada más.
 * Guardarlo dejaría que el "3" con el que se elige el servicio eligiera también
 * el día tres, en cuanto el cliente contestara algo que no se entiende.
 */
func TestPendingNoPropagaNumerosSueltos(t *testing.T) {
	svc, booker, in := enLunes(t)

	reply := step(t, svc, in, "3")
	exigeContiene(t, reply, "¿Qué día te viene bien?")
	if pending := estado(t, svc, in).Pending; pending != "" {
		t.Fatalf("un número suelto no debería conservarse, quedó %q", pending)
	}

	// Con Pending vacío, una respuesta que no se entiende vuelve a preguntar el
	// día en vez de elegir el tercero por su cuenta.
	reply = step(t, svc, in, "no sé")
	exigeContiene(t, reply, "No entendí qué día")
	if strings.Contains(reply, "Horarios libres") {
		t.Fatalf("el 3 del paso anterior no puede elegir el día: %q", reply)
	}

	state := estado(t, svc, in)
	if !state.Day.IsZero() {
		t.Errorf("no debería haberse elegido ningún día, se eligió %s", state.Day)
	}
	exigeSinCitas(t, booker)
}

// --- 7. una corrección explícita manda sobre lo viejo -----------------------

func TestPendingViejoNoPisaUnaCorreccion(t *testing.T) {
	svc, booker, in := enLunes(t)

	step(t, svc, in, "mañana como a las 10")
	exigeContiene(t, step(t, svc, in, "Corte moderno"), "Confirmo tu cita", "martes 3 de marzo", "10:00")

	// La corrección cambia el día; la hora del mensaje viejo no puede colarse
	// para rellenar el hueco que la corrección acaba de abrir.
	reply := step(t, svc, in, "mejor el miércoles")
	exigeContiene(t, reply, "miércoles 4 de marzo", "Horarios libres")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("la hora vieja no puede rellenar la corrección: %q", reply)
	}
	/*
	 * Lo que quede guardado es la corrección misma, no el mensaje de antes: las
	 * 10:00 no pueden resucitar. Lo que se guarda ahora es información nueva,
	 * que es justo lo que Pending existe para conservar.
	 */
	if pending := estado(t, svc, in).Pending; strings.Contains(pending, "10") {
		t.Errorf("el mensaje viejo con la hora debería haberse tirado, quedó %q", pending)
	}

	// Ni siquiera si el mensaje siguiente no se entiende.
	reply = step(t, svc, in, "no sé")
	if strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("no puede confirmar una hora que nadie ha vuelto a dar: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- 8. el día conservado está cerrado --------------------------------------

/*
 * El día viajó en Pending y resulta que el negocio no abre ese día. La
 * explicación tiene que salir igual: la fuente del dato no cambia lo que se le
 * dice al cliente.
 */
func TestPendingConDiaCerradoSeExplica(t *testing.T) {
	svc, booker, in := enLunes(t)

	step(t, svc, in, "el sábado tienes chance")
	if pending := estado(t, svc, in).Pending; pending == "" {
		t.Fatal("el sábado es un día reconocible: debería conservarse")
	}

	reply := step(t, svc, in, "Corte moderno")
	exigeContiene(t, reply, "No abrimos el sábado", "lunes 2 de marzo")
	if strings.Contains(reply, "No entendí") {
		t.Fatalf("el día se entendió: está cerrado, que no es lo mismo: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// --- 9. aislamiento entre negocios ------------------------------------------

// Pending vive en el estado, y el estado está atado a (negocio, teléfono). El
// mismo teléfono escribiendo a otro negocio no ve nada de esto.
func TestPendingNoCruzaNegocios(t *testing.T) {
	svc, _, in := enLunes(t)

	step(t, svc, in, "hoy tienes chance")
	if estado(t, svc, in).Pending == "" {
		t.Fatal("debería haberse conservado el día")
	}

	otro := in
	otro.Business.ID = maria
	otro.Business.Slug = maria
	otro.Text = "Corte moderno"

	out, err := svc.Handle(context.Background(), otro)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.Handled {
		t.Fatalf("el otro negocio no tiene conversación abierta: %q", out.Reply)
	}

	// Y la del primero sigue intacta.
	if estado(t, svc, in).Pending == "" {
		t.Error("la conversación del primer negocio no debería haberse tocado")
	}
}

// --- unidad -----------------------------------------------------------------

// carriesLaterField es puro: decide solo por la forma del texto.
func TestCarriesLaterField(t *testing.T) {
	// Lunes 2 de marzo de 2026, igual que el resto del archivo.
	now := time.Date(2026, 3, 2, 8, 0, 0, 0, time.UTC)

	cases := []struct {
		text string
		want bool
	}{
		{"hoy tienes chance", true},
		{"mañana como a las 10", true},
		{"el sábado tienes chance", true},
		{"pasado mañana", true},
		{"viernes 4", true},
		{"a las 10", true},
		{"10:30", true},

		{"tienes chance para darme una vuelta", false},
		{"no sé", false},
		{"hola", false},
		{"", false},
		{"3", false},
		// Un precio no es una hora: 120 no cabe en un reloj.
		{"el de 120", false},
	}

	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			if got := carriesLaterField(c.text, now); got != c.want {
				t.Errorf("carriesLaterField(%q) = %v, se esperaba %v", c.text, got, c.want)
			}
		})
	}
}
