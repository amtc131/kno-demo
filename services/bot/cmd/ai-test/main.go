/*
 * ai-test clasifica una frase con el intérprete real, sin WhatsApp.
 *
 * Sirve para ver qué devuelve el modelo antes de encender AI_ENABLED, para
 * pasar un corpus de frases reales, y para aislar capa por capa qué parte de la
 * petición rompe cuando la API se queja o tarda.
 *
 *	GEMINI_API_KEY=... go run ./cmd/ai-test "quiero quedar fresh, qué manejan?"
 *	GEMINI_API_KEY=... go run ./cmd/ai-test -probe "hola"
 *
 * La clave sale del entorno y no se imprime nunca; tampoco el prompt, la
 * petición ni la respuesta cruda del modelo.
 */
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
)

/*
 * defaultTimeout es el corte de esta utilidad, no el del bot.
 *
 * Más holgado a propósito: aquí interesa ver cuánto tarda de verdad una
 * llamada, no cortarla como en producción. Se imprime siempre para que no haya
 * duda de cuál se está usando.
 */
const defaultTimeout = "10s"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("ai-test", flag.ContinueOnError)
	probe := flags.Bool("probe", false,
		"prueba la petición por capas (A: solo contents … F: la de producción) para aislar qué campo falla")
	if err := flags.Parse(args); err != nil {
		return err
	}

	frases := flags.Args()
	if len(frases) == 0 {
		return fmt.Errorf(`uso: ai-test [-probe] "frase" ["otra frase" ...]`)
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("falta GEMINI_API_KEY en el entorno")
	}

	timeout, err := time.ParseDuration(env("AI_TIMEOUT", defaultTimeout))
	if err != nil {
		return fmt.Errorf("AI_TIMEOUT inválido: %w", err)
	}

	minConfidence, err := strconv.ParseFloat(env("AI_MIN_CONFIDENCE", "0.75"), 64)
	if err != nil {
		return fmt.Errorf("AI_MIN_CONFIDENCE inválido: %w", err)
	}

	model := env("AI_MODEL", ai.DefaultModel)
	thinking := env("AI_THINKING_LEVEL", "")

	interpreter, err := ai.NewGeminiInterpreter(ai.GeminiConfig{
		APIKey:        apiKey,
		Model:         model,
		Timeout:       timeout,
		ThinkingLevel: thinking,
	})
	if err != nil {
		return err
	}

	// Qué timeout se está usando y de dónde sale: sin esto, un corte a los diez
	// segundos parece del proveedor cuando es de esta utilidad.
	features := ai.DefaultFeatures()
	fmt.Printf("model=%s timeout=%s (AI_TIMEOUT) thinking_level=%q\n",
		model, timeout, features.ThinkingLevel)
	fmt.Println()

	// Mismo reintento que producción, para que attempts y las latencias sean
	// comparables. Sin el límite por minuto: esto es una herramienta, no el bot.
	clasificador := ai.NewRetrying(interpreter, ai.DefaultRetryBackoff)

	var acc resumen

	for i, text := range frases {
		if i > 0 {
			fmt.Println()
		}
		if *probe {
			runProbe(interpreter, text, timeout)
			continue
		}
		classify(clasificador, text, minConfidence, timeout, &acc)
	}

	if !*probe && len(frases) > 1 {
		acc.imprime()
	}

	return nil
}

/*
 * capa es un escalón del diagnóstico: una petición y qué se le exige.
 *
 * Lo que se exige sube con lo que se envía. En A no hay instrucción ni esquema,
 * así que pedir JSON válido sería una trampa: que el modelo conteste texto
 * libre significa que la API funciona, y eso es justo lo que la capa mide.
 */
type capa struct {
	nombre   string
	features ai.Features

	requiereJSON           bool
	requiereInterpretation bool
}

func capas() []capa {
	completa := ai.DefaultFeatures()

	// Las capas C en adelante llevan el mismo techo de tokens que producción,
	// para que el consumo que se mide sea el real.
	conSampling := func(base ai.Features) ai.Features {
		base.Sampling = true
		base.MaxOutputTokens = completa.MaxOutputTokens
		return base
	}

	return []capa{
		{
			nombre:   "A contents",
			features: ai.Features{},
		},
		{
			nombre:   "B + systemInstruction",
			features: ai.Features{SystemInstruction: true},
		},
		{
			nombre:   "C + temperature/maxOutputTokens",
			features: conSampling(ai.Features{SystemInstruction: true}),
		},
		{
			// El mime type pide JSON, pero sin esquema el contrato todavía no
			// está garantizado: se informa si es JSON, no se exige.
			nombre:   "D + responseMimeType",
			features: conSampling(ai.Features{SystemInstruction: true, JSONMimeType: true}),
		},
		{
			nombre: "E + responseSchema",
			features: conSampling(ai.Features{
				SystemInstruction: true, JSONMimeType: true, ResponseSchema: true,
			}),
			requiereJSON:           true,
			requiereInterpretation: true,
		},
		{
			nombre:                 "F + thinkingLevel (producción)",
			features:               completa,
			requiereJSON:           true,
			requiereInterpretation: true,
		},
	}
}

/*
 * runProbe recorre las capas y se detiene en la primera que incumple lo que se
 * le exige.
 *
 * Cada capa informa de las cuatro cosas por separado —transporte, texto, JSON e
 * interpretación— porque confundirlas es lo que hacía inútil el diagnóstico.
 */
func runProbe(interpreter *ai.GeminiInterpreter, text string, timeout time.Duration) {
	for _, c := range capas() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)

		started := time.Now()
		result, err := interpreter.Probe(ctx, text, c.features)
		latency := time.Since(started)
		cancel()

		if err != nil {
			// Transporte o API: no se intenta parsear nada y se para aquí.
			fmt.Printf("%-32s transport=error %s latency_ms=%d\n",
				c.nombre, describe(err, latency, timeout), latency.Milliseconds())
			fmt.Printf("\n→ se detiene en: %s\n", c.nombre)
			return
		}

		textReceived := strings.TrimSpace(result.Text) != ""
		jsonValid := "n/a"
		interpretationValid := "n/a"

		if textReceived && (c.requiereJSON || c.features.JSONMimeType) {
			jsonValid = strconv.FormatBool(json.Valid([]byte(result.Text)))
		}
		if textReceived && (c.requiereInterpretation || c.features.ResponseSchema) {
			_, parseErr := ai.ParseInterpretation(result.Text)
			interpretationValid = strconv.FormatBool(parseErr == nil)
		}

		fmt.Printf("%-32s transport=ok http_status=%d text_received=%t json_valid=%s "+
			"interpretation_valid=%s finish_reason=%s latency_ms=%d tokens_in=%d tokens_out=%d tokens_total=%d\n",
			c.nombre, result.StatusCode, textReceived, jsonValid, interpretationValid,
			finishOrGuion(result.FinishReason), latency.Milliseconds(),
			result.Usage.InputTokens, result.Usage.OutputTokens, result.Usage.TotalTokens)

		if motivo := incumple(c, textReceived, jsonValid, interpretationValid); motivo != "" {
			fmt.Printf("\n→ se detiene en: %s (%s)\n", c.nombre, motivo)
			return
		}
	}

	fmt.Println("\n→ todas las capas cumplen")
}

// incumple devuelve por qué falla la capa, o cadena vacía si cumple.
func incumple(c capa, textReceived bool, jsonValid, interpretationValid string) string {
	switch {
	case !textReceived:
		return "no llegó texto"
	case c.requiereJSON && jsonValid != "true":
		return "el texto no es JSON válido"
	case c.requiereInterpretation && interpretationValid != "true":
		return "el JSON no cumple el contrato de Interpretation"
	default:
		return ""
	}
}

func finishOrGuion(reason string) string {
	if reason == "" {
		return "-"
	}
	return reason
}

// resumen acumula lo que hace falta para valorar el corpus.
type resumen struct {
	requests  int
	successes int
	provider  int
	c429      int
	c503      int
	timeouts  int
	invalid   int
	latencias []time.Duration
	tokensIn  int
	tokensOut int
	tokensAll int
}

func (r *resumen) anota(latency time.Duration, u ai.Usage, err error) {
	r.requests++
	r.latencias = append(r.latencias, latency)
	r.tokensIn += u.InputTokens
	r.tokensOut += u.OutputTokens
	r.tokensAll += u.TotalTokens

	if err == nil {
		r.successes++
		return
	}

	var apiErr *ai.APIError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		r.timeouts++
	case errors.Is(err, ai.ErrInvalidInterpretation):
		r.invalid++
	case errors.As(err, &apiErr):
		r.provider++
		switch apiErr.StatusCode {
		case http.StatusTooManyRequests:
			r.c429++
		case http.StatusServiceUnavailable:
			r.c503++
		}
	default:
		r.provider++
	}
}

/*
 * imprime los agregados del corpus.
 *
 * Sin coste monetario: los tokens están, el precio lo pone quien decida.
 */
func (r *resumen) imprime() {
	fmt.Println("\n--- resumen ---")
	fmt.Printf("total_requests=%d successes=%d provider_errors=%d 429=%d 503=%d timeouts=%d invalid=%d\n",
		r.requests, r.successes, r.provider, r.c429, r.c503, r.timeouts, r.invalid)

	if len(r.latencias) == 0 {
		return
	}
	orden := append([]time.Duration(nil), r.latencias...)
	sort.Slice(orden, func(i, j int) bool { return orden[i] < orden[j] })

	var suma time.Duration
	for _, d := range orden {
		suma += d
	}

	fmt.Printf("latency_ms min=%d mean=%d p50=%d p95=%d max=%d\n",
		orden[0].Milliseconds(),
		(suma / time.Duration(len(orden))).Milliseconds(),
		percentil(orden, 50).Milliseconds(),
		percentil(orden, 95).Milliseconds(),
		orden[len(orden)-1].Milliseconds())

	fmt.Printf("tokens_in_total=%d tokens_out_total=%d tokens_total=%d\n",
		r.tokensIn, r.tokensOut, r.tokensAll)
}

// percentil sobre la lista ya ordenada, por el método del más cercano.
func percentil(ordenadas []time.Duration, p int) time.Duration {
	if len(ordenadas) == 0 {
		return 0
	}
	idx := (p*len(ordenadas) + 99) / 100
	if idx < 1 {
		idx = 1
	}
	if idx > len(ordenadas) {
		idx = len(ordenadas)
	}
	return ordenadas[idx-1]
}

func classify(interpreter ai.Interpreter, text string, minConfidence float64, timeout time.Duration, acc *resumen) {
	// El contexto es el presupuesto total: cubre el reintento si lo hubiera.
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	started := time.Now()
	got, err := interpreter.Interpret(ctx, text)
	latency := time.Since(started)

	acc.anota(latency, got.Usage, err)

	if err != nil {
		fmt.Printf("%s latency_ms=%d attempts=%d\n",
			describe(err, latency, timeout), latency.Milliseconds(), atLeastOne(ai.AttemptsOf(err)))
		return
	}

	// usable_by_go es lo único que decide si el bot habría usado esto: la
	// intención tiene que ser accionable y la confianza superar el umbral.
	usable := got.Intent != ai.IntentUnknown && got.Confidence >= minConfidence

	fmt.Printf("intent=%s\n", got.Intent)
	fmt.Printf("service_hint=%q\n", got.ServiceHint)
	fmt.Printf("day_hint=%q\n", got.DayHint)
	fmt.Printf("confidence=%.2f\n", got.Confidence)
	fmt.Printf("latency_ms=%d\n", latency.Milliseconds())
	fmt.Printf("attempts=%d\n", atLeastOne(got.Attempts))
	fmt.Printf("usable_by_go=%t\n", usable)
	fmt.Printf("tokens_in=%d tokens_out=%d tokens_total=%d\n",
		got.Usage.InputTokens, got.Usage.OutputTokens, got.Usage.TotalTokens)
}

// atLeastOne evita imprimir attempts=0 cuando nadie los contó.
func atLeastOne(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

/*
 * describe traduce el fallo a algo accionable.
 *
 * En los timeouts distingue quién cortó: el contexto de esta utilidad o el
 * http.Client, que va con margen justo para poder separarlos. En los errores
 * del proveedor saca el código y el mensaje ya sanitizado por internal/ai.
 */
func describe(err error, latency, timeout time.Duration) string {
	var apiErr *ai.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("error=provider status=%d provider_message=%q",
			apiErr.StatusCode, apiErr.Message)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Sprintf("error=timeout timeout_source=%s", timeoutSource(latency, timeout))
	}
	if errors.Is(err, ai.ErrInvalidInterpretation) {
		return fmt.Sprintf("error=respuesta_invalida detalle=%q", err.Error())
	}
	if errors.Is(err, ai.ErrRateLimited) {
		return "error=rate_limited"
	}

	return "error=desconocido"
}

/*
 * timeoutSource deduce cuál de los dos cortes disparó comparando lo que tardó.
 *
 * El http.Client lleva un margen sobre el contexto justamente para esto: si el
 * corte llega al tiempo del contexto, fue el contexto; si llega más tarde, fue
 * el cliente y algo no está propagando la cancelación.
 */
func timeoutSource(latency, timeout time.Duration) string {
	const holgura = 500 * time.Millisecond

	switch {
	case latency < timeout+holgura:
		return "context"
	case latency < timeout+2*time.Second+holgura:
		return "http_client"
	default:
		return "unknown"
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
