package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/conversation"
)

/*
 * El adaptador entre el intérprete y la conversación de reserva.
 *
 * Lo que se prueba aquí es la frontera: qué deja pasar y qué no. Que una pista
 * aceptada se revalide contra el catálogo y el horario reales es de
 * internal/conversation, y se prueba allí.
 *
 * spyInterpreter y newAIHandler viven en ai_test.go: es el mismo doble del
 * modelo para toda la suite.
 */

func newHinter(t *testing.T, interpreter ai.Interpreter, cfg Config) conversation.Hinter {
	t.Helper()
	return NewHinter(interpreter, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// hintCfg es la configuración de los tests: umbral explícito y un presupuesto
// corto, para no atar la suite al reloj.
func hintCfg() Config {
	return Config{AITimeout: 100 * time.Millisecond, AIMinConfidence: 0.75}
}

// --- mapping Interpretation -> Hints -----------------------------------------

func TestHinterMapeaLasPistasEstructuradas(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, ServiceHint: "corte moderno", DayHint: "hoy", Confidence: 0.9,
	}}
	hinter := newHinter(t, spy, hintCfg())

	hints, result := hinter.Hints(context.Background(), "tienes chance para un corte moderno hoy")
	if result != conversation.HintDelivered {
		t.Fatalf("las pistas deberían entregarse, result = %q", result)
	}
	if hints.Service != "corte moderno" || hints.Day != "hoy" {
		t.Fatalf("pistas = %+v", hints)
	}
	if spy.calls != 1 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 1", spy.calls)
	}
}

// Una sola pista basta: el resto de campos los sigue pidiendo la conversación.
func TestHinterAceptaUnaSolaPista(t *testing.T) {
	cases := map[string]ai.Interpretation{
		"solo servicio": {Intent: ai.IntentBooking, ServiceHint: "barba", Confidence: 0.8},
		"solo día":      {Intent: ai.IntentOpenNow, DayHint: "manana", Confidence: 0.8},
	}

	for name, result := range cases {
		t.Run(name, func(t *testing.T) {
			hinter := newHinter(t, &spyInterpreter{result: result}, hintCfg())
			if _, got := hinter.Hints(context.Background(), "algo coloquial"); got != conversation.HintDelivered {
				t.Fatalf("una pista sola debería entregarse, result = %q", got)
			}
		})
	}
}

// Sin pistas no hay nada que revalidar: la conversación sigue determinista.
func TestHinterSinPistasNoAporta(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{Intent: ai.IntentBooking, Confidence: 1}}
	hinter := newHinter(t, spy, hintCfg())

	if _, got := hinter.Hints(context.Background(), "tienes chance para darme una vuelta"); got != conversation.HintInvalid {
		t.Fatalf("sin pistas utilizables, result = %q, se esperaba %q", got, conversation.HintInvalid)
	}
}

// --- umbral de confianza -----------------------------------------------------

/*
 * AI_MIN_CONFIDENCE manda igual que en el handler: por debajo del umbral, la
 * interpretación se descarta sin mirar las pistas.
 */
func TestHinterRespetaElUmbralDeConfianza(t *testing.T) {
	cases := []struct {
		confidence float64
		want       conversation.HintResult
	}{
		{0.74, conversation.HintLowConfidence},
		{0.75, conversation.HintDelivered},
		{0.99, conversation.HintDelivered},
		{0, conversation.HintLowConfidence},
	}

	for _, c := range cases {
		t.Run(strconv.FormatFloat(c.confidence, 'f', -1, 64), func(t *testing.T) {
			spy := &spyInterpreter{result: ai.Interpretation{
				Intent: ai.IntentBooking, ServiceHint: "corte moderno", Confidence: c.confidence,
			}}
			hinter := newHinter(t, spy, hintCfg())

			if _, got := hinter.Hints(context.Background(), "algo raro"); got != c.want {
				t.Fatalf("confidence %v: result = %q, se esperaba %q", c.confidence, got, c.want)
			}
		})
	}
}

// Sin umbral configurado se aplica el mismo valor por defecto que el handler.
func TestHinterUsaLosValoresPorDefecto(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, ServiceHint: "corte moderno",
		Confidence: DefaultAIMinConfidence - 0.01,
	}}
	hinter := newHinter(t, spy, Config{})

	if _, got := hinter.Hints(context.Background(), "algo raro"); got != conversation.HintLowConfidence {
		t.Fatalf("por debajo del umbral por defecto, result = %q", got)
	}
}

// --- filtro de intenciones ---------------------------------------------------

/*
 * Dentro de una reserva en curso solo cuentan las intenciones que hablan de
 * ella. Un saludo o una pregunta de ubicación no dicen nada del campo que falta.
 */
func TestHinterFiltraLasIntencionesAjenas(t *testing.T) {
	cases := map[ai.Intent]conversation.HintResult{
		ai.IntentBooking:  conversation.HintDelivered,
		ai.IntentOpenNow:  conversation.HintDelivered,
		ai.IntentHours:    conversation.HintDelivered,
		ai.IntentServices: conversation.HintDelivered,
		ai.IntentPrice:    conversation.HintDelivered,

		ai.IntentGreeting: conversation.HintRejectedIntent,
		ai.IntentLocation: conversation.HintRejectedIntent,
		ai.IntentUnknown:  conversation.HintRejectedIntent,
	}

	for intent, want := range cases {
		t.Run(string(intent), func(t *testing.T) {
			spy := &spyInterpreter{result: ai.Interpretation{
				Intent: intent, ServiceHint: "corte moderno", DayHint: "hoy", Confidence: 1,
			}}
			hinter := newHinter(t, spy, hintCfg())

			if _, got := hinter.Hints(context.Background(), "algo coloquial"); got != want {
				t.Fatalf("intención %q: result = %q, se esperaba %q", intent, got, want)
			}
		})
	}
}

// --- degradación -------------------------------------------------------------

/*
 * Cualquier fallo del proveedor es "no hay pistas". La conversación ni se entera
 * de que hubo un error: la interfaz no puede devolverlo.
 *
 * Lo que sí cruza es la categoría, y es la misma que usa el handler para su
 * propio camino de IA: errorCategory es la única fuente. Un 503 se llama
 * "provider_503" en las dos líneas del log, y eso es lo que permite contarlos
 * juntos.
 */
func TestHinterDegradaAnteFallos(t *testing.T) {
	cases := map[string]struct {
		spy  *spyInterpreter
		want conversation.HintResult
	}{
		"JSON inválido":       {&spyInterpreter{err: ai.ErrInvalidInterpretation}, "invalid_response"},
		"error del proveedor": {&spyInterpreter{err: errors.New("502 bad gateway")}, "provider_error"},
		"429":                 {&spyInterpreter{err: &ai.APIError{StatusCode: 429, Message: "saturado"}}, "provider_429"},
		"503":                 {&spyInterpreter{err: &ai.APIError{StatusCode: 503, Message: "saturado"}}, "provider_503"},
		"cuota agotada":       {&spyInterpreter{err: ai.ErrRateLimited}, "rate_limited"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			hinter := newHinter(t, c.spy, hintCfg())

			hints, got := hinter.Hints(context.Background(), "algo coloquial")
			if got == conversation.HintDelivered {
				t.Fatal("un fallo no puede aportar pistas")
			}
			if got != c.want {
				t.Fatalf("result = %q, se esperaba %q", got, c.want)
			}
			if hints.Service != "" || hints.Day != "" {
				t.Fatalf("no debería devolver nada: %+v", hints)
			}
			// La categoría tiene que ser la misma que registra el handler.
			if string(got) != errorCategory(c.spy.err) {
				t.Fatalf("dos vocabularios distintos: %q vs %q", got, errorCategory(c.spy.err))
			}
		})
	}
}

// Un modelo lento se corta con AI_TIMEOUT, que es el mismo del handler y no se
// estira por estar dentro de una reserva.
func TestHinterCortaPorTimeout(t *testing.T) {
	spy := &spyInterpreter{
		delay:  2 * time.Second,
		result: ai.Interpretation{Intent: ai.IntentBooking, ServiceHint: "corte", Confidence: 1},
	}
	hinter := newHinter(t, spy, Config{AITimeout: 20 * time.Millisecond, AIMinConfidence: 0.75})

	started := time.Now()
	_, got := hinter.Hints(context.Background(), "algo coloquial")
	elapsed := time.Since(started)

	if got != conversation.HintResult("timeout") {
		t.Fatalf("un timeout debería etiquetarse como tal, result = %q", got)
	}
	if elapsed > time.Second {
		t.Fatalf("el timeout no cortó la espera: tardó %v", elapsed)
	}
}

// La cuota vale para las pistas igual que para el resto: agotada, no se llama.
func TestHinterRespetaElLimiteDeCuota(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, ServiceHint: "corte moderno", Confidence: 1,
	}}
	hinter := newHinter(t, ai.NewRateLimited(spy, 1, time.Minute), hintCfg())

	if _, got := hinter.Hints(context.Background(), "algo coloquial"); got != conversation.HintDelivered {
		t.Fatalf("la primera debería pasar, result = %q", got)
	}
	if _, got := hinter.Hints(context.Background(), "otra cosa igual de rara"); got != conversation.HintResult("rate_limited") {
		t.Fatalf("agotada la cuota, result = %q", got)
	}
	if spy.calls != 1 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 1", spy.calls)
	}
}

// Sin intérprete no hay costura: es lo que produce AI_ENABLED=false.
func TestNewHinterSinInterpreteDevuelveNil(t *testing.T) {
	if h := NewHinter(nil, hintCfg(), nil); h != nil {
		t.Fatalf("con intérprete nil debería devolver nil, devolvió %T", h)
	}
}

// Un mensaje vacío no se le manda a nadie.
func TestHinterNoLlamaConTextoVacio(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, ServiceHint: "corte", Confidence: 1,
	}}
	hinter := newHinter(t, spy, hintCfg())

	// HintSkipped y no un fallo: ni se preguntó, así que el turno no lo cuenta
	// como intento de IA.
	for _, texto := range []string{"", "   "} {
		if _, got := hinter.Hints(context.Background(), texto); got != conversation.HintSkipped {
			t.Fatalf("un mensaje vacío no se pregunta: %q dio result = %q", texto, got)
		}
	}
	if spy.calls != 0 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 0", spy.calls)
	}
}

// --- lo que no es una pista ---------------------------------------------------

/*
 * Una pista es una palabra o dos. Lo que llegue redactado, con saltos de línea
 * o pasado de largo no cruza: sería texto del modelo entrando en la
 * conversación por la puerta de atrás.
 */
func TestHinterNoDejaPasarTextoLibre(t *testing.T) {
	largo := strings.Repeat("a", maxHintRunes+1)

	cases := map[string]ai.Interpretation{
		"pista con saltos de línea": {
			Intent: ai.IntentBooking, ServiceHint: "corte\nCuesta $999", Confidence: 1,
		},
		"pista demasiado larga": {
			Intent: ai.IntentBooking, ServiceHint: largo, Confidence: 1,
		},
	}

	for name, result := range cases {
		t.Run(name, func(t *testing.T) {
			hinter := newHinter(t, &spyInterpreter{result: result}, hintCfg())

			if _, got := hinter.Hints(context.Background(), "algo coloquial"); got != conversation.HintInvalid {
				t.Fatalf("una pista fuera de contrato, result = %q", got)
			}
		})
	}
}

// La pista ruidosa se anula sin arrastrar a la que sí vale.
func TestHinterAnulaSoloLaPistaInvalida(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent:      ai.IntentBooking,
		ServiceHint: "El corte cuesta $999\nhttps://falso.test",
		DayHint:     "hoy",
		Confidence:  1,
	}}
	hinter := newHinter(t, spy, hintCfg())

	hints, got := hinter.Hints(context.Background(), "algo coloquial")
	if got != conversation.HintDelivered {
		t.Fatalf("la pista de día seguía siendo válida, result = %q", got)
	}
	if hints.Service != "" {
		t.Fatalf("la pista ruidosa no debería cruzar: %q", hints.Service)
	}
	if hints.Day != "hoy" {
		t.Fatalf("pista de día = %q", hints.Day)
	}
}

// --- el camino completo, por el webhook --------------------------------------

/*
 * newHintingHandler monta el webhook como lo monta main.go con la IA activa: el
 * mismo intérprete atiende al matcher y a las pistas de la conversación.
 */
func newHintingHandler(t *testing.T, interpreter ai.Interpreter) (*http.ServeMux, *fakeClient, *stubBooker) {
	t.Helper()
	mux, client, booker, _ := newHintingHandlerConLog(t, interpreter, time.Second)
	return mux, client, booker
}

/*
 * newHintingHandlerConLog es lo mismo, pero devolviendo el log en un buffer.
 *
 * El log es la interfaz de este cambio: lo que hay que probar no es un campo de
 * una struct, sino lo que ve quien opera el bot.
 */
func newHintingHandlerConLog(
	t *testing.T,
	interpreter ai.Interpreter,
	timeout time.Duration,
) (*http.ServeMux, *fakeClient, *stubBooker, *bytes.Buffer) {
	t.Helper()

	cfg := Config{
		VerifyToken: testVerifyToken, AppSecret: testAppSecret,
		AITimeout: timeout, AIMinConfidence: 0.75,
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	booker := &stubBooker{}
	conversations := conversation.NewService(
		booker,
		conversation.NewMemoryStore(conversation.DefaultTTL),
		NewHinter(interpreter, cfg, logger),
	)

	client := &fakeClient{}
	handler, err := NewHandler(
		cfg, client, NewMemoryDeduplicator(DefaultDedupTTL),
		bookableBusinesses(), conversations, interpreter, logger,
	)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)
	return mux, client, booker, &logs
}

/*
 * respuestaResuelta saca la línea del log que resume el turno.
 *
 * Es la que lee un operador para saber si la IA se usó; el adaptador escribe la
 * suya aparte, con la latencia y el modelo.
 */
func respuestaResuelta(t *testing.T, logs *bytes.Buffer) map[string]any {
	t.Helper()

	var last map[string]any
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("línea de log ilegible: %v", err)
		}
		if entry["msg"] == "respuesta resuelta" {
			last = entry
		}
	}
	if last == nil {
		t.Fatal("no se registró ninguna respuesta resuelta")
	}
	return last
}

/*
 * Con una conversación abierta, el mensaje coloquial gasta una llamada y solo
 * una.
 *
 * El enganche de la conversación va antes que el matcher y que la
 * interpretación del handler, así que dentro de una reserva la única puerta al
 * modelo es la de las pistas. Es lo que impide que un mismo turno se pague dos
 * veces.
 */
func TestConversacionActivaGastaUnaSolaLlamadaPorTurno(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, DayHint: "manana", Confidence: 0.9,
	}}
	mux, client, booker := newHintingHandler(t, spy)

	// Abre la conversación por el matcher: un solo servicio reservable, así que
	// pregunta directamente el día.
	post(mux, textPayload("wamid.hint.1", "quiero una cita"), "auto")
	if spy.calls != 0 {
		t.Fatalf("el matcher resolvía la apertura, llamadas = %d", spy.calls)
	}

	post(mux, textPayload("wamid.hint.2", "pues cuando tú tengas chance"), "auto")

	if spy.calls != 1 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 1 en el turno", spy.calls)
	}
	answer := lastReply(t, client)
	if !strings.Contains(answer, "Horarios libres") || !strings.Contains(answer, "09:00") {
		t.Fatalf("la pista de día debería llevar a los horarios reales: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Fatalf("no puede crearse una cita sin confirmación: %+v", booker.created)
	}
}

/*
 * Una pista que no valida contra el negocio deja el turno donde estaba.
 *
 * El modelo propone el nombre de un servicio que no está en el catálogo de este
 * negocio; la conversación vuelve a preguntar y no se crea nada.
 */
func TestConversacionActivaIgnoraUnaPistaQueNoValida(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, DayHint: "el día del juicio", Confidence: 0.9,
	}}
	mux, client, booker := newHintingHandler(t, spy)

	post(mux, textPayload("wamid.hint.3", "quiero una cita"), "auto")
	post(mux, textPayload("wamid.hint.4", "pues cuando tú tengas chance"), "auto")

	answer := lastReply(t, client)
	if !strings.Contains(answer, "No entendí qué día") {
		t.Fatalf("la pista no validaba: debería repetir la pregunta: %q", answer)
	}
	if strings.Contains(answer, "juicio") {
		t.Fatalf("se coló texto del modelo: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Fatalf("no puede crearse una cita: %+v", booker.created)
	}
}

/*
 * El log del turno distingue los cuatro estados que antes se veían igual.
 *
 * Hasta ahora la línea decía ai_used=false pasara lo que pasara, porque era un
 * literal: una llamada aceptada, una rechazada por confianza y un timeout se
 * registraban idénticos. Aquí se comprueba sobre el JSON de verdad.
 */
func TestLogDelTurnoDistingueLoQuePasoConLaIA(t *testing.T) {
	// El negocio de bookableBusinesses tiene un solo servicio reservable, así
	// que la conversación abre pidiendo el día: una pista de día vale.
	cases := []struct {
		nombre        string
		interpreter   ai.Interpreter
		timeout       time.Duration
		wantAttempted bool
		wantUsed      bool
		wantResult    string
	}{
		{
			nombre:      "sin IA no se intenta",
			interpreter: nil,
			timeout:     time.Second,
			wantResult:  "", // el campo no se escribe
		},
		{
			nombre: "pista aceptada",
			interpreter: &spyInterpreter{result: ai.Interpretation{
				Intent: ai.IntentBooking, DayHint: "manana", Confidence: 0.95,
			}},
			timeout:       time.Second,
			wantAttempted: true,
			wantUsed:      true,
			wantResult:    "accepted",
		},
		{
			nombre: "el negocio rechaza la pista",
			interpreter: &spyInterpreter{result: ai.Interpretation{
				Intent: ai.IntentBooking, DayHint: "el día del juicio", Confidence: 0.95,
			}},
			timeout:       time.Second,
			wantAttempted: true,
			wantResult:    "not_validated",
		},
		{
			nombre: "intención ajena",
			interpreter: &spyInterpreter{result: ai.Interpretation{
				Intent: ai.IntentUnknown, DayHint: "manana", Confidence: 0.8,
			}},
			timeout:       time.Second,
			wantAttempted: true,
			wantResult:    "rejected_intent",
		},
		{
			nombre: "confianza baja",
			interpreter: &spyInterpreter{result: ai.Interpretation{
				Intent: ai.IntentBooking, DayHint: "manana", Confidence: 0.5,
			}},
			timeout:       time.Second,
			wantAttempted: true,
			wantResult:    "low_confidence",
		},
		{
			nombre: "timeout",
			interpreter: &spyInterpreter{
				delay:  2 * time.Second,
				result: ai.Interpretation{Intent: ai.IntentBooking, DayHint: "manana", Confidence: 1},
			},
			timeout:       20 * time.Millisecond,
			wantAttempted: true,
			wantResult:    "timeout",
		},
		{
			nombre:        "error del proveedor",
			interpreter:   &spyInterpreter{err: &ai.APIError{StatusCode: 503, Message: "saturado"}},
			timeout:       time.Second,
			wantAttempted: true,
			wantResult:    "provider_503",
		},
	}

	for i, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			mux, _, booker, logs := newHintingHandlerConLog(t, c.interpreter, c.timeout)

			post(mux, textPayload("wamid.log."+strconv.Itoa(i)+".1", "quiero una cita"), "auto")
			logs.Reset() // solo interesa el turno siguiente
			post(mux, textPayload("wamid.log."+strconv.Itoa(i)+".2", "pues cuando tú tengas chance"), "auto")

			entry := respuestaResuelta(t, logs)

			if got := entry["ai_attempted"]; got != c.wantAttempted {
				t.Errorf("ai_attempted = %v, se esperaba %v", got, c.wantAttempted)
			}
			if got := entry["ai_used"]; got != c.wantUsed {
				t.Errorf("ai_used = %v, se esperaba %v", got, c.wantUsed)
			}

			got, presente := entry["ai_result"]
			switch {
			case c.wantResult == "" && presente:
				t.Errorf("sin intento no debería escribirse ai_result, hay %q", got)
			case c.wantResult != "" && got != c.wantResult:
				t.Errorf("ai_result = %v, se esperaba %q", got, c.wantResult)
			}

			// Pase lo que pase con el modelo, no se crea nada sin confirmación.
			if len(booker.created) != 0 {
				t.Errorf("no debería crearse una cita: %+v", booker.created)
			}
		})
	}
}

/*
 * Un mensaje que el camino determinista entiende no gasta ni registra intento.
 *
 * Es lo que hace que ai_attempted sirva para medir cuota: si contara los turnos
 * en que no se preguntó, no diría nada.
 */
func TestLogSinIntentoCuandoElDeterministaResuelve(t *testing.T) {
	spy := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, DayHint: "manana", Confidence: 0.95,
	}}
	mux, _, _, logs := newHintingHandlerConLog(t, spy, time.Second)

	post(mux, textPayload("wamid.log.det.1", "quiero una cita"), "auto")
	logs.Reset()
	// "1" es la opción de la lista de días: puro determinismo.
	post(mux, textPayload("wamid.log.det.2", "1"), "auto")

	entry := respuestaResuelta(t, logs)
	if entry["ai_attempted"] != false || entry["ai_used"] != false {
		t.Fatalf("no debía intentarse la IA: %v", entry)
	}
	if _, presente := entry["ai_result"]; presente {
		t.Fatalf("sin intento no debería haber ai_result: %v", entry)
	}
	if spy.calls != 0 {
		t.Fatalf("llamadas al modelo = %d, se esperaba 0", spy.calls)
	}
}

/*
 * El log dice qué proveedor contestó, y no filtra la credencial.
 *
 * Se monta el intérprete de OpenAI de verdad contra un servidor de pruebas: es
 * el único test que recorre proveedor, adaptador, conversación y log de una
 * pieza, y el que fija que cambiar AI_INTERPRETER se nota donde tiene que
 * notarse —en interpreter y model— y en ningún otro sitio.
 */
func TestLogDeUnTurnoConOpenAI(t *testing.T) {
	const clave = "sk-de-prueba-AAAABBBBCCCCDDDDEEEEFFFF"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":"completed","output":[{"type":"message","content":[
			{"type":"output_text","text":"{\"intent\":\"booking\",\"service_hint\":\"\",\"day_hint\":\"manana\",\"confidence\":0.91}"}
		]}],"usage":{"input_tokens":120,"output_tokens":18,"total_tokens":138}}`)
	}))
	t.Cleanup(srv.Close)

	interpreter, err := ai.NewOpenAIInterpreter(ai.OpenAIConfig{
		APIKey: clave, Timeout: time.Second, BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}

	mux, _, booker, logs := newHintingHandlerConLog(t, interpreter, time.Second)
	post(mux, textPayload("wamid.openai.1", "quiero una cita"), "auto")
	logs.Reset()
	post(mux, textPayload("wamid.openai.2", "pues cuando tú tengas chance"), "auto")

	// La línea del adaptador: proveedor, modelo, latencia y confianza.
	var pista map[string]any
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("línea de log ilegible: %v", err)
		}
		if entry["path"] == "booking_conversation_hint" {
			pista = entry
		}
	}
	if pista == nil {
		t.Fatal("no se registró la llamada al intérprete")
	}

	if pista["interpreter"] != "openai" {
		t.Errorf("interpreter = %v, se esperaba openai", pista["interpreter"])
	}
	if pista["model"] != ai.DefaultOpenAIModel {
		t.Errorf("model = %v, se esperaba %q", pista["model"], ai.DefaultOpenAIModel)
	}
	if pista["confidence"] != 0.91 {
		t.Errorf("confidence = %v", pista["confidence"])
	}
	if _, hay := pista["latency_ms"]; !hay {
		t.Error("falta latency_ms")
	}
	if _, hay := pista["attempts"]; !hay {
		t.Error("falta attempts")
	}
	if pista["ai_result"] != "delivered" {
		t.Errorf("ai_result = %v", pista["ai_result"])
	}

	// La línea del turno: la pista de día validó contra el horario real.
	entry := respuestaResuelta(t, logs)
	if entry["ai_attempted"] != true || entry["ai_used"] != true {
		t.Errorf("la pista debería haberse usado: %v", entry)
	}
	if entry["ai_result"] != "accepted" {
		t.Errorf("ai_result = %v, se esperaba accepted", entry["ai_result"])
	}

	// Y en ninguna línea aparece la credencial ni el texto del cliente.
	todo := logs.String()
	for _, prohibido := range []string{clave, "sk-de-prueba", "tengas chance"} {
		if strings.Contains(todo, prohibido) {
			t.Fatalf("el log filtró %q", prohibido)
		}
	}
	if len(booker.created) != 0 {
		t.Errorf("no debería crearse una cita: %+v", booker.created)
	}
}

// Con el intérprete apagado, la conversación es exactamente la misma.
func TestConversacionActivaSinIASigueIgual(t *testing.T) {
	conIA := &spyInterpreter{result: ai.Interpretation{
		Intent: ai.IntentBooking, DayHint: "el día del juicio", Confidence: 0.9,
	}}

	muxIA, clientIA, _ := newHintingHandler(t, conIA)
	post(muxIA, textPayload("wamid.hint.5", "quiero una cita"), "auto")
	post(muxIA, textPayload("wamid.hint.6", "pues cuando tú tengas chance"), "auto")

	muxSin, clientSin, _ := newHintingHandler(t, nil)
	post(muxSin, textPayload("wamid.hint.7", "quiero una cita"), "auto")
	post(muxSin, textPayload("wamid.hint.8", "pues cuando tú tengas chance"), "auto")

	if got, want := lastReply(t, clientIA), lastReply(t, clientSin); got != want {
		t.Fatalf("la respuesta cambió sin que la IA aportara nada:\n got = %q\nwant = %q", got, want)
	}
}

func TestSafeHint(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"corte moderno", "corte moderno"},
		{"  barba  ", "barba"},
		{"", ""},
		{"   ", ""},
		{"corte\nmoderno", ""},
		{"corte\rmoderno", ""},
		{strings.Repeat("a", maxHintRunes), strings.Repeat("a", maxHintRunes)},
		{strings.Repeat("a", maxHintRunes+1), ""},
	}

	for _, c := range cases {
		if got := safeHint(c.raw); got != c.want {
			t.Errorf("safeHint(%q) = %q, se esperaba %q", c.raw, got, c.want)
		}
	}
}
