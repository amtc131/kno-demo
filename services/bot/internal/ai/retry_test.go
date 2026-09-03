package ai

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"
)

// respondedor devuelve una respuesta distinta por intento, y cuenta cuántas
// peticiones llegaron de verdad al proveedor.
type respondedor struct {
	mu        sync.Mutex
	requests  int
	respuesta []func() (Interpretation, error)
}

func (r *respondedor) Name() string { return "falso" }

func (r *respondedor) Interpret(ctx context.Context, _ string) (Interpretation, error) {
	r.mu.Lock()
	idx := r.requests
	r.requests++
	r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return Interpretation{}, err
	}
	if idx >= len(r.respuesta) {
		idx = len(r.respuesta) - 1
	}
	return r.respuesta[idx]()
}

func (r *respondedor) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.requests
}

func ok() (Interpretation, error) {
	return Interpretation{Intent: IntentServices, Confidence: 0.9}, nil
}

func status(code int) func() (Interpretation, error) {
	return func() (Interpretation, error) {
		return Interpretation{}, &APIError{StatusCode: code, Message: "prueba"}
	}
}

func invalido() (Interpretation, error) {
	return Interpretation{}, ErrInvalidInterpretation
}

// backoff mínimo: los tests no deben esperar de verdad.
func retrying(inner Interpreter) *Retrying {
	return NewRetrying(inner, time.Millisecond)
}

func TestRetryUnSoloIntentoCuandoVaBien(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){ok}}

	got, err := retrying(inner).Interpret(context.Background(), "algo")
	if err != nil {
		t.Fatalf("Interpret devolvió error: %v", err)
	}
	if inner.total() != 1 {
		t.Fatalf("peticiones = %d, se esperaba 1", inner.total())
	}
	if got.Attempts != 1 {
		t.Errorf("Attempts = %d, se esperaba 1", got.Attempts)
	}
}

// 429 y 503 son los únicos que merecen un segundo intento.
func TestRetryTransitorioSeguidoDeExito(t *testing.T) {
	for _, code := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			inner := &respondedor{respuesta: []func() (Interpretation, error){status(code), ok}}

			got, err := retrying(inner).Interpret(context.Background(), "algo")
			if err != nil {
				t.Fatalf("el segundo intento debía salir bien: %v", err)
			}
			if inner.total() != 2 {
				t.Fatalf("peticiones = %d, se esperaban 2", inner.total())
			}
			if got.Attempts != 2 {
				t.Errorf("Attempts = %d, se esperaba 2", got.Attempts)
			}
		})
	}
}

// Persistente: se agota en dos y se devuelve el error, no un tercero.
func TestRetryTransitorioPersistente(t *testing.T) {
	for _, code := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			inner := &respondedor{respuesta: []func() (Interpretation, error){status(code)}}

			_, err := retrying(inner).Interpret(context.Background(), "algo")
			if err == nil {
				t.Fatal("se esperaba error")
			}
			if inner.total() != 2 {
				t.Fatalf("peticiones = %d, se esperaban exactamente 2", inner.total())
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != code {
				t.Fatalf("el error de debajo se perdió: %v", err)
			}
			if AttemptsOf(err) != 2 {
				t.Errorf("AttemptsOf = %d, se esperaba 2", AttemptsOf(err))
			}
		})
	}
}

/*
 * Lo que no es transitorio no se reintenta.
 *
 * Repetir un 400 o un 404 da el mismo resultado y solo añade latencia; repetir
 * un JSON mal formado, lo mismo.
 */
func TestRetryNoReintentaLoQueNoEsTransitorio(t *testing.T) {
	cases := []struct {
		name string
		resp func() (Interpretation, error)
	}{
		{"400", status(http.StatusBadRequest)},
		{"401", status(http.StatusUnauthorized)},
		{"403", status(http.StatusForbidden)},
		{"404", status(http.StatusNotFound)},
		{"500", status(http.StatusInternalServerError)},
		{"502", status(http.StatusBadGateway)},
		{"interpretación inválida", invalido},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inner := &respondedor{respuesta: []func() (Interpretation, error){tc.resp}}

			_, failure := retrying(inner).Interpret(context.Background(), "algo")
			if failure == nil {
				t.Fatal("se esperaba error")
			}
			if inner.total() != 1 {
				t.Fatalf("peticiones = %d, se esperaba 1: no debía reintentarse", inner.total())
			}
			if AttemptsOf(failure) != 1 {
				t.Errorf("AttemptsOf = %d, se esperaba 1", AttemptsOf(failure))
			}
		})
	}
}

// Un contexto cancelado durante la espera impide el segundo intento.
func TestRetryContextoCanceladoDuranteElBackoff(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){
		status(http.StatusServiceUnavailable), ok,
	}}
	// Backoff largo para que la cancelación llegue durante la espera.
	retry := NewRetrying(inner, 2*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	started := time.Now()
	_, got := retry.Interpret(ctx, "algo")

	if got == nil {
		t.Fatal("se esperaba error")
	}
	if !errors.Is(got, context.Canceled) {
		t.Fatalf("se esperaba context.Canceled, se obtuvo %v", got)
	}
	if inner.total() != 1 {
		t.Fatalf("peticiones = %d: no debía haber segundo intento", inner.total())
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("la espera no respetó la cancelación: %v", elapsed)
	}
}

// Un deadline agotado tampoco se reintenta.
func TestRetryDeadlineNoSeReintenta(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){
		func() (Interpretation, error) { return Interpretation{}, context.DeadlineExceeded },
	}}

	_, got := retrying(inner).Interpret(context.Background(), "algo")

	if !errors.Is(got, context.DeadlineExceeded) {
		t.Fatalf("se esperaba DeadlineExceeded, se obtuvo %v", got)
	}
	if inner.total() != 1 {
		t.Fatalf("peticiones = %d, se esperaba 1", inner.total())
	}
}

/*
 * El presupuesto es global: dos intentos y una espera caben dentro del mismo
 * contexto, no se suman timeouts.
 */
func TestRetryRespetaElPresupuestoGlobal(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){
		status(http.StatusServiceUnavailable), ok,
	}}
	retry := NewRetrying(inner, 500*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	started := time.Now()
	if _, err := retry.Interpret(ctx, "algo"); err == nil {
		t.Fatal("se esperaba error: el presupuesto se agota durante la espera")
	}
	if elapsed := time.Since(started); elapsed > 400*time.Millisecond {
		t.Fatalf("se pasó del presupuesto: %v", elapsed)
	}
	if inner.total() != 1 {
		t.Fatalf("peticiones = %d: el segundo intento no cabía", inner.total())
	}
}

// Nunca más de dos peticiones, pase lo que pase.
func TestRetryNuncaMasDeDosPeticiones(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){
		status(http.StatusServiceUnavailable),
	}}

	for i := 0; i < 5; i++ {
		_, _ = retrying(inner).Interpret(context.Background(), "algo")
	}

	if inner.total() != 10 {
		t.Fatalf("peticiones = %d, se esperaban 2 por llamada (10)", inner.total())
	}
}

/*
 * El reintento va DENTRO del límite de cuota.
 *
 * Una interpretación del cliente consume una unidad; que el proveedor devuelva
 * 503 y haya que repetir es problema del proveedor, no del presupuesto del
 * negocio.
 */
func TestElReintentoNoConsumeSegundaUnidadDeCuota(t *testing.T) {
	inner := &respondedor{respuesta: []func() (Interpretation, error){
		status(http.StatusServiceUnavailable), ok,
	}}

	// El mismo orden que monta main.go.
	limited := NewRateLimited(retrying(inner), 1, time.Minute)

	if _, err := limited.Interpret(context.Background(), "algo"); err != nil {
		t.Fatalf("la primera interpretación debía salir bien: %v", err)
	}
	if inner.total() != 2 {
		t.Fatalf("peticiones al proveedor = %d, se esperaban 2 (un reintento)", inner.total())
	}

	// La cuota era de 1 y solo se ha consumido con la primera interpretación,
	// no con su reintento; la segunda interpretación es la que la agota.
	if _, err := limited.Interpret(context.Background(), "otra"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("se esperaba ErrRateLimited en la segunda interpretación, se obtuvo %v", err)
	}
	if inner.total() != 2 {
		t.Fatalf("peticiones = %d: la llamada limitada no debía llegar al proveedor", inner.total())
	}
}

func TestRetryConservaNombreYModelo(t *testing.T) {
	gemini, err2 := NewGeminiInterpreter(GeminiConfig{APIKey: "k", Timeout: time.Second})
	if err2 != nil {
		t.Fatalf("NewGeminiInterpreter: %v", err2)
	}

	apilado := NewRateLimited(NewRetrying(gemini, time.Millisecond), 10, time.Minute)

	if apilado.Name() != "gemini" {
		t.Errorf("Name = %q", apilado.Name())
	}
	// El modelo debe atravesar los dos decoradores.
	if ModelOf(apilado) != DefaultModel {
		t.Errorf("ModelOf = %q, se esperaba %q", ModelOf(apilado), DefaultModel)
	}
}
