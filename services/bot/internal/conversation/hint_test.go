package conversation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * El fallback al intérprete, visto desde la conversación.
 *
 * Aquí no hay ningún modelo: fakeHinter devuelve lo que el test quiera y cuenta
 * cuántas veces se le preguntó. Lo que se prueba es exactamente eso —cuándo se
 * pregunta y cuándo no— y qué pasa con la respuesta, que es lo que decide este
 * paquete. Que un 429 se reintente o que una confianza baja se descarte es del
 * adaptador, y se prueba en internal/whatsapp.
 *
 * El reloj se para el lunes 2 de marzo de 2026 a las 08:00, igual que en
 * pending_test.go: "hoy" tiene que caer en un día que el negocio abre.
 */

type fakeHinter struct {
	calls  int
	hints  Hints
	result HintResult
}

func (f *fakeHinter) Hints(_ context.Context, _ string) (Hints, HintResult) {
	f.calls++
	return f.hints, f.result
}

// hinterDe devuelve un Hinter que siempre propone las mismas pistas.
func hinterDe(service, day string) *fakeHinter {
	return &fakeHinter{hints: Hints{Service: service, Day: day}, result: HintDelivered}
}

// sinPistas imita al intérprete que responde y no aporta nada. El motivo
// concreto —confianza baja, intención ajena, timeout— lo decide el adaptador y
// se prueba allí; aquí lo que importa es que la conversación siga igual.
func sinPistas() *fakeHinter { return &fakeHinter{result: HintLowConfidence} }

/*
 * conHinter abre una conversación en el paso del servicio, con el intérprete
 * que le pasen. Con nil, es la conversación de siempre.
 */
func conHinter(t *testing.T, hinter Hinter) (*Service, *fakeBooker, Input) {
	t.Helper()

	svc, booker, loc := newFixture(t)
	svc.hinter = hinter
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

// --- 1, 11, 12, 13 y 14. cuándo NO se pregunta ------------------------------

/*
 * Todo lo que los resolvers entienden se responde sin salir del proceso.
 *
 * Es la garantía de coste y de latencia, y la misma que ya rige el fast path
 * del matcher: el modelo solo entra donde antes había un "no te entendí".
 */
func TestHinterNoSeLlamaCuandoElDeterministaEntiende(t *testing.T) {
	cases := []struct {
		name  string
		antes []string
		texto string
	}{
		{"número de la lista", nil, "1"},
		{"nombre del servicio", nil, "Corte moderno"},
		{"número fuera de rango", nil, "9"},
		{"día con nombre", []string{"Corte moderno"}, "mañana"},
		{"hora escrita", []string{"Corte moderno", "1"}, "10:00"},
		{"cancelación explícita", nil, "cancelar"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := hinterDe("corte moderno", "hoy")
			svc, _, in := conHinter(t, spy)

			for _, previo := range c.antes {
				step(t, svc, in, previo)
			}
			step(t, svc, in, c.texto)

			if spy.calls != 0 {
				t.Fatalf("%q se resolvía sin IA, llamadas = %d", c.texto, spy.calls)
			}
		})
	}
}

// El sí de la confirmación es la única puerta a la cita, y no pasa por la IA.
func TestHinterNoSeLlamaEnLaConfirmacion(t *testing.T) {
	spy := hinterDe("corte moderno", "hoy")
	svc, booker, in := conHinter(t, spy)

	step(t, svc, in, "Corte moderno")
	step(t, svc, in, "1")
	exigeContiene(t, step(t, svc, in, "1"), "Confirmo tu cita")

	// Lo que no es sí ni no vuelve a preguntar, sin consultar al modelo.
	exigeContiene(t, step(t, svc, in, "quizás luego"), "Responde *sí* para confirmar")
	if spy.calls != 0 {
		t.Fatalf("la confirmación no debe llamar al intérprete, llamadas = %d", spy.calls)
	}

	if done := step(t, svc, in, "sí"); !strings.Contains(done, "Ana") {
		t.Fatalf("debería confirmar la cita: %q", done)
	}
	if spy.calls != 0 {
		t.Fatalf("el sí tampoco, llamadas = %d", spy.calls)
	}
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
}

// Una corrección determinista se resuelve con los resolvers de siempre.
func TestHinterNoSeLlamaConUnaCorreccionValida(t *testing.T) {
	spy := hinterDe("barba", "viernes")
	svc, booker, in := conHinter(t, spy)

	step(t, svc, in, "Corte moderno")
	step(t, svc, in, "1")
	exigeContiene(t, step(t, svc, in, "1"), "Confirmo tu cita")

	exigeContiene(t, step(t, svc, in, "mejor el miércoles"), "miércoles 4 de marzo")
	if spy.calls != 0 {
		t.Fatalf("una corrección válida no necesita al intérprete, llamadas = %d", spy.calls)
	}
	exigeSinCitas(t, booker)
}

/*
 * El día se entendió y el negocio no abre. Hay una explicación que dar, y
 * dársela no necesita a nadie más.
 */
func TestHinterNoSeLlamaConUnDiaCerrado(t *testing.T) {
	spy := hinterDe("corte moderno", "lunes")
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "Corte moderno")
	exigeContiene(t, step(t, svc, in, "el sábado tienes chance"), "No abrimos el sábado")

	if spy.calls != 0 {
		t.Fatalf("un día cerrado ya está entendido, llamadas = %d", spy.calls)
	}
}

/*
 * Las dos frases del E2E real, con el catálogo real, ya no gastan una llamada.
 *
 * Antes morían en "no entendí cuál" y eran el caso que justificaba el fallback;
 * ahora las resuelve matchByName. Cada frase que deja de llegar al modelo es
 * cuota, latencia y una respuesta que no depende de que Gemini esté en pie.
 */
func TestFrasesRealesDelE2ESeResuelvenSinIA(t *testing.T) {
	cases := map[string]string{
		"Tienes chance para un corte moderno hoy":     "corte-moderno",
		"Hazme un huequito mañana para barba y corte": "corte-barba",
	}

	for frase, wantID := range cases {
		t.Run(frase, func(t *testing.T) {
			spy := hinterDe("lo que el modelo diga", "hoy")

			svc, booker, loc := newFixture(t)
			svc.hinter = spy
			svc.now = func() time.Time { return time.Date(2026, 3, 2, 8, 0, 0, 0, loc) }

			in := repairInput("quiero una cita")
			in.Services = catalogoReal()
			if _, started := svc.Start(context.Background(), in); !started {
				t.Fatal("la conversación debería arrancar")
			}

			reply := step(t, svc, in, frase)
			if spy.calls != 0 {
				t.Fatalf("debería resolverse sin IA, llamadas al intérprete = %d", spy.calls)
			}
			if strings.Contains(reply, "No entendí cuál") {
				t.Fatalf("el servicio estaba dicho en la frase: %q", reply)
			}

			if got := estado(t, svc, in).ServiceID; got != wantID {
				t.Fatalf("servicio elegido = %q, se esperaba %q", got, wantID)
			}
			exigeSinCitas(t, booker)
		})
	}
}

// --- 2 y 15. cuándo SÍ se pregunta, y cuántas veces -------------------------

/*
 * El ruido coloquial es justo lo que motivó todo esto: los resolvers no sacan
 * nada por la forma del mensaje y el cliente recibe un "no entendí".
 */
func TestRuidoAmbiguoConsultaAlHinterUnaSolaVez(t *testing.T) {
	spy := sinPistas()
	svc, _, in := conHinter(t, spy)

	exigeContiene(t, step(t, svc, in, "tienes chance para darme una vuelta"),
		"No entendí cuál")

	if spy.calls != 1 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba 1", spy.calls)
	}
}

/*
 * Aunque las pistas valgan y el turno acabe llamando dos veces a fill, al
 * intérprete se le pregunta una vez y solo una.
 *
 * El mensaje tiene que seguir siendo opaco para los resolvers: si nombra un
 * servicio del catálogo —aunque sea dentro de una frase larga—, matchByName lo
 * resuelve y el intérprete no llega a entrar, que es justo lo que se quiere en
 * producción pero deja este test sin nada que medir.
 */
func TestUnaSolaLlamadaAunqueLasPistasValgan(t *testing.T) {
	spy := hinterDe("corte moderno", "hoy")
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "hazme el favor de lo de siempre")

	if spy.calls != 1 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba 1", spy.calls)
	}
}

// --- 3, 4 y 5. pistas que validan -------------------------------------------

// La pista de servicio se revalida contra el catálogo y la conversación avanza
// al día, sin saltarse ningún paso.
func TestPistaDeServicioSeRevalidaYAvanza(t *testing.T) {
	spy := hinterDe("corte moderno", "")
	svc, booker, in := conHinter(t, spy)

	reply := step(t, svc, in, "tienes chance para lo del corte que traes")
	exigeContiene(t, reply, "¿Qué día te viene bien?", "lunes 2 de marzo")
	if strings.Contains(reply, "No entendí") {
		t.Fatalf("la pista validaba: no debería repetir la pregunta: %q", reply)
	}
	exigeSinCitas(t, booker)
}

// La pista de día se resuelve contra los días que el negocio abre de verdad.
func TestPistaDeDiaSeRevalidaYAvanza(t *testing.T) {
	spy := hinterDe("", "martes")
	svc, booker, in := conHinter(t, spy)

	step(t, svc, in, "Corte moderno")

	reply := step(t, svc, in, "para cuando arranque la semana que entra")
	exigeContiene(t, reply, "Horarios libres el martes 3 de marzo")
	exigeSinCitas(t, booker)
}

/*
 * Las dos pistas juntas: el caso 3 del encargo. La conversación llega a las
 * horas reales del motor, y la cita sigue necesitando un sí.
 */
func TestPistasDeServicioYDiaContinuanLaReserva(t *testing.T) {
	spy := hinterDe("corte moderno", "hoy")
	svc, booker, in := conHinter(t, spy)

	reply := step(t, svc, in, "tienes chance para un corte moderno hoy")
	exigeContiene(t, reply, "Horarios libres el lunes 2 de marzo", "08:00")
	exigeSinCitas(t, booker)

	// Y el resto del flujo es el de siempre: hora, confirmación y sí.
	exigeContiene(t, step(t, svc, in, "1"), "Confirmo tu cita", "Corte moderno")
	exigeSinCitas(t, booker)

	step(t, svc, in, "sí")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
}

// "hazme un huequito mañana para barba y corte": las dos pistas validan contra
// el catálogo y los días.
func TestPistasDeUnaFraseCompletaValidan(t *testing.T) {
	spy := hinterDe("corte y barba", "manana")
	svc, booker, in := conHinter(t, spy)

	reply := step(t, svc, in, "hazme un huequito mañana para barba y corte")
	exigeContiene(t, reply, "Horarios libres el martes 3 de marzo")
	exigeSinCitas(t, booker)
}

// --- 6 y 7. pistas que no validan -------------------------------------------

// Un servicio que no existe no se inventa: la pista se tira y se vuelve a
// preguntar.
func TestPistaDeServicioInexistenteSeIgnora(t *testing.T) {
	spy := hinterDe("masaje tailandés", "")
	svc, booker, in := conHinter(t, spy)

	reply := step(t, svc, in, "algo para relajarme un rato")
	exigeContiene(t, reply, "No entendí cuál")
	if strings.Contains(strings.ToLower(reply), "masaje") {
		t.Fatalf("se coló el servicio que sugirió el modelo: %q", reply)
	}
	if spy.calls != 1 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba 1", spy.calls)
	}
	exigeSinCitas(t, booker)
}

/*
 * Multi-tenant: el modelo puede sugerir cualquier texto, pero la validación va
 * contra in.Services del negocio que recibió el mensaje.
 *
 * Aquí la pista nombra un servicio que existe de verdad —en otro negocio de
 * KNO— y tiene que rechazarse igual que si fuera inventado.
 */
func TestPistaConServicioDeOtroNegocioSeRechaza(t *testing.T) {
	// El catálogo del otro negocio, con el que el modelo pudo haberse
	// confundido: existe en la plataforma, no en este negocio.
	otroCatalogo := []business.Service{
		{ID: "manicure", Name: "Manicure", PriceCents: 25000, Duration: "1 h", DurationMinutes: 60},
	}

	spy := hinterDe(otroCatalogo[0].Name, "hoy")
	svc, booker, in := conHinter(t, spy)

	for _, svcOtro := range otroCatalogo {
		for _, propio := range in.Services {
			if propio.ID == svcOtro.ID {
				t.Fatalf("el catálogo de la prueba se solapa: %q está en los dos negocios", propio.ID)
			}
		}
	}

	reply := step(t, svc, in, "quiero eso que ofrecen ustedes")
	exigeContiene(t, reply, "No entendí cuál")
	if strings.Contains(strings.ToLower(reply), "manicure") {
		t.Fatalf("un servicio de otro negocio no puede entrar aquí: %q", reply)
	}

	state := estado(t, svc, in)
	if state.ServiceID != "" {
		t.Fatalf("no debería haberse elegido ningún servicio, se eligió %q", state.ServiceID)
	}
	exigeSinCitas(t, booker)
}

// Una pista que es solo un número sería el modelo eligiendo de una lista que no
// ha visto. No se acepta.
func TestPistaNumericaNoEligeDeLaLista(t *testing.T) {
	spy := hinterDe("2", "")
	svc, booker, in := conHinter(t, spy)

	exigeContiene(t, step(t, svc, in, "lo que tú veas"), "No entendí cuál")

	if state := estado(t, svc, in); state.ServiceID != "" {
		t.Fatalf("la pista numérica eligió un servicio: %q", state.ServiceID)
	}
	exigeSinCitas(t, booker)
}

// --- 8, 9 y 10. degradación --------------------------------------------------

/*
 * Un intérprete que no aporta nada —timeout, 429, confianza baja, JSON
 * inválido, intención ajena— deja la conversación exactamente igual que si no
 * existiera.
 */
func TestSinPistasElComportamientoEsElDeSiempre(t *testing.T) {
	mensajes := []string{
		"tienes chance para darme una vuelta",
		"no sé",
		"lo que sea",
		"hoy tienes chance",
	}

	for _, texto := range mensajes {
		t.Run(texto, func(t *testing.T) {
			conIA, _, inIA := conHinter(t, sinPistas())
			sinIA, _, inSin := conHinter(t, nil)

			got := step(t, conIA, inIA, texto)
			want := step(t, sinIA, inSin, texto)

			if got != want {
				t.Fatalf("la respuesta cambió sin que la IA aportara nada:\n got = %q\nwant = %q", got, want)
			}
			if estado(t, conIA, inIA).Pending != estado(t, sinIA, inSin).Pending {
				t.Fatal("el estado guardado tampoco debería cambiar")
			}
		})
	}
}

// Con Hinter nil ni siquiera hay una costura que consultar: es lo que produce
// AI_ENABLED=false.
func TestHinterNilRecorreLaConversacionCompleta(t *testing.T) {
	svc, booker, in := conHinter(t, nil)

	step(t, svc, in, "Corte moderno")
	step(t, svc, in, "1")
	exigeContiene(t, step(t, svc, in, "1"), "Confirmo tu cita")
	step(t, svc, in, "sí")

	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
}

// --- 16. los intentos -------------------------------------------------------

/*
 * Un turno es un intento, con IA o sin ella. Si el fallback contara aparte, la
 * conversación se rendiría a la mitad de mensajes.
 */
func TestElFallbackNoGastaDosIntentos(t *testing.T) {
	spy := sinPistas()
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "no sé qué decirte")
	if got := estado(t, svc, in).Attempts; got != 1 {
		t.Fatalf("intentos = %d, se esperaba 1", got)
	}

	step(t, svc, in, "ni idea")
	if got := estado(t, svc, in).Attempts; got != 2 {
		t.Fatalf("intentos = %d, se esperaba 2", got)
	}

	// El tercero se rinde y devuelve el camino de siempre, igual que sin IA.
	if reply := step(t, svc, in, "pues eso"); reply != fallback {
		t.Fatalf("debería rendirse con el fallback: %q", reply)
	}
	if spy.calls != 3 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba una por turno", spy.calls)
	}
}

// Una pista que vale es progreso, no un fallo del cliente: la cuenta se
// reinicia.
func TestUnaPistaQueValidaReiniciaLosIntentos(t *testing.T) {
	spy := sinPistas()
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "no sé qué decirte")
	if got := estado(t, svc, in).Attempts; got != 1 {
		t.Fatalf("intentos = %d, se esperaba 1", got)
	}

	spy.hints, spy.result = Hints{Service: "corte moderno"}, HintDelivered
	exigeContiene(t, step(t, svc, in, "pues lo del corte ese"), "¿Qué día te viene bien?")

	if got := estado(t, svc, in).Attempts; got != 0 {
		t.Fatalf("intentos = %d, se esperaba 0 tras avanzar", got)
	}
}

// --- 19. el caso real -------------------------------------------------------

/*
 * "hoy tienes chance": el modelo entiende que piden cita pero no identifica el
 * servicio.
 *
 * El "hoy" ya lo conserva Pending, así que la pista de día no aporta nada nuevo
 * y no puede hacerse pasar por un servicio. Se sigue preguntando por él y no se
 * afirma que haya hueco: la disponibilidad solo sale del motor.
 */
func TestHoyTienesChanceConservaElDiaYNoInventaDisponibilidad(t *testing.T) {
	spy := hinterDe("", "hoy")
	svc, booker, in := conHinter(t, spy)

	reply := step(t, svc, in, "hoy tienes chance")
	exigeContiene(t, reply, "No entendí cuál")
	if strings.Contains(reply, "Horarios libres") || strings.Contains(reply, "Confirmo tu cita") {
		t.Fatalf("no se puede prometer hueco sin consultar disponibilidad: %q", reply)
	}
	if pending := estado(t, svc, in).Pending; pending == "" {
		t.Fatal("el mensaje traía un día válido: debería haberse conservado")
	}

	// Y al decir el servicio, el día conservado sigue valiendo.
	reply = step(t, svc, in, "Corte moderno")
	exigeContiene(t, reply, "Horarios libres el lunes 2 de marzo")
	exigeSinCitas(t, booker)
}

/*
 * El texto del modelo no se guarda en el estado.
 *
 * Pending vive turnos y compite con lo que el cliente diga después: solo puede
 * contener mensajes suyos.
 */
func TestLasPistasNoSeGuardanEnElEstado(t *testing.T) {
	spy := hinterDe("corte moderno", "manana")
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "hazme un espacio cuando puedas")

	pending := estado(t, svc, in).Pending
	if strings.Contains(pending, "corte moderno") || strings.Contains(pending, "manana") {
		t.Fatalf("el texto del modelo acabó en el estado: %q", pending)
	}
}

// --- la traza que sale en el log --------------------------------------------

/*
 * Lo que el Outcome cuenta del intérprete.
 *
 * Es lo único que ve el handler, así que si aquí no se distingue "no se
 * intentó" de "se intentó y no sirvió", en el log tampoco. Cada caso fija los
 * tres campos a la vez: dos booleanos sin el motivo no dicen qué pasó.
 */
func TestOutcomeCuentaQuePasoConLaIA(t *testing.T) {
	cases := []struct {
		nombre string
		// hinter es el doble; nil significa AI_ENABLED=false.
		hinter        func() *fakeHinter
		texto         string
		wantAttempted bool
		wantUsed      bool
		wantResult    HintResult
	}{
		{
			nombre:     "sin intérprete no se intenta nada",
			hinter:     nil,
			texto:      "no sé qué decirte",
			wantResult: HintNotAttempted,
		},
		{
			nombre:        "pista válida: aceptada y usada",
			hinter:        func() *fakeHinter { return hinterDe("corte moderno", "") },
			texto:         "pues lo de siempre",
			wantAttempted: true,
			wantUsed:      true,
			wantResult:    HintAccepted,
		},
		{
			nombre: "el catálogo rechaza la pista",
			hinter: func() *fakeHinter { return hinterDe("masaje tailandés", "") },
			texto:  "algo para relajarme",
			// Se intentó y hubo respuesta, pero no validó contra el negocio.
			wantAttempted: true,
			wantResult:    HintNotValidated,
		},
		{
			nombre:        "intención ajena a la reserva",
			hinter:        func() *fakeHinter { return &fakeHinter{result: HintRejectedIntent} },
			texto:         "no sé qué decirte",
			wantAttempted: true,
			wantResult:    HintRejectedIntent,
		},
		{
			nombre:        "confianza baja",
			hinter:        func() *fakeHinter { return &fakeHinter{result: HintLowConfidence} },
			texto:         "no sé qué decirte",
			wantAttempted: true,
			wantResult:    HintLowConfidence,
		},
		{
			nombre:        "timeout del proveedor",
			hinter:        func() *fakeHinter { return &fakeHinter{result: "timeout"} },
			texto:         "no sé qué decirte",
			wantAttempted: true,
			wantResult:    "timeout",
		},
		{
			nombre:        "error del proveedor",
			hinter:        func() *fakeHinter { return &fakeHinter{result: "provider_503"} },
			texto:         "no sé qué decirte",
			wantAttempted: true,
			wantResult:    "provider_503",
		},
		{
			nombre: "pista inutilizable",
			hinter: func() *fakeHinter {
				// Un número no es una pista: hintText la descarta.
				return &fakeHinter{hints: Hints{Service: "2"}, result: HintDelivered}
			},
			texto:         "no sé qué decirte",
			wantAttempted: true,
			wantResult:    HintInvalid,
		},
		{
			nombre:     "el adaptador no llegó a preguntar",
			hinter:     func() *fakeHinter { return &fakeHinter{result: HintSkipped} },
			texto:      "no sé qué decirte",
			wantResult: HintNotAttempted,
		},
	}

	for _, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			var spy *fakeHinter
			var hinter Hinter
			if c.hinter != nil {
				spy = c.hinter()
				hinter = spy
			}

			svc, _, in := conHinter(t, hinter)
			in.Text = c.texto

			out, err := svc.Handle(context.Background(), in)
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if !out.Handled {
				t.Fatal("la conversación debería haberlo atendido")
			}

			if out.AI.Attempted != c.wantAttempted {
				t.Errorf("ai_attempted = %v, se esperaba %v", out.AI.Attempted, c.wantAttempted)
			}
			if out.AI.Used != c.wantUsed {
				t.Errorf("ai_used = %v, se esperaba %v", out.AI.Used, c.wantUsed)
			}
			if out.AI.Result != c.wantResult {
				t.Errorf("ai_result = %q, se esperaba %q", out.AI.Result, c.wantResult)
			}
			if spy != nil && c.wantAttempted && spy.calls != 1 {
				t.Errorf("llamadas al intérprete = %d, se esperaba 1", spy.calls)
			}
		})
	}
}

/*
 * Cuando el camino determinista entiende el mensaje, no hay intento que
 * registrar: ni ai_attempted, ni motivo.
 */
func TestOutcomeSinIntentoCuandoElDeterministaResuelve(t *testing.T) {
	cases := map[string]string{
		"número de la lista":  "1",
		"nombre del servicio": "Corte moderno",
		"número suelto":       "9",
	}

	for nombre, texto := range cases {
		t.Run(nombre, func(t *testing.T) {
			spy := hinterDe("corte moderno", "hoy")
			svc, _, in := conHinter(t, spy)
			in.Text = texto

			out, err := svc.Handle(context.Background(), in)
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if out.AI.Attempted || out.AI.Used || out.AI.Result != HintNotAttempted {
				t.Fatalf("no debía intentarse la IA: %+v", out.AI)
			}
			if spy.calls != 0 {
				t.Fatalf("llamadas al intérprete = %d, se esperaba 0", spy.calls)
			}
		})
	}
}

// La confirmación y el nombre no consultan al intérprete, y su Outcome lo dice.
func TestOutcomeSinIntentoEnConfirmacion(t *testing.T) {
	spy := hinterDe("corte moderno", "hoy")
	svc, _, in := conHinter(t, spy)

	step(t, svc, in, "Corte moderno")
	step(t, svc, in, "1")
	step(t, svc, in, "1")

	in.Text = "quizás luego"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if out.AI.Attempted || out.AI.Result != HintNotAttempted {
		t.Fatalf("la confirmación no consulta al intérprete: %+v", out.AI)
	}
	if spy.calls != 0 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba 0", spy.calls)
	}
}

// Un turno, un intento: la traza no puede contar dos.
func TestOutcomeUnaSolaLlamadaPorTurno(t *testing.T) {
	spy := hinterDe("corte moderno", "")
	svc, _, in := conHinter(t, spy)

	in.Text = "pues lo de siempre"
	out, err := svc.Handle(context.Background(), in)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}

	if spy.calls != 1 {
		t.Fatalf("llamadas al intérprete = %d, se esperaba 1", spy.calls)
	}
	if !out.AI.Attempted || !out.AI.Used {
		t.Fatalf("la pista validó: %+v", out.AI)
	}
}

// --- unidad ------------------------------------------------------------------

// hintable es puro: decide con el texto y lo que dejó fill.
func TestHintable(t *testing.T) {
	cases := []struct {
		name string
		text string
		res  fillResult
		want bool
	}{
		{"ruido en el paso del servicio", "tienes chance para una vuelta",
			fillResult{Need: StepService}, true},
		{"mensaje vacío", "   ", fillResult{Need: StepService}, false},
		{"número suelto", "3", fillResult{Need: StepService}, false},
		{"nada que preguntar", "lo que sea", fillResult{}, false},
		{"el mensaje aportó algo", "corte el martes",
			fillResult{Need: StepSlot, Filled: 2}, false},
		{"hay que aclarar entre varias", "corte",
			fillResult{Need: StepService, Candidates: []int{0, 1}}, false},
		{"día entendido pero cerrado", "el sábado",
			fillResult{Need: StepDay, ClosedDay: "el sábado"}, false},
		{"día sin huecos", "el lunes",
			fillResult{Need: StepDay, DayExhausted: true}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := hintable(c.text, c.res); got != c.want {
				t.Errorf("hintable(%q) = %v, se esperaba %v", c.text, got, c.want)
			}
		})
	}
}

// hintText junta lo que fill sabe leer y descarta lo que no es una pista.
func TestHintText(t *testing.T) {
	cases := []struct {
		hints Hints
		want  string
	}{
		{Hints{Service: "corte moderno", Day: "hoy"}, "corte moderno hoy"},
		{Hints{Service: "corte moderno"}, "corte moderno"},
		{Hints{Day: "manana"}, "manana"},
		{Hints{Service: "  barba  ", Day: " "}, "barba"},
		{Hints{}, ""},
		// Un número sería elegir de la lista que el cliente tiene delante.
		{Hints{Service: "2"}, ""},
		{Hints{Service: "2", Day: "hoy"}, "hoy"},
	}

	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			if got := hintText(c.hints); got != c.want {
				t.Errorf("hintText(%+v) = %q, se esperaba %q", c.hints, got, c.want)
			}
		})
	}
}
