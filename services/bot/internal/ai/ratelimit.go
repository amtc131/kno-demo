/*
 * Límite de llamadas al modelo.
 *
 * En memoria y por instancia, igual que el deduplicador de mensajes y el rate
 * limiter del login: cubre el caso real de hoy —un pico de mensajes que el
 * matcher no entiende— sin meter Redis ni un contador distribuido. Antes de
 * escalar horizontalmente hay que sustituirlo, porque cada réplica tendría su
 * propia cuota.
 *
 * Es un decorador: quien lo usa sigue viendo un Interpreter, y el paquete
 * whatsapp no se entera de que existe.
 */
package ai

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrRateLimited lo devuelve el decorador cuando se agotó la cuota. Quien llama
// debe degradarse al comportamiento sin IA, como con cualquier otro fallo.
var ErrRateLimited = errors.New("ai: se superó el límite de llamadas por minuto")

// RateLimited envuelve a otro Interpreter y le pone un techo de llamadas por
// ventana.
type RateLimited struct {
	inner  Interpreter
	max    int
	window time.Duration

	mu    sync.Mutex
	calls []time.Time
}

var _ Interpreter = (*RateLimited)(nil)

/*
 * NewRateLimited limita a max llamadas por ventana.
 *
 * Con max <= 0 no se limita nada: es la forma de apagarlo sin ramas en quien
 * lo construye.
 */
func NewRateLimited(inner Interpreter, max int, window time.Duration) *RateLimited {
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimited{inner: inner, max: max, window: window}
}

func (r *RateLimited) Name() string { return r.inner.Name() }

// Model delega hacia dentro para que el log sepa qué modelo hay bajo los
// decoradores.
func (r *RateLimited) Model() string { return modelOf(r.inner) }

/*
 * Interpret consume cuota solo cuando la llamada llega hasta aquí.
 *
 * El fast path del bot no pasa por este método, así que no gasta cuota: lo que
 * se limita es exactamente lo que costaría dinero.
 */
func (r *RateLimited) Interpret(ctx context.Context, text string) (Interpretation, error) {
	if !r.allow(time.Now()) {
		return Interpretation{}, ErrRateLimited
	}
	return r.inner.Interpret(ctx, text)
}

/*
 * allow aplica una ventana móvil: se descartan las llamadas más viejas que la
 * ventana y se mira cuántas quedan.
 *
 * Con un tope de decenas por minuto, recorrer el corte es más barato y más
 * fácil de leer que cualquier estructura más lista.
 */
func (r *RateLimited) allow(now time.Time) bool {
	if r.max <= 0 {
		return true
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := now.Add(-r.window)
	kept := r.calls[:0]
	for _, at := range r.calls {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	r.calls = kept

	if len(r.calls) >= r.max {
		return false
	}

	r.calls = append(r.calls, now)
	return true
}
