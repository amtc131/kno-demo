package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
)

/*
 * Comparación entre intérpretes sobre el mismo corpus.
 *
 * Existe para una decisión concreta: con qué proveedor sale el piloto. Y para
 * que esa decisión no se tome con una anécdota, mide tres cosas que no son la
 * misma:
 *
 *  - calidad: cuántas frases se clasifican como dice el corpus (accuracy);
 *  - utilidad: cuántas habría usado el bot de verdad (usable_rate), que es más
 *    baja porque la confianza tiene que superar AI_MIN_CONFIDENCE;
 *  - estabilidad: timeouts y errores aparte de las latencias, porque un
 *    proveedor puede tener mejor p50 y aun así fallar más.
 *
 * Cada caso es una llamada independiente: sin estado entre frases, sin
 * conversación, sin catálogo y sin BookingService. Secuencial a propósito —con
 * concurrencia no se sabría si un 429 es del proveedor o de habernos amontonado
 * nosotros— y con el mismo decorador de reintento que producción, ni uno más.
 */

// resultado es el estado de una llamada. El timeout se separa del resto de
// errores porque es la diferencia que se está investigando.
type resultado string

const (
	resPass    resultado = "PASS"
	resFail    resultado = "FAIL"
	resError   resultado = "ERROR"
	resTimeout resultado = "TIMEOUT"
)

/*
 * Categorías de fallo.
 *
 * Son literalmente las que escribe el bot en su log (whatsapp.errorCategory),
 * y coinciden a propósito: sin el mismo vocabulario no se puede cruzar una
 * tanda del benchmark con lo que se vio en producción, que es justo lo que hace
 * falta cuando un proveedor empieza a fallar en serie.
 *
 * La clasificación de verdad son los tipos de internal/ai; esto solo les pone
 * nombre. Ver la deuda anotada en catErrorCategory.
 */
const (
	catTimeout      = "timeout"
	catRateLimited  = "rate_limited"
	catInvalid      = "invalid_response"
	cat429          = "provider_429"
	cat503          = "provider_503"
	catProviderFail = "provider_error"
)

/*
 * categorias es el orden fijo del resumen.
 *
 * Se imprimen todas, también las que valen cero: una tabla con la misma forma
 * en cada ejecución se puede comparar de un vistazo, y un cero dicho en voz
 * alta descarta una hipótesis igual que un número alto la confirma.
 */
func categorias() []string {
	return []string{catTimeout, catRateLimited, cat429, cat503, catProviderFail, catInvalid}
}

/*
 * categoriaError traduce un fallo a una etiqueta segura.
 *
 * Mismo orden de comprobación que en producción: primero lo que se reconoce por
 * el tipo del error, y solo después el código HTTP. Un 429 que llega envuelto
 * en ErrRateLimited es cuota nuestra, no del proveedor, y confundirlos llevaría
 * a subir un límite que no es el que está frenando.
 *
 * DEUDA: esta tabla existe también en whatsapp.errorCategory, que es privada y
 * de otro paquete. Consolidarla es mover aquella función a internal/ai y que
 * las dos la llamen; queda fuera de esta tarea porque toca producción.
 */
func categoriaError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return catTimeout
	case errors.Is(err, ai.ErrRateLimited):
		return catRateLimited
	case errors.Is(err, ai.ErrInvalidInterpretation):
		return catInvalid
	}

	switch statusError(err) {
	case 429:
		return cat429
	case 503:
		return cat503
	default:
		return catProviderFail
	}
}

/*
 * statusError devuelve el código HTTP del proveedor, o 0 si el fallo no vino de
 * una respuesta suya.
 *
 * El código es seguro —es un número—, a diferencia del mensaje del proveedor,
 * que puede traer datos de la cuenta y no se imprime nunca aquí.
 */
func statusError(err error) int {
	var apiErr *ai.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}

// caseRun es lo que pasó con una frase en una pasada.
type caseRun struct {
	estado  resultado
	latency time.Duration

	// category y status describen el fallo cuando lo hubo. Vacío y cero cuando
	// la llamada salió bien.
	category string
	status   int

	// intentOK, serviceOK y dayOK descomponen el veredicto: un FAIL por la
	// intención y uno por una pista sobran no se arreglan igual.
	intentOK  bool
	serviceOK bool
	dayOK     bool

	got             ai.Intent
	confidence      float64
	usable          bool
	attempts        int
	usage           ai.Usage
	serviceReceived bool
	dayReceived     bool
}

/*
 * runBenchmark recorre el corpus tantas veces como se le pida.
 *
 * El coste se anuncia antes de gastar nada: son llamadas de pago y conviene
 * verlas escritas antes de que empiecen.
 */
func runBenchmark(interpreter ai.Interpreter, runs int, minConfidence float64, timeout time.Duration) benchResumen {
	casos := corpus()

	acc := benchResumen{
		provider: interpreter.Name(),
		model:    ai.ModelOf(interpreter),
		cases:    len(casos),
		runs:     runs,
	}

	fmt.Printf("benchmark: provider=%s model=%s cases=%d runs=%d requests=%d timeout=%s min_confidence=%.2f\n",
		acc.provider, acc.model, len(casos), runs, len(casos)*runs, timeout, minConfidence)
	fmt.Println("(secuencial, una llamada por caso; el proveedor es el de AI_INTERPRETER y no hay respaldo)")
	fmt.Println()

	for run := 1; run <= runs; run++ {
		if runs > 1 {
			fmt.Printf("--- run %d/%d ---\n", run, runs)
		}
		for i, c := range casos {
			r := runCase(interpreter, c, minConfidence, timeout)
			acc.anota(r)
			imprimeCaso(i+1, run, c, r, timeout)
		}
		if run < runs {
			fmt.Println()
		}
	}

	return acc
}

/*
 * runCase clasifica una frase y la puntúa contra su expectativa.
 *
 * El contexto es el presupuesto total de la llamada, igual que en producción:
 * cubre el reintento del decorador si lo hubiera.
 */
func runCase(interpreter ai.Interpreter, c benchCase, minConfidence float64, timeout time.Duration) caseRun {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	started := time.Now()
	got, err := interpreter.Interpret(ctx, c.text)
	latency := time.Since(started)

	r := caseRun{
		latency:  latency,
		attempts: atLeastOne(ai.AttemptsOf(err)),
		usage:    got.Usage,
	}

	if err != nil {
		r.category = categoriaError(err)
		r.status = statusError(err)

		// El corte se separa del resto: es la diferencia que se investiga entre
		// proveedores, y no se arregla igual que un 429.
		r.estado = resError
		if r.category == catTimeout {
			r.estado = resTimeout
		}
		return r
	}

	r.got = got.Intent
	r.confidence = got.Confidence
	r.attempts = atLeastOne(got.Attempts)
	r.serviceReceived = strings.TrimSpace(got.ServiceHint) != ""
	r.dayReceived = strings.TrimSpace(got.DayHint) != ""

	// usable_by_go es lo mismo que decide el bot: intención accionable y
	// confianza por encima del umbral. Es independiente de acertar el corpus.
	r.usable = got.Intent != ai.IntentUnknown && got.Confidence >= minConfidence

	r.intentOK = c.aceptaIntent(got.Intent)
	r.serviceOK = c.service.cumple(r.serviceReceived)
	r.dayOK = c.day.cumple(r.dayReceived)

	r.estado = resFail
	if r.intentOK && r.serviceOK && r.dayOK {
		r.estado = resPass
	}
	return r
}

/*
 * imprimeCaso deja una línea por llamada.
 *
 * Sin el texto de las pistas y sin la respuesta del modelo: de las pistas solo
 * si vinieron, que es lo que se está puntuando. El texto del caso sí sale,
 * porque es del corpus versionado y no de ningún cliente.
 */
func imprimeCaso(n, run int, c benchCase, r caseRun, timeout time.Duration) {
	prefijo := fmt.Sprintf("%02d", n)
	if run > 1 {
		prefijo = fmt.Sprintf("%02d.%d", n, run)
	}

	if r.estado == resError || r.estado == resTimeout {
		/*
		 * Del fallo salen la categoría y, si lo hubo, el código HTTP. El
		 * mensaje del proveedor no: puede traer datos de la cuenta o de la
		 * credencial, y para saber qué está pasando basta con la categoría.
		 */
		status := ""
		if r.status > 0 {
			status = fmt.Sprintf(" status=%d", r.status)
		}
		fmt.Printf("%s %-7s %-46q expected=%s error_category=%s%s latency_ms=%d attempts=%d\n",
			prefijo, r.estado, recorta(c.text), c.intent, r.category, status,
			r.latency.Milliseconds(), r.attempts)
		return
	}

	fmt.Printf("%s %-7s %-46q expected=%s got=%s intent_ok=%t "+
		"service_hint expected=%s present=%t ok=%t "+
		"day_hint expected=%s present=%t ok=%t "+
		"confidence=%.2f usable_by_go=%t latency_ms=%d attempts=%d "+
		"input_tokens=%d output_tokens=%d total_tokens=%d\n",
		prefijo, r.estado, recorta(c.text), c.intent, r.got, r.intentOK,
		c.service, r.serviceReceived, r.serviceOK,
		c.day, r.dayReceived, r.dayOK,
		r.confidence, r.usable, r.latency.Milliseconds(), r.attempts,
		r.usage.InputTokens, r.usage.OutputTokens, r.usage.TotalTokens)
}

// recorta acota la frase para que la tabla siga leyéndose.
func recorta(text string) string {
	const max = 44
	if len([]rune(text)) <= max {
		return text
	}
	return string([]rune(text)[:max-1]) + "…"
}

/*
 * benchResumen acumula lo que hace falta para comparar dos ejecuciones.
 *
 * Reutiliza resumen para la taxonomía de errores y las latencias: si un día se
 * añade una categoría de fallo, aparece en los dos sitios a la vez.
 */
type benchResumen struct {
	provider string
	model    string
	cases    int
	runs     int

	base resumen

	passed   int
	failed   int
	intentOK int
	usable   int
	attempts int

	// porCategoria cuenta los fallos por tipo. Es lo que convierte "28 errores"
	// en algo accionable: no se atiende igual una cuota agotada que un 503.
	porCategoria map[string]int
}

func (b *benchResumen) anota(r caseRun) {
	// La latencia y los tokens entran siempre, timeouts incluidos: un p95 que
	// esconda los cortes diría que el proveedor es más rápido de lo que es.
	b.base.requests++
	b.base.latencias = append(b.base.latencias, r.latency)
	b.base.tokensIn += r.usage.InputTokens
	b.base.tokensOut += r.usage.OutputTokens
	b.base.tokensAll += r.usage.TotalTokens
	b.attempts += r.attempts

	if r.category != "" {
		if b.porCategoria == nil {
			b.porCategoria = make(map[string]int, len(categorias()))
		}
		b.porCategoria[r.category]++
	}

	switch r.estado {
	case resTimeout:
		b.base.timeouts++
	case resError:
		b.base.provider++
	case resPass:
		b.passed++
		b.base.successes++
	case resFail:
		b.failed++
		b.base.successes++
	}

	if r.intentOK {
		b.intentOK++
	}
	if r.usable {
		b.usable++
	}
}

// evaluados son las llamadas que devolvieron algo que puntuar. Es el
// denominador de accuracy y usable_rate: una llamada que nunca contestó no es
// un acierto ni un fallo de clasificación, es un fallo de disponibilidad.
func (b *benchResumen) evaluados() int { return b.passed + b.failed }

func (b *benchResumen) imprime() {
	fmt.Println("\n--- resumen ---")
	fmt.Printf("provider=%s model=%s\n", b.provider, b.model)
	fmt.Printf("cases=%d runs=%d requests=%d\n", b.cases, b.runs, b.base.requests)
	fmt.Printf("passed=%d failed=%d errors=%d timeouts=%d\n",
		b.passed, b.failed, b.base.provider, b.base.timeouts)

	/*
	 * El desglose se imprime entero, ceros incluidos, y en orden fijo: dos
	 * ejecuciones se comparan línea a línea, y "error_provider_503=0" descarta
	 * una hipótesis igual de bien que "error_rate_limited=28" confirma otra.
	 *
	 * error_timeout es el mismo número que timeouts, dicho aquí para que la
	 * tabla de categorías esté completa.
	 */
	for _, cat := range categorias() {
		fmt.Printf("error_%s=%d ", cat, b.porCategoria[cat])
	}
	fmt.Println()

	fmt.Printf("accuracy=%s intent_accuracy=%s usable=%d usable_rate=%s (sobre %d evaluados)\n",
		ratio(b.passed, b.evaluados()),
		ratio(b.intentOK, b.evaluados()),
		b.usable,
		ratio(b.usable, b.evaluados()),
		b.evaluados())

	if len(b.base.latencias) > 0 {
		orden := ordenadas(b.base.latencias)
		fmt.Printf("p50_ms=%d p95_ms=%d max_ms=%d\n",
			percentil(orden, 50).Milliseconds(),
			percentil(orden, 95).Milliseconds(),
			orden[len(orden)-1].Milliseconds())
	}

	fmt.Printf("attempts_total=%d\n", b.attempts)
	fmt.Printf("input_tokens_total=%d output_tokens_total=%d tokens_total=%d\n",
		b.base.tokensIn, b.base.tokensOut, b.base.tokensAll)
}

// ratio evita el "NaN" cuando no hubo nada que evaluar, que es justo el caso en
// el que el número engañaría más.
func ratio(n, total int) string {
	if total <= 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.2f", float64(n)/float64(total))
}

// ordenadas copia antes de ordenar: el orden de llegada se conserva por si hace
// falta leerlo junto a las líneas de cada caso.
func ordenadas(latencias []time.Duration) []time.Duration {
	orden := append([]time.Duration(nil), latencias...)
	for i := 1; i < len(orden); i++ {
		for j := i; j > 0 && orden[j] < orden[j-1]; j-- {
			orden[j], orden[j-1] = orden[j-1], orden[j]
		}
	}
	return orden
}
