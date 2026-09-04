package whatsapp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * spyInterpreter sustituye al modelo: cuenta llamadas y devuelve lo que el
 * test necesite. Ningún test de la suite habla con una API externa.
 *
 * No guarda el texto del cliente a propósito: si el bot no lo registra, los
 * tests tampoco tienen por qué.
 */
type spyInterpreter struct {
	calls  int
	result ai.Interpretation
	err    error
	delay  time.Duration
}

func (s *spyInterpreter) Name() string { return "spy" }

func (s *spyInterpreter) Interpret(ctx context.Context, _ string) (ai.Interpretation, error) {
	s.calls++

	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return ai.Interpretation{}, ctx.Err()
		}
	}
	if s.err != nil {
		return ai.Interpretation{}, s.err
	}
	return s.result, nil
}

// newAIHandler monta el webhook con un intérprete y un timeout concretos.
func newAIHandler(t *testing.T, interpreter ai.Interpreter, timeout time.Duration) (*http.ServeMux, *fakeClient) {
	t.Helper()

	client := &fakeClient{}
	handler, err := NewHandler(
		Config{
			VerifyToken: testVerifyToken,
			AppSecret:   testAppSecret,
			AITimeout:   timeout,
		},
		client,
		NewMemoryDeduplicator(DefaultDedupTTL),
		testBusinesses(),
		nil,
		interpreter,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)
	return mux, client
}

// sent devuelve el texto que el bot mandó por WhatsApp.
func sent(t *testing.T, client *fakeClient) string {
	t.Helper()

	if len(client.calls) != 1 {
		t.Fatalf("mensajes enviados = %d, se esperaba 1", len(client.calls))
	}
	return client.calls[0].text
}

// --- Fast path: la IA no se toca -------------------------------------------

/*
 * Todo lo que el matcher entiende se responde sin salir del proceso.
 *
 * Es la garantía de coste y de latencia: el modelo solo entra donde antes
 * había un "no te entendí".
 */
func TestFastPathNoLlamaALaIA(t *testing.T) {
	mensajes := []string{
		"ping", "servicios", "precios", "quiero una cita", "agendar",
		"ubicación", "cómo llegar", "horarios", "abren hoy",
		"están abiertos ahora", "abren el sábado", "corte moderno",
		"cuánto cuesta el corte",
	}

	for _, texto := range mensajes {
		t.Run(texto, func(t *testing.T) {
			spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 1}}
			mux, client := newAIHandler(t, spy, time.Second)

			rec := post(mux, textPayload("wamid."+texto, texto), "auto")

			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d", rec.Code)
			}
			if spy.calls != 0 {
				t.Fatalf("se llamó a la IA %d veces para %q", spy.calls, texto)
			}
			if len(client.calls) != 1 {
				t.Fatalf("mensajes enviados = %d", len(client.calls))
			}
		})
	}
}

func TestPingSigueRespondiendoPongConIA(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ping-ia", "ping"), "auto")

	if got := sent(t, client); got != pongReply {
		t.Fatalf("texto = %q, se esperaba %q", got, pongReply)
	}
	if spy.calls != 0 {
		t.Fatal("ping no debe llegar nunca al modelo")
	}
}

// Un mensaje que el matcher no entiende sí llega al modelo.
func TestMensajeAmbiguoLlamaALaIA(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 0.9}}
	mux, _ := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ambiguo", "quiero quedar fresh, qué manejan?"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}
}

// --- La IA entra por las mismas funciones determinísticas -------------------

func TestIAServiciosUsaElCatalogoReal(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 0.9}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-servicios", "qué manejan por acá"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}
	got := sent(t, client)
	if !strings.HasPrefix(got, catalogHeader) {
		t.Fatalf("texto = %q, se esperaba el catálogo", got)
	}
	if !strings.Contains(got, "Corte de cabello básico") || !strings.Contains(got, "$100") {
		t.Fatalf("el catálogo no salió de los datos reales: %q", got)
	}
}

func TestIAPrecioConPistaEncuentraElServicioReal(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentPrice, ServiceHint: "corte de cabello", Confidence: 0.95,
	}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-precio", "me urge algo para el pelo, ando peludo"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}
	got := sent(t, client)
	if got != "Corte de cabello básico cuesta $100 y dura 30 min." {
		t.Fatalf("texto = %q", got)
	}
}

/*
 * Una pista que no existe en el catálogo no puede inventar un servicio.
 *
 * El bot cae al catálogo real, que es la respuesta honesta: "esto es lo que
 * hay".
 */
func TestIAPistaInexistenteNoInventaServicio(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentPrice, ServiceHint: "masaje tailandés", Confidence: 0.99,
	}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-inexistente", "ando pensando en algo diferente"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}
	got := sent(t, client)
	if !strings.HasPrefix(got, catalogHeader) {
		t.Fatalf("texto = %q, se esperaba el catálogo", got)
	}
	if strings.Contains(strings.ToLower(got), "masaje") {
		t.Fatalf("se coló el servicio inventado por el modelo: %q", got)
	}
}

func TestIAUbicacionUsaElMapaReal(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentLocation, Confidence: 0.9}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-mapa", "ando perdido, me pasan la referencia"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}

	got := sent(t, client)
	if !strings.Contains(got, "https://ejemplo.test/mapa") {
		t.Fatalf("texto = %q, se esperaba el maps_url del negocio", got)
	}
}

func TestIAReservaUsaElEnlaceReal(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 0.9}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-reserva", "me late, cuándo puedo pasar"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}

	got := sent(t, client)
	if !strings.Contains(got, "https://ejemplo.test/reservas") {
		t.Fatalf("texto = %q, se esperaba el booking_url del negocio", got)
	}
}

/*
 * La pista temporal del modelo se resuelve con la zona y el horario reales.
 *
 * testBusinesses tiene lunes abierto de 8 a 5 y domingo cerrado; el modelo solo
 * dice "lunes", nunca una fecha.
 */
func TestIAHorarioConPistaDeDiaUsaElHorarioReal(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentHours, DayHint: "lunes", Confidence: 0.9,
	}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.ia-horario", "y al arrancar la semana cómo andan"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas a la IA = %d, se esperaba 1", spy.calls)
	}

	got := sent(t, client)
	if got != "El lunes abrimos de 8:00 AM a 5:00 PM." {
		t.Fatalf("texto = %q", got)
	}
}

// --- Degradación: la IA nunca puede tumbar el bot --------------------------

func TestIAConfianzaBajaCaeAlFallback(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 0.5}}
	mux, client := newAIHandler(t, spy, time.Second)

	rec := post(mux, textPayload("wamid.ia-dudosa", "oye una pregunta rápida"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d", rec.Code)
	}
	if got := sent(t, client); got != defaultReply {
		t.Fatalf("texto = %q, se esperaba el saludo por defecto", got)
	}
}

func TestIADegradaAnteFallos(t *testing.T) {
	cases := []struct {
		name string
		spy  *spyInterpreter
	}{
		{"JSON inválido", &spyInterpreter{err: ai.ErrInvalidInterpretation}},
		{"error del proveedor", &spyInterpreter{err: errors.New("502 bad gateway")}},
		{"intención desconocida", &spyInterpreter{
			result: ai.Interpretation{Intent: ai.IntentUnknown, Confidence: 1}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, client := newAIHandler(t, tc.spy, time.Second)

			rec := post(mux, textPayload("wamid.ia-"+tc.name, "algo raro que no se entiende"), "auto")

			// A Meta siempre 200: un fallo del modelo no puede provocar
			// reintentos ni desactivar el webhook.
			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d, se esperaba 200", rec.Code)
			}
			if got := sent(t, client); got != defaultReply {
				t.Fatalf("texto = %q, se esperaba el saludo por defecto", got)
			}
		})
	}
}

// Un modelo lento no deja al cliente esperando: se corta y se responde igual.
func TestIATimeoutCaeAlFallback(t *testing.T) {
	spy := &spyInterpreter{
		delay:  2 * time.Second,
		result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1},
	}
	mux, client := newAIHandler(t, spy, 20*time.Millisecond)

	started := time.Now()
	rec := post(mux, textPayload("wamid.ia-lenta", "una consulta medio enredada"), "auto")
	elapsed := time.Since(started)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d", rec.Code)
	}
	if got := sent(t, client); got != defaultReply {
		t.Fatalf("texto = %q, se esperaba el saludo por defecto", got)
	}
	if elapsed > time.Second {
		t.Fatalf("el timeout no cortó la espera: tardó %v", elapsed)
	}
}

// --- Límites de lo que la IA puede introducir ------------------------------

/*
 * La IA no puede meter un precio que no esté en el catálogo ni una URL que no
 * esté en el negocio.
 *
 * Se recorren todas las intenciones con un negocio sin enlaces y con un
 * catálogo distinto: nada de lo que el modelo "sugiere" puede aparecer.
 */
func TestIANoPuedeIntroducirDatosQueNoExisten(t *testing.T) {
	rc := ReplyContext{
		Business: business.Business{ID: "otro", Name: "Otro Negocio", Timezone: testTimezone},
		Services: []business.Service{
			{ID: "manicure", Name: "Manicure", PriceCents: 25000, Duration: "1 h"},
		},
		Hours: yinBarberHours(),
		Now:   mondayAt(t, 10, 0),
		Text:  "lo que sea",
	}

	intenciones := []ai.Intent{
		ai.IntentGreeting, ai.IntentServices, ai.IntentPrice,
		ai.IntentBooking, ai.IntentLocation, ai.IntentHours, ai.IntentOpenNow,
	}

	prohibido := []string{
		"http", "$999", "$150", "setmore", "maps.app.goo.gl",
		"corte con barba de lujo", "descuento",
	}

	for _, intent := range intenciones {
		in := ai.Interpretation{
			Intent:      intent,
			ServiceHint: "corte con barba de lujo por $150 https://falso.test",
			DayHint:     "descuento",
			Confidence:  1,
		}

		got, ok := ReplyFor(rc, in)
		if !ok {
			continue
		}
		for _, bad := range prohibido {
			if strings.Contains(strings.ToLower(got), strings.ToLower(bad)) {
				t.Errorf("la intención %q dejó pasar %q: %s", intent, bad, got)
			}
		}
	}
}

// El aislamiento no cambia porque haya IA: se responde con el catálogo, los
// enlaces y el horario del negocio recibido, y solo con esos.
func TestIARespetaElAislamientoEntreNegocios(t *testing.T) {
	otro := ReplyContext{
		Business: business.Business{
			ID: "otro", BookingURL: "https://otro.test/agenda", MapsURL: "https://otro.test/mapa",
		},
		Services: []business.Service{
			{ID: "tinte", Name: "Tinte", PriceCents: 45000, Duration: "2 h"},
		},
		Text: "lo que sea",
	}

	booking, _ := ReplyFor(otro, ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1})
	if !strings.Contains(booking, "https://otro.test/agenda") {
		t.Errorf("no se usó el enlace del negocio recibido: %q", booking)
	}

	catalogo, _ := ReplyFor(otro, ai.Interpretation{Intent: ai.IntentServices, Confidence: 1})
	if !strings.Contains(catalogo, "Tinte") {
		t.Errorf("no se usó el catálogo del negocio recibido: %q", catalogo)
	}
	for _, s := range yinBarber() {
		if strings.Contains(catalogo, s.Name) {
			t.Fatalf("se filtró el servicio %q de otro negocio", s.Name)
		}
	}
}

// --- Sin IA, comportamiento idéntico ---------------------------------------

/*
 * Con el intérprete a nil —que es lo que produce AI_ENABLED=false— cada
 * mensaje recibe exactamente la misma respuesta que daría Reply por sí solo.
 */
func TestSinIAElComportamientoEsElDeSiempre(t *testing.T) {
	mensajes := []string{
		"ping", "servicios", "precios", "corte moderno", "quiero una cita",
		"ubicación", "horarios", "abren el sábado", "hola", "algo sin sentido",
	}

	for _, texto := range mensajes {
		t.Run(texto, func(t *testing.T) {
			mux, client := newAIHandler(t, nil, time.Second)

			post(mux, textPayload("wamid.sin-ia-"+texto, texto), "auto")

			rc := ReplyContext{
				Business: business.Business{
					ID: testBusinessID, Slug: testBusinessID, Name: "Yin Barber",
					BookingURL: "https://ejemplo.test/reservas",
					MapsURL:    "https://ejemplo.test/mapa",
				},
				Services: []business.Service{
					{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, Duration: "30 min"},
				},
				Hours: []business.DayHours{
					{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020},
					{Weekday: time.Sunday, Closed: true},
				},
				Text: texto,
			}

			if got, want := sent(t, client), Reply(rc); got != want {
				t.Fatalf("con IA apagada la respuesta cambió:\n got = %q\nwant = %q", got, want)
			}
		})
	}
}

// --- Rate limit ------------------------------------------------------------

/*
 * Agotada la cuota, no se llama al modelo y se responde como sin IA.
 *
 * El decorador vive en internal/ai; aquí se comprueba el efecto que le importa
 * al cliente: la respuesta sigue llegando.
 */
func TestRateLimitBloqueaLaLlamadaYCaeAlFallback(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1}}
	limitado := ai.NewRateLimited(spy, 1, time.Minute)
	mux, client := newAIHandler(t, limitado, time.Second)

	// La primera consume la cuota y sí usa la IA.
	post(mux, textPayload("wamid.rl-1", "una consulta medio rara"), "auto")
	if got := sent(t, client); !strings.Contains(got, "https://ejemplo.test/reservas") {
		t.Fatalf("la primera debería usar la IA: %q", got)
	}

	// La segunda ya no llega al modelo.
	client.calls = nil
	rec := post(mux, textPayload("wamid.rl-2", "otra consulta igual de rara"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if got := sent(t, client); got != defaultReply {
		t.Fatalf("texto = %q, se esperaba el saludo por defecto", got)
	}
	if spy.calls != 1 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 1: la segunda debía quedar bloqueada", spy.calls)
	}
}

// El fast path no consume cuota: se limita lo que cuesta dinero, no lo que se
// responde en memoria.
func TestFastPathNoConsumeCuota(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 1}}
	limitado := ai.NewRateLimited(spy, 1, time.Minute)
	mux, client := newAIHandler(t, limitado, time.Second)

	for i, texto := range []string{"servicios", "precios", "ubicación", "horarios", "ping"} {
		client.calls = nil
		post(mux, textPayload("wamid.rl-fast-"+strconv.Itoa(i), texto), "auto")
		if len(client.calls) != 1 {
			t.Fatalf("%q no se respondió", texto)
		}
	}

	// Tras cinco mensajes por el camino rápido, la cuota sigue intacta.
	client.calls = nil
	post(mux, textPayload("wamid.rl-fast-ia", "algo que no se entiende de ninguna forma"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas al modelo = %d: el fast path gastó cuota", spy.calls)
	}
	if got := sent(t, client); !strings.HasPrefix(got, catalogHeader) {
		t.Fatalf("la llamada con cuota disponible debería haber usado la IA: %q", got)
	}
}

/*
 * Lo que el modelo devuelve jamás se envía tal cual.
 *
 * Se le hace devolver pistas que parecen una respuesta redactada y se comprueba
 * que el texto enviado es exactamente uno de los que compone Go.
 */
func TestElTextoDelModeloNuncaSeEnviaDirectamente(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent:      ai.IntentPrice,
		ServiceHint: "El corte cuesta $999 https://falso.test",
		DayHint:     "Abrimos 24/7",
		Confidence:  1,
	}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.no-eco", "una duda cualquiera de las raras"), "auto")

	got := sent(t, client)
	for _, bad := range []string{"$999", "https://falso.test", "24/7"} {
		if strings.Contains(got, bad) {
			t.Fatalf("se envió texto del modelo (%q): %s", bad, got)
		}
	}
	// La pista ruidosa se resolvió contra el catálogo real: el precio que sale
	// es el de PostgreSQL, no el que sugería el modelo.
	if got != "Corte de cabello básico cuesta $100 y dura 30 min." {
		t.Fatalf("texto = %q, se esperaba la respuesta compuesta por Go", got)
	}
}

/*
 * Un 503 persistente del proveedor acaba en el fallback determinístico.
 *
 * Se monta la misma pila que produccion —limite fuera, reintento dentro— para
 * comprobar el camino completo: dos intentos, error, y el cliente recibe
 * respuesta igual.
 */
func TestFallbackTrasErrorTransitorioPersistente(t *testing.T) {
	for _, code := range []int{429, 503} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			fallando := &spyInterpreter{err: &ai.APIError{StatusCode: code, Message: "saturado"}}
			pila := ai.NewRateLimited(ai.NewRetrying(fallando, time.Millisecond), 20, time.Minute)
			mux, client := newAIHandler(t, pila, time.Second)

			rec := post(mux, textPayload("wamid.transitorio-"+strconv.Itoa(code),
				"una consulta de las que no se entienden"), "auto")

			// A Meta siempre 200: un fallo del proveedor no puede provocar
			// reintentos suyos ni desactivar el webhook.
			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d, se esperaba 200", rec.Code)
			}
			if got := sent(t, client); got != defaultReply {
				t.Fatalf("texto = %q, se esperaba el saludo por defecto", got)
			}
			// Dos intentos del mismo mensaje, ni uno más.
			if fallando.calls != 2 {
				t.Fatalf("intentos = %d, se esperaban 2", fallando.calls)
			}
		})
	}
}

// El reintento del mismo mensaje no gasta una segunda unidad de cuota.
func TestReintentoNoGastaCuotaExtraEnElHandler(t *testing.T) {
	// Primer mensaje: 503 y luego bien. Segundo mensaje: debería quedar fuera
	// de cuota solo si la cuota se consumió una vez, no dos.
	fallando := &spyInterpreter{
		err:    &ai.APIError{StatusCode: 503, Message: "saturado"},
		result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 1},
	}
	pila := ai.NewRateLimited(ai.NewRetrying(fallando, time.Millisecond), 2, time.Minute)
	mux, client := newAIHandler(t, pila, time.Second)

	for i := 0; i < 2; i++ {
		client.calls = nil
		rec := post(mux, textPayload("wamid.cuota-"+strconv.Itoa(i),
			"otra consulta rara distinta"), "auto")
		if rec.Code != http.StatusOK {
			t.Fatalf("código = %d", rec.Code)
		}
	}

	// Dos interpretaciones × dos intentos = cuatro llamadas al proveedor, pero
	// solo dos unidades de cuota: si el reintento gastara cuota, la segunda
	// interpretación no habría llegado al proveedor.
	if fallando.calls != 4 {
		t.Fatalf("llamadas al proveedor = %d, se esperaban 4", fallando.calls)
	}
}

// --- Semántica temporal y de reserva --------------------------------------

/*
 * open_now con un día futuro no puede contestar por el instante actual.
 *
 * Es el caso real del corpus: "mañana salgo como a las 4, todavía alcanzaría?"
 * sale clasificado como open_now con day_hint=manana. Preguntado un domingo
 * —cerrado— responder por ahora daría "Hoy estamos cerrados", que además de ser
 * el día equivocado se lee como un no.
 */
func TestOpenNowConDiaFuturoRespondePorEseDia(t *testing.T) {
	domingo := localTime(t, 2026, time.September, 13, 12, 0)
	if domingo.Weekday() != time.Sunday {
		t.Fatalf("la fecha de prueba no cae en domingo: %v", domingo.Weekday())
	}

	rc := ReplyContext{
		Business: business.Business{ID: "yin-barber", Timezone: testTimezone},
		Hours:    yinBarberHours(),
		Now:      domingo,
	}

	got, ok := ReplyFor(rc, ai.Interpretation{
		Intent: ai.IntentOpenNow, DayHint: "manana", Confidence: 1,
	})
	if !ok {
		t.Fatal("la intención debía resolverse")
	}
	if got != "Mañana abrimos de 8:00 AM a 5:00 PM." {
		t.Fatalf("texto = %q, se esperaba el horario de mañana", got)
	}
	if strings.Contains(got, closedTodayReply) {
		t.Fatal("se respondió por el día de hoy en vez de por el preguntado")
	}
}

// Un día con nombre tampoco es "ahora".
func TestOpenNowConDiaConNombreRespondePorEseDia(t *testing.T) {
	rc := ReplyContext{
		Business: business.Business{ID: "yin-barber", Timezone: testTimezone},
		Hours:    yinBarberHours(),
		Now:      mondayAt(t, 10, 0),
	}

	got, _ := ReplyFor(rc, ai.Interpretation{
		Intent: ai.IntentOpenNow, DayHint: "sabado", Confidence: 1,
	})
	if got != "El sábado estamos cerrados." {
		t.Fatalf("texto = %q, se esperaba el horario del sábado", got)
	}
}

// Sin día, o con "hoy", open_now sigue siendo por el momento actual.
func TestOpenNowSinDiaSigueSiendoAhora(t *testing.T) {
	rc := ReplyContext{
		Business: business.Business{ID: "yin-barber", Timezone: testTimezone},
		Hours:    yinBarberHours(),
		Now:      mondayAt(t, 10, 0),
	}

	for _, hint := range []string{"", "hoy"} {
		t.Run("day_hint="+hint, func(t *testing.T) {
			got, _ := ReplyFor(rc, ai.Interpretation{
				Intent: ai.IntentOpenNow, DayHint: hint, Confidence: 1,
			})
			if !strings.HasPrefix(got, "Sí, estamos abiertos ahora") {
				t.Fatalf("texto = %q, se esperaba el estado actual", got)
			}
		})
	}
}

func TestReferencesOtherDay(t *testing.T) {
	cases := map[string]bool{
		"":               false,
		"hoy":            false,
		"manana":         true,
		"mañana":         true,
		"sabado":         true,
		"miércoles":      true,
		"ahorita":        false,
		"cualquier cosa": false,
	}

	for hint, want := range cases {
		if got := referencesOtherDay(hint); got != want {
			t.Errorf("referencesOtherDay(%q) = %v, se esperaba %v", hint, got, want)
		}
	}
}

/*
 * Las frases del corpus que el matcher ya resuelve nunca llegan al modelo.
 *
 * Es lo que acota el riesgo de una clasificación discutible: aunque el modelo
 * dijera "booking" para "quiero corte y barba", en producción esa frase no
 * llega a preguntársele.
 *
 * Aquí solo se afirma lo que no depende del reloj: que la IA no se toca y que
 * la respuesta no es el saludo de "no te entendí". El texto exacto de las
 * respuestas temporales se fija en schedule_test.go, con hora fija.
 */
func TestFrasesDelCorpusQueResuelveElMatcher(t *testing.T) {
	frases := []string{
		"quiero corte y barba",
		"quiero apartar cita",
		"están abiertos ahorita?",
		"mañana salgo como a las 4, todavía alcanzaría?",
		"el sábado trabajan?",
		"me pasas la ubicación?",
	}

	for _, texto := range frases {
		t.Run(texto, func(t *testing.T) {
			spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1}}
			mux, client := newAIHandler(t, spy, time.Second)

			post(mux, textPayload("wamid.corpus-"+texto, texto), "auto")

			if spy.calls != 0 {
				t.Fatalf("el matcher debía resolverlo sin IA, llamadas = %d", spy.calls)
			}
			if got := sent(t, client); got == defaultReply {
				t.Fatalf("se respondió el saludo por defecto a %q", texto)
			}
		})
	}
}

// "quiero corte y barba" se resuelve contra el catálogo real, no como reserva.
func TestQuieroCorteYBarbaNoEsReserva(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.corte-barba", "quiero corte y barba"), "auto")

	got := sent(t, client)
	if strings.Contains(got, bookingHeader) || strings.Contains(got, "reservas") {
		t.Fatalf("no debía tratarse como reserva: %q", got)
	}
	if !strings.Contains(got, "cuesta") {
		t.Fatalf("se esperaba la ficha del servicio real: %q", got)
	}
}

// "quiero apartar cita" sí es reserva y da el enlace real.
func TestQuieroApartarCitaEsReserva(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentServices, Confidence: 1}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.apartar", "quiero apartar cita"), "auto")

	if got := sent(t, client); !strings.Contains(got, "https://ejemplo.test/reservas") {
		t.Fatalf("texto = %q, se esperaba el enlace de reservas", got)
	}
}

// "quiero reservar para mañana" también, y la reserva gana al día.
func TestQuieroReservarParaMananaEsReserva(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentHours, Confidence: 1}}
	mux, client := newAIHandler(t, spy, time.Second)

	post(mux, textPayload("wamid.reservar-manana", "quiero reservar para mañana"), "auto")

	if got := sent(t, client); !strings.Contains(got, "https://ejemplo.test/reservas") {
		t.Fatalf("texto = %q, se esperaba el enlace de reservas", got)
	}
}

/*
 * Pedir cita sí lleva al enlace; nombrar un servicio, no.
 *
 * La distinción la hace el modelo con el prompt; aquí se fija qué hace Go con
 * cada intención, que es lo que sí está bajo nuestro control.
 */
func TestBookingSoloCuandoLaIntencionEsReservar(t *testing.T) {
	rc := ReplyContext{
		Business: business.Business{
			ID: "yin-barber", BookingURL: "https://ejemplo.test/reservas",
		},
		Services: yinBarber(),
	}

	reserva, _ := ReplyFor(rc, ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1})
	if !strings.Contains(reserva, "https://ejemplo.test/reservas") {
		t.Fatalf("booking debía dar el enlace: %q", reserva)
	}

	// La misma frase clasificada como servicios da catálogo, no enlace.
	servicios, _ := ReplyFor(rc, ai.Interpretation{
		Intent: ai.IntentServices, ServiceHint: "corte y barba", Confidence: 1,
	})
	if strings.Contains(servicios, "reservas") {
		t.Fatalf("services no debe llevar al enlace de reservas: %q", servicios)
	}

	// Y como precio, resuelve contra el catálogo real.
	precio, _ := ReplyFor(rc, ai.Interpretation{
		Intent: ai.IntentPrice, ServiceHint: "corte y barba", Confidence: 1,
	})
	if !strings.Contains(precio, "Servicio de barba y corte") {
		t.Fatalf("price debía resolver el servicio real: %q", precio)
	}
}

/*
 * Un pánico en un mensaje no puede tumbar el webhook.
 *
 * Sin aislarlo, Meta se quedaría sin respuesta, reintentaría, y el reintento se
 * descartaría por duplicado: el cliente sin respuesta y el webhook acumulando
 * fallos. Aquí se fuerza el pánico con un cliente que revienta al enviar.
 */
func TestPanicoEnUnMensajeNoTumbaElWebhook(t *testing.T) {
	handler, err := NewHandler(
		Config{VerifyToken: testVerifyToken, AppSecret: testAppSecret},
		panicClient{},
		NewMemoryDeduplicator(DefaultDedupTTL),
		testBusinesses(),
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)

	rec := post(mux, textPayload("wamid.panico", "hola"), "auto")

	// A Meta se le sigue contestando 200: nada de reintentos en cadena.
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
}

// panicClient revienta al enviar, para provocar el pánico dentro del handler.
type panicClient struct{}

func (panicClient) SendText(context.Context, string, string, string) error {
	panic("fallo simulado dentro del handler")
}
