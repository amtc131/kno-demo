package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
)

/*
 * Tests del benchmark. Ninguno llama a una API real.
 *
 * Lo que se prueba es la parte que puede mentir: cómo se puntúa, cómo se
 * clasifican los fallos y qué se imprime. Que Gemini u OpenAI contesten bien no
 * es asunto de la suite: eso es justo lo que la herramienta va a medir cuando
 * alguien la ejecute con una clave.
 */

// fakeInterpreter responde lo que el test decida, sin red.
type fakeInterpreter struct {
	nombre   string
	modelo   string
	calls    int
	responde func(text string) (ai.Interpretation, error)
}

func (f *fakeInterpreter) Name() string  { return f.nombre }
func (f *fakeInterpreter) Model() string { return f.modelo }

func (f *fakeInterpreter) Interpret(_ context.Context, text string) (ai.Interpretation, error) {
	f.calls++
	return f.responde(text)
}

// siempre devuelve la misma interpretación para cualquier frase.
func siempre(in ai.Interpretation) *fakeInterpreter {
	return &fakeInterpreter{
		nombre: "fake", modelo: "fake-1",
		responde: func(string) (ai.Interpretation, error) { return in, nil },
	}
}

// --- puntuación --------------------------------------------------------------

/*
 * PASS exige las tres cosas: la intención y las dos pistas.
 *
 * Descomponerlo importa: un fallo de intención y una pista de más no se
 * arreglan igual, y el corpus solo sirve si distingue cuál de los dos fue.
 */
func TestRunCasePuntuacion(t *testing.T) {
	caso := benchCase{
		text: "Tienes chance para un corte moderno hoy", intent: ai.IntentBooking,
		service: hintYes, day: hintYes,
	}

	cases := []struct {
		nombre string
		got    ai.Interpretation
		want   resultado
		// qué parte debería marcarse como correcta
		intentOK, serviceOK, dayOK bool
	}{
		{
			nombre: "todo correcto",
			got: ai.Interpretation{
				Intent: ai.IntentBooking, ServiceHint: "corte moderno", DayHint: "hoy", Confidence: 0.9,
			},
			want: resPass, intentOK: true, serviceOK: true, dayOK: true,
		},
		{
			nombre: "intención equivocada",
			got: ai.Interpretation{
				Intent: ai.IntentPrice, ServiceHint: "corte moderno", DayHint: "hoy", Confidence: 0.9,
			},
			want: resFail, serviceOK: true, dayOK: true,
		},
		{
			nombre: "falta la pista de servicio",
			got: ai.Interpretation{
				Intent: ai.IntentBooking, DayHint: "hoy", Confidence: 0.9,
			},
			want: resFail, intentOK: true, dayOK: true,
		},
		{
			nombre: "falta la pista de día",
			got: ai.Interpretation{
				Intent: ai.IntentBooking, ServiceHint: "corte moderno", Confidence: 0.9,
			},
			want: resFail, intentOK: true, serviceOK: true,
		},
	}

	for _, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			r := runCase(siempre(c.got), caso, 0.75, time.Second)

			if r.estado != c.want {
				t.Fatalf("estado = %s, se esperaba %s", r.estado, c.want)
			}
			if r.intentOK != c.intentOK || r.serviceOK != c.serviceOK || r.dayOK != c.dayOK {
				t.Errorf("desglose intent=%t service=%t day=%t, se esperaba %t/%t/%t",
					r.intentOK, r.serviceOK, r.dayOK, c.intentOK, c.serviceOK, c.dayOK)
			}
		})
	}
}

/*
 * Una lectura alternativa declarada en el corpus también es PASS.
 *
 * Sin esto, una frase genuinamente ambigua mediría el gusto de quien escribió
 * el corpus en vez de la calidad del proveedor.
 */
func TestRunCaseAceptaLecturasAlternativas(t *testing.T) {
	caso := benchCase{
		text: "Se puede pasar al rato?", intent: ai.IntentBooking,
		alsoOK: []ai.Intent{ai.IntentOpenNow}, service: hintNo, day: hintAny,
	}

	for _, intent := range []ai.Intent{ai.IntentBooking, ai.IntentOpenNow} {
		t.Run(string(intent), func(t *testing.T) {
			r := runCase(siempre(ai.Interpretation{Intent: intent, Confidence: 0.9}), caso, 0.75, time.Second)
			if r.estado != resPass {
				t.Fatalf("estado = %s, se esperaba PASS con %q", r.estado, intent)
			}
		})
	}

	// Y una que no está declarada sigue siendo FAIL.
	r := runCase(siempre(ai.Interpretation{Intent: ai.IntentLocation, Confidence: 0.9}), caso, 0.75, time.Second)
	if r.estado != resFail {
		t.Fatalf("estado = %s, se esperaba FAIL", r.estado)
	}
}

// hintAny no puntúa: las dos respuestas son defendibles.
func TestHintExpectationCumple(t *testing.T) {
	cases := []struct {
		exp     hintExpectation
		present bool
		want    bool
	}{
		{hintYes, true, true},
		{hintYes, false, false},
		{hintNo, false, true},
		{hintNo, true, false},
		{hintAny, true, true},
		{hintAny, false, true},
	}

	for _, c := range cases {
		if got := c.exp.cumple(c.present); got != c.want {
			t.Errorf("%s.cumple(%t) = %t, se esperaba %t", c.exp, c.present, got, c.want)
		}
	}
}

/*
 * usable_by_go y accuracy son métricas distintas.
 *
 * Una respuesta puede acertar el corpus y no llegar al umbral de confianza: el
 * bot no la habría usado. Confundirlas escondería justo el caso que hace dudar
 * de un proveedor.
 */
func TestUsableEsIndependienteDeAcertar(t *testing.T) {
	caso := benchCase{text: "Quiero agendar una cita", intent: ai.IntentBooking,
		service: hintNo, day: hintNo}

	r := runCase(siempre(ai.Interpretation{Intent: ai.IntentBooking, Confidence: 0.5}), caso, 0.75, time.Second)

	if r.estado != resPass {
		t.Fatalf("estado = %s: la clasificación era correcta", r.estado)
	}
	if r.usable {
		t.Fatal("con confianza por debajo del umbral el bot no la habría usado")
	}
}

// --- errores y timeouts ------------------------------------------------------

func TestRunCaseClasificaFallos(t *testing.T) {
	caso := benchCase{text: "algo", intent: ai.IntentBooking, service: hintNo, day: hintNo}

	cases := map[string]struct {
		err  error
		want resultado
	}{
		"timeout del contexto": {context.DeadlineExceeded, resTimeout},
		"timeout envuelto":     {&ai.AttemptsError{Attempts: 1, Err: context.DeadlineExceeded}, resTimeout},
		"error del proveedor":  {&ai.APIError{StatusCode: 503, Message: "saturado"}, resError},
		"respuesta inválida":   {ai.ErrInvalidInterpretation, resError},
		"cuota agotada":        {ai.ErrRateLimited, resError},
	}

	for nombre, c := range cases {
		t.Run(nombre, func(t *testing.T) {
			fake := &fakeInterpreter{
				nombre: "fake", modelo: "fake-1",
				responde: func(string) (ai.Interpretation, error) { return ai.Interpretation{}, c.err },
			}

			r := runCase(fake, caso, 0.75, time.Second)
			if r.estado != c.want {
				t.Fatalf("estado = %s, se esperaba %s", r.estado, c.want)
			}
			// Un fallo no puntúa ni a favor ni en contra de la clasificación.
			if r.intentOK || r.usable {
				t.Errorf("un fallo no debería contar como acierto: %+v", r)
			}
		})
	}
}

/*
 * Cada fallo recibe su categoría, y el código HTTP cuando lo hay.
 *
 * Es la diferencia entre "28 errores" y "28 veces cuota agotada": lo primero no
 * se puede atender, lo segundo sí. Los nombres son los mismos que escribe el
 * bot en su log, para poder cruzar una tanda con lo que se vio en producción.
 */
func TestCategoriaError(t *testing.T) {
	cases := []struct {
		nombre     string
		err        error
		want       string
		wantStatus int
	}{
		{"sin error", nil, "", 0},
		{"timeout del contexto", context.DeadlineExceeded, catTimeout, 0},
		{"contexto cancelado", context.Canceled, catTimeout, 0},
		{"timeout envuelto en intentos",
			&ai.AttemptsError{Attempts: 2, Err: context.DeadlineExceeded}, catTimeout, 0},
		{"cuota nuestra", ai.ErrRateLimited, catRateLimited, 0},
		{"cuota envuelta",
			&ai.AttemptsError{Attempts: 1, Err: ai.ErrRateLimited}, catRateLimited, 0},
		{"respuesta fuera de contrato", ai.ErrInvalidInterpretation, catInvalid, 0},
		{"429 del proveedor",
			&ai.APIError{StatusCode: 429, Message: "quota exceeded"}, cat429, 429},
		{"503 del proveedor",
			&ai.APIError{StatusCode: 503, Message: "overloaded"}, cat503, 503},
		{"401 del proveedor",
			&ai.APIError{StatusCode: 401, Message: "bad key"}, catProviderFail, 401},
		{"500 del proveedor",
			&ai.APIError{StatusCode: 500, Message: "boom"}, catProviderFail, 500},
		{"429 tras los reintentos",
			&ai.AttemptsError{Attempts: 2, Err: &ai.APIError{StatusCode: 429}}, cat429, 429},
		{"error de transporte", errors.New("connection reset"), catProviderFail, 0},
	}

	for _, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			if got := categoriaError(c.err); got != c.want {
				t.Errorf("categoriaError = %q, se esperaba %q", got, c.want)
			}
			if got := statusError(c.err); got != c.wantStatus {
				t.Errorf("statusError = %d, se esperaba %d", got, c.wantStatus)
			}
		})
	}
}

/*
 * Una cuota agotada por nuestro propio limitador no es un 429 del proveedor.
 *
 * Aunque el error acabe llevando los dos, manda el tipo: confundirlos llevaría
 * a pedir más cuota al proveedor cuando quien está frenando somos nosotros.
 */
func TestCategoriaErrorPrefiereElTipoSobreElCodigo(t *testing.T) {
	// Un error que es ErrRateLimited y además trae un 429 debajo.
	err := &ai.AttemptsError{Attempts: 1, Err: ai.ErrRateLimited}

	if got := categoriaError(err); got != catRateLimited {
		t.Fatalf("categoriaError = %q, se esperaba %q", got, catRateLimited)
	}
}

// El estado sale de la categoría: solo el corte es TIMEOUT.
func TestEstadoSeDerivaDeLaCategoria(t *testing.T) {
	caso := benchCase{text: "algo", intent: ai.IntentBooking, service: hintNo, day: hintNo}

	cases := map[string]struct {
		err          error
		wantEstado   resultado
		wantCategory string
		wantStatus   int
	}{
		"corte":    {context.DeadlineExceeded, resTimeout, catTimeout, 0},
		"cuota":    {ai.ErrRateLimited, resError, catRateLimited, 0},
		"429":      {&ai.APIError{StatusCode: 429}, resError, cat429, 429},
		"503":      {&ai.APIError{StatusCode: 503}, resError, cat503, 503},
		"inválida": {ai.ErrInvalidInterpretation, resError, catInvalid, 0},
	}

	for nombre, c := range cases {
		t.Run(nombre, func(t *testing.T) {
			fake := &fakeInterpreter{
				nombre: "fake", modelo: "fake-1",
				responde: func(string) (ai.Interpretation, error) { return ai.Interpretation{}, c.err },
			}

			r := runCase(fake, caso, 0.75, time.Second)
			if r.estado != c.wantEstado {
				t.Errorf("estado = %s, se esperaba %s", r.estado, c.wantEstado)
			}
			if r.category != c.wantCategory {
				t.Errorf("category = %q, se esperaba %q", r.category, c.wantCategory)
			}
			if r.status != c.wantStatus {
				t.Errorf("status = %d, se esperaba %d", r.status, c.wantStatus)
			}
		})
	}
}

/*
 * El resumen desglosa los fallos por categoría, ceros incluidos.
 *
 * Reproduce el caso real que motivó esto: una tanda que va bien y de pronto
 * falla en serie. Con el desglose se ve de qué murió.
 */
func TestResumenCuentaPorCategoria(t *testing.T) {
	var acc benchResumen

	// 18 correctos y luego 28 fallos seguidos de cuota, como el benchmark real.
	for i := 0; i < 18; i++ {
		acc.anota(caseRun{estado: resPass, intentOK: true, usable: true})
	}
	for i := 0; i < 28; i++ {
		acc.anota(caseRun{estado: resError, category: catRateLimited})
	}

	if acc.porCategoria[catRateLimited] != 28 {
		t.Fatalf("rate_limited = %d, se esperaban 28", acc.porCategoria[catRateLimited])
	}

	salida := capturaSalida(t, acc.imprime)

	if !strings.Contains(salida, "errors=28") {
		t.Errorf("debería contar los 28 errores:\n%s", salida)
	}
	if !strings.Contains(salida, "error_rate_limited=28") {
		t.Errorf("debería desglosar la cuota:\n%s", salida)
	}
	// Las categorías que no ocurrieron también salen: descartan hipótesis.
	for _, cero := range []string{
		"error_provider_503=0", "error_provider_429=0",
		"error_invalid_response=0", "error_provider_error=0", "error_timeout=0",
	} {
		if !strings.Contains(salida, cero) {
			t.Errorf("falta %q en el resumen:\n%s", cero, salida)
		}
	}
}

// Una tanda con fallos variados los reparte, sin mezclarlos.
func TestResumenRepartePorCategoria(t *testing.T) {
	var acc benchResumen
	acc.anota(caseRun{estado: resTimeout, category: catTimeout})
	acc.anota(caseRun{estado: resTimeout, category: catTimeout})
	acc.anota(caseRun{estado: resError, category: cat503, status: 503})
	acc.anota(caseRun{estado: resError, category: catRateLimited})
	acc.anota(caseRun{estado: resPass, intentOK: true})

	salida := capturaSalida(t, acc.imprime)

	for _, esperado := range []string{
		"timeouts=2", "errors=2",
		"error_timeout=2", "error_provider_503=1", "error_rate_limited=1",
		"error_provider_429=0", "error_invalid_response=0",
	} {
		if !strings.Contains(salida, esperado) {
			t.Errorf("falta %q:\n%s", esperado, salida)
		}
	}
}

/*
 * La línea del caso enseña la categoría y el código, y nada más del fallo.
 *
 * El mensaje del proveedor puede traer datos de la cuenta o fragmentos de la
 * credencial: para saber qué pasa basta con la categoría.
 */
func TestLineaDeErrorNoFiltraElMensajeDelProveedor(t *testing.T) {
	const mensaje = "Quota exceeded for project 4815162342 with key sk-AAAABBBBCCCC"

	fake := &fakeInterpreter{
		nombre: "fake", modelo: "fake-1",
		responde: func(string) (ai.Interpretation, error) {
			return ai.Interpretation{}, &ai.APIError{StatusCode: 429, Message: mensaje}
		},
	}

	salida := capturaSalida(t, func() { runBenchmark(fake, 1, 0.75, time.Second) })

	if !strings.Contains(salida, "error_category=provider_429") {
		t.Errorf("debería decir la categoría:\n%s", primeraLinea(salida))
	}
	if !strings.Contains(salida, "status=429") {
		t.Errorf("debería decir el código HTTP:\n%s", primeraLinea(salida))
	}
	for _, prohibido := range []string{
		mensaje, "Quota exceeded", "4815162342", "sk-AAAABBBBCCCC",
	} {
		if strings.Contains(salida, prohibido) {
			t.Fatalf("la salida filtró %q", prohibido)
		}
	}
}

// Sin código HTTP no se inventa uno: status solo aparece cuando lo hay.
func TestLineaDeErrorSinStatusNoLoImprime(t *testing.T) {
	fake := &fakeInterpreter{
		nombre: "fake", modelo: "fake-1",
		responde: func(string) (ai.Interpretation, error) {
			return ai.Interpretation{}, ai.ErrRateLimited
		},
	}

	salida := capturaSalida(t, func() { runBenchmark(fake, 1, 0.75, time.Second) })

	if !strings.Contains(salida, "error_category=rate_limited") {
		t.Errorf("debería decir la categoría:\n%s", primeraLinea(salida))
	}
	if strings.Contains(salida, "status=") {
		t.Errorf("no había código HTTP que enseñar:\n%s", primeraLinea(salida))
	}
}

// El timeout se cuenta aparte del resto de errores: es la diferencia que se
// está investigando entre proveedores.
func TestResumenSeparaTimeoutsDeErrores(t *testing.T) {
	var acc benchResumen
	acc.anota(caseRun{estado: resTimeout, latency: 5 * time.Second})
	acc.anota(caseRun{estado: resTimeout, latency: 5 * time.Second})
	acc.anota(caseRun{estado: resError, latency: 100 * time.Millisecond})
	acc.anota(caseRun{estado: resPass, latency: 10 * time.Millisecond, intentOK: true, usable: true})

	if acc.base.timeouts != 2 {
		t.Errorf("timeouts = %d, se esperaban 2", acc.base.timeouts)
	}
	if acc.base.provider != 1 {
		t.Errorf("errors = %d, se esperaba 1", acc.base.provider)
	}
	if acc.evaluados() != 1 {
		t.Errorf("evaluados = %d: solo cuenta lo que contestó", acc.evaluados())
	}
	// Las latencias de los cortes sí entran: un p95 que las esconda diría que el
	// proveedor es más rápido de lo que es.
	if len(acc.base.latencias) != 4 {
		t.Errorf("latencias = %d, se esperaban 4", len(acc.base.latencias))
	}
}

// --- agregados ---------------------------------------------------------------

func TestPercentiles(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }

	orden := ordenadas([]time.Duration{ms(500), ms(100), ms(900), ms(200), ms(300)})

	if orden[0] != ms(100) || orden[4] != ms(900) {
		t.Fatalf("no quedaron ordenadas: %v", orden)
	}
	if got := percentil(orden, 50); got != ms(300) {
		t.Errorf("p50 = %v, se esperaba 300ms", got)
	}
	if got := percentil(orden, 95); got != ms(900) {
		t.Errorf("p95 = %v, se esperaba 900ms", got)
	}

	// ordenadas no altera la lista original.
	original := []time.Duration{ms(300), ms(100)}
	ordenadas(original)
	if original[0] != ms(300) {
		t.Errorf("se modificó la lista original: %v", original)
	}
}

func TestAcumulacionDeTokens(t *testing.T) {
	var acc benchResumen

	acc.anota(caseRun{estado: resPass, attempts: 1,
		usage: ai.Usage{InputTokens: 100, OutputTokens: 20, TotalTokens: 120}})
	acc.anota(caseRun{estado: resFail, attempts: 2,
		usage: ai.Usage{InputTokens: 110, OutputTokens: 25, TotalTokens: 135}})
	// Un timeout no trae tokens, pero sí intentos.
	acc.anota(caseRun{estado: resTimeout, attempts: 2})

	if acc.base.tokensIn != 210 || acc.base.tokensOut != 45 || acc.base.tokensAll != 255 {
		t.Errorf("tokens = in:%d out:%d total:%d",
			acc.base.tokensIn, acc.base.tokensOut, acc.base.tokensAll)
	}
	if acc.attempts != 5 {
		t.Errorf("attempts_total = %d, se esperaban 5", acc.attempts)
	}
	if acc.base.requests != 3 {
		t.Errorf("requests = %d, se esperaban 3", acc.base.requests)
	}
}

func TestRatioNoDivideEntreCero(t *testing.T) {
	if got := ratio(0, 0); got != "n/a" {
		t.Errorf("ratio(0,0) = %q, se esperaba n/a", got)
	}
	if got := ratio(3, 4); got != "0.75" {
		t.Errorf("ratio(3,4) = %q", got)
	}
}

// --- ejecución completa ------------------------------------------------------

/*
 * Varias pasadas multiplican las llamadas y el resumen lo dice.
 *
 * Es lo que permite distinguir un proveedor estable de uno que acierta a veces:
 * con una sola pasada, cualquier conclusión es una anécdota.
 */
func TestBenchmarkVariasPasadas(t *testing.T) {
	fake := siempre(ai.Interpretation{Intent: ai.IntentBooking, Confidence: 0.9})

	var acc benchResumen
	salida := capturaSalida(t, func() {
		acc = runBenchmark(fake, 3, 0.75, time.Second)
	})

	casos := len(corpus())
	if fake.calls != casos*3 {
		t.Fatalf("llamadas = %d, se esperaban %d (cada caso, cada pasada)", fake.calls, casos*3)
	}
	if acc.cases != casos || acc.runs != 3 || acc.base.requests != casos*3 {
		t.Errorf("cases=%d runs=%d requests=%d", acc.cases, acc.runs, acc.base.requests)
	}

	// El coste se anuncia antes de gastarlo.
	if !strings.Contains(salida, "requests=") {
		t.Errorf("debería anunciar cuántas llamadas hará:\n%s", primeraLinea(salida))
	}
	if !strings.Contains(salida, "run 1/3") || !strings.Contains(salida, "run 3/3") {
		t.Error("debería identificar cada pasada")
	}
}

// El resumen imprime las métricas que se comparan entre proveedores.
func TestBenchmarkResumenImprimeLasMetricas(t *testing.T) {
	fake := siempre(ai.Interpretation{
		Intent: ai.IntentBooking, Confidence: 0.9,
		Usage: ai.Usage{InputTokens: 100, OutputTokens: 20, TotalTokens: 120},
	})

	var acc benchResumen
	capturaSalida(t, func() { acc = runBenchmark(fake, 1, 0.75, time.Second) })
	salida := capturaSalida(t, acc.imprime)

	for _, campo := range []string{
		"provider=fake", "model=fake-1", "cases=", "runs=", "requests=",
		"passed=", "failed=", "errors=", "timeouts=",
		"accuracy=", "intent_accuracy=", "usable=", "usable_rate=",
		"p50_ms=", "p95_ms=", "max_ms=", "attempts_total=",
		"input_tokens_total=", "output_tokens_total=", "tokens_total=",
	} {
		if !strings.Contains(salida, campo) {
			t.Errorf("falta %q en el resumen:\n%s", campo, salida)
		}
	}
}

/*
 * accuracy y usable_rate no son lo mismo, y el resumen tiene que enseñarlo.
 *
 * Se fuerza el caso incómodo: todas las clasificaciones correctas y ninguna
 * usable por confianza baja.
 */
func TestResumenDistingueAccuracyDeUsableRate(t *testing.T) {
	var acc benchResumen
	for i := 0; i < 4; i++ {
		acc.anota(caseRun{estado: resPass, intentOK: true, usable: false})
	}

	salida := capturaSalida(t, acc.imprime)

	if !strings.Contains(salida, "accuracy=1.00") {
		t.Errorf("la clasificación era correcta:\n%s", salida)
	}
	if !strings.Contains(salida, "usable_rate=0.00") {
		t.Errorf("ninguna superaba el umbral:\n%s", salida)
	}
}

// --- sanitización ------------------------------------------------------------

/*
 * El benchmark no imprime el texto de las pistas ni nada del proveedor.
 *
 * Solo si vinieron, que es lo que se puntúa. La frase sí sale, porque es del
 * corpus versionado y no de ningún cliente.
 */
func TestBenchmarkNoImprimeElTextoDeLasPistas(t *testing.T) {
	const (
		servicio = "corte moderno con barba de lujo por 999"
		dia      = "el proximo jueves santo"
	)

	fake := siempre(ai.Interpretation{
		Intent: ai.IntentBooking, ServiceHint: servicio, DayHint: dia, Confidence: 0.9,
	})

	salida := capturaSalida(t, func() { runBenchmark(fake, 1, 0.75, time.Second) })

	for _, prohibido := range []string{servicio, dia, "barba de lujo", "jueves santo", "999"} {
		if strings.Contains(salida, prohibido) {
			t.Fatalf("la salida filtró %q", prohibido)
		}
	}
	// Pero sí dice que vinieron, que es lo que hace falta para puntuar.
	if !strings.Contains(salida, "present=true") {
		t.Error("debería informar de que hubo pistas")
	}
}

// --- el corpus ---------------------------------------------------------------

/*
 * El corpus tiene que ser utilizable: sin casos vacíos, sin frases repetidas y
 * con intenciones que existan.
 *
 * Una frase repetida pesaría el doble en accuracy sin que nadie lo hubiera
 * decidido; una intención mal escrita haría que ese caso no lo pasara ningún
 * proveedor jamás.
 */
func TestCorpusEsValido(t *testing.T) {
	casos := corpus()

	if len(casos) < 40 {
		t.Fatalf("el corpus tiene %d casos, se esperaban al menos 40", len(casos))
	}

	validas := make(map[ai.Intent]bool, len(corpusIntents()))
	for _, intent := range corpusIntents() {
		validas[intent] = true
	}

	vistos := make(map[string]int, len(casos))
	for i, c := range casos {
		if strings.TrimSpace(c.text) == "" {
			t.Errorf("caso %d: la frase está vacía", i+1)
		}
		if !validas[c.intent] {
			t.Errorf("caso %d (%q): intención %q fuera del enum", i+1, c.text, c.intent)
		}
		for _, alt := range c.alsoOK {
			if !validas[alt] {
				t.Errorf("caso %d (%q): alternativa %q fuera del enum", i+1, c.text, alt)
			}
			if alt == c.intent {
				t.Errorf("caso %d (%q): la alternativa repite la intención esperada", i+1, c.text)
			}
		}
		if n := vistos[strings.ToLower(c.text)]; n > 0 {
			t.Errorf("caso %d: la frase %q está repetida", i+1, c.text)
		}
		vistos[strings.ToLower(c.text)]++
	}
}

/*
 * El corpus cubre todas las intenciones del enum.
 *
 * Si mañana se añade una y nadie la cubre, comparar proveedores no diría nada
 * sobre ella.
 */
func TestCorpusCubreTodasLasIntenciones(t *testing.T) {
	cubiertas := make(map[ai.Intent]int)
	for _, c := range corpus() {
		cubiertas[c.intent]++
	}

	for _, intent := range corpusIntents() {
		if cubiertas[intent] == 0 {
			t.Errorf("ninguna frase espera la intención %q", intent)
		}
	}
}

/*
 * El corpus incluye las frases reales que motivaron todo esto.
 *
 * Son las que fallaron en el E2E, y si alguien las quita del corpus la
 * comparación deja de responder a la pregunta que la originó.
 */
func TestCorpusIncluyeLasFrasesDelE2E(t *testing.T) {
	exigidas := []string{
		"Quiero arreglarme la barba mañana",
		"Quiero algo para la barba",
		"Me das una arreglada mañana",
		"Hazme un huequito para barba y corte el lunes",
		"Tienes chance para un corte moderno hoy",
		"Hazme lo de siempre",
	}

	presentes := make(map[string]bool, len(corpus()))
	for _, c := range corpus() {
		presentes[c.text] = true
	}

	for _, frase := range exigidas {
		if !presentes[frase] {
			t.Errorf("falta la frase del E2E: %q", frase)
		}
	}
}

// Hay casos que combinan servicio y día, que es el escenario que más importa a
// la conversación de reserva.
func TestCorpusTieneCasosConServicioYDia(t *testing.T) {
	var n int
	for _, c := range corpus() {
		if c.service == hintYes && c.day == hintYes {
			n++
		}
	}
	if n < 3 {
		t.Fatalf("solo hay %d casos con servicio y día en la misma frase", n)
	}
}

// primeraLinea ayuda a que un fallo enseñe la cabecera y no toda la tabla.
func primeraLinea(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
