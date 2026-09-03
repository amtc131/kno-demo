/*
 * Reintento de errores transitorios del proveedor.
 *
 * Gemini devuelve 503 cuando el modelo está saturado y 429 cuando se supera la
 * cuota del momento: son fallos que suelen desaparecer al segundo intento. Todo
 * lo demás —un 4xx, un JSON que no cumple el contrato, una cancelación— no se
 * reintenta, porque repetirlo daría exactamente el mismo resultado.
 *
 * Un solo reintento, no una política de backoff creciente: al otro lado hay una
 * persona esperando en WhatsApp, y el presupuesto total lo fija el contexto.
 */
package ai

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

const (
	// maxAttempts son los intentos totales, no los reintentos.
	maxAttempts = 2

	// DefaultRetryBackoff es la espera antes del segundo intento. Corta a
	// propósito: cabe dentro del presupuesto de una interpretación.
	DefaultRetryBackoff = 200 * time.Millisecond
)

// Retrying envuelve a otro Interpreter y reintenta una vez los fallos
// transitorios del proveedor.
type Retrying struct {
	inner   Interpreter
	backoff time.Duration
}

var _ Interpreter = (*Retrying)(nil)

// NewRetrying reintenta con la espera indicada. Con backoff <= 0 se usa
// DefaultRetryBackoff.
func NewRetrying(inner Interpreter, backoff time.Duration) *Retrying {
	if backoff <= 0 {
		backoff = DefaultRetryBackoff
	}
	return &Retrying{inner: inner, backoff: backoff}
}

func (r *Retrying) Name() string { return r.inner.Name() }

// Model delega en el intérprete envuelto, para que el log siga sabiendo qué
// modelo hay detrás de los decoradores.
func (r *Retrying) Model() string { return modelOf(r.inner) }

/*
 * Interpret intenta como mucho dos veces.
 *
 * El contexto que llega es el presupuesto TOTAL: envuelve el primer intento, la
 * espera y el segundo. Si se agota a mitad, no hay segundo intento.
 */
func (r *Retrying) Interpret(ctx context.Context, text string) (Interpretation, error) {
	for attempt := 1; ; attempt++ {
		interpretation, err := r.inner.Interpret(ctx, text)
		if err == nil {
			interpretation.Attempts = attempt
			return interpretation, nil
		}

		if attempt >= maxAttempts || !isTransient(err) {
			return Interpretation{}, &AttemptsError{Attempts: attempt, Err: err}
		}

		if waitErr := wait(ctx, r.jitter()); waitErr != nil {
			// El presupuesto se agotó durante la espera: no se reintenta.
			return Interpretation{}, &AttemptsError{Attempts: attempt, Err: waitErr}
		}
	}
}

/*
 * isTransient decide qué merece un segundo intento.
 *
 * Solo 429 y 503. Un 500 o un 502 pueden ser un fallo real del proveedor y
 * repetirlos no está demostrado que ayude; ampliarlo sin datos solo añadiría
 * latencia a errores que igual van a fallar.
 */
func isTransient(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == 429 || apiErr.StatusCode == 503
}

// jitter reparte los reintentos para que dos mensajes simultáneos no vuelvan a
// golpear el proveedor en el mismo instante.
func (r *Retrying) jitter() time.Duration {
	extra := time.Duration(rand.Int64N(int64(r.backoff / 5)))
	return r.backoff + extra
}

// wait espera respetando la cancelación: un time.Sleep se comería el
// presupuesto aunque el cliente ya se hubiera ido.
func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

/*
 * AttemptsError lleva cuántos intentos se hicieron.
 *
 * Envuelve al error real, así que errors.Is y errors.As siguen viendo el
 * APIError o el ErrInvalidInterpretation de debajo. Existe solo para que el log
 * pueda decir attempts=2 sin cambiar la interfaz del intérprete.
 */
type AttemptsError struct {
	Attempts int
	Err      error
}

func (e *AttemptsError) Error() string { return e.Err.Error() }
func (e *AttemptsError) Unwrap() error { return e.Err }

// AttemptsOf devuelve los intentos registrados en un error, o 0 si no los lleva.
func AttemptsOf(err error) int {
	var attempted *AttemptsError
	if errors.As(err, &attempted) {
		return attempted.Attempts
	}
	return 0
}

// modelOf saca el modelo de un intérprete si lo expone, atravesando decoradores.
func modelOf(interpreter Interpreter) string {
	if namer, ok := interpreter.(interface{ Model() string }); ok {
		return namer.Model()
	}
	return ""
}

// ModelOf es la versión pública: el handler la usa para el log sin conocer las
// implementaciones concretas.
func ModelOf(interpreter Interpreter) string { return modelOf(interpreter) }
