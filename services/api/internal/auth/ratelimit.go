package auth

import (
	"sync"
	"time"
)

/*
 * Limitador de intentos de login.
 *
 * EN MEMORIA Y POR INSTANCIA. Con una sola réplica de la API basta para lo que
 * protege: frenar la fuerza bruta contra contraseñas. Con varias réplicas cada
 * una llevaría su propia cuenta y el límite efectivo se multiplicaría por el
 * número de instancias, así que al escalar horizontalmente habrá que sustituirlo
 * por un contador compartido (una tabla en PostgreSQL o un almacén dedicado).
 * Se documenta aquí para que la limitación no se descubra en producción.
 *
 * Solo se cuentan los intentos FALLIDOS: al acertar la contraseña, el contador
 * del email se limpia, para que quien escribe mal un par de veces y luego acierta
 * no quede bloqueado.
 */

// counter son los fallos acumulados de una clave dentro de su ventana.
type counter struct {
	failures int
	resetAt  time.Time
}

// RateLimiter cuenta fallos por clave con ventana fija.
type RateLimiter struct {
	mu       sync.Mutex
	counters map[string]*counter

	limit  int
	window time.Duration
	// maxEntries acota la memoria: es el número de claves distintas que se
	// vigilan a la vez. Superarlo desaloja las más antiguas.
	maxEntries int

	now func() time.Time
}

// NewRateLimiter crea el limitador. `limit` es el número de fallos permitidos
// dentro de `window`.
func NewRateLimiter(limit int, window time.Duration, maxEntries int) *RateLimiter {
	if maxEntries <= 0 {
		maxEntries = 10_000
	}
	return &RateLimiter{
		counters:   make(map[string]*counter),
		limit:      limit,
		window:     window,
		maxEntries: maxEntries,
		now:        time.Now,
	}
}

// Allowed dice si la clave todavía puede intentarlo. No consume intentos: los
// fallos se registran con Fail, para que un login correcto no gaste cupo.
func (l *RateLimiter) Allowed(key string) bool {
	if l.limit <= 0 {
		return true // límite desactivado
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.counters[key]
	if !ok || !l.now().Before(entry.resetAt) {
		return true
	}
	return entry.failures < l.limit
}

// Fail anota un intento fallido.
func (l *RateLimiter) Fail(key string) {
	if l.limit <= 0 {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	entry, ok := l.counters[key]
	if !ok || !now.Before(entry.resetAt) {
		// Clave nueva, o ventana vencida: se empieza de cero.
		l.evictIfNeeded(now)
		l.counters[key] = &counter{failures: 1, resetAt: now.Add(l.window)}
		return
	}
	entry.failures++
}

// Reset olvida los fallos de una clave. Se llama al acertar la contraseña.
func (l *RateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.counters, key)
}

// evictIfNeeded mantiene el mapa acotado. Primero barre lo caducado, que es lo
// habitual; si aún así se pasa del tope, desaloja lo que antes vence.
func (l *RateLimiter) evictIfNeeded(now time.Time) {
	if len(l.counters) < l.maxEntries {
		return
	}

	for key, entry := range l.counters {
		if !now.Before(entry.resetAt) {
			delete(l.counters, key)
		}
	}
	if len(l.counters) < l.maxEntries {
		return
	}

	// Inundación de claves distintas: se libera sitio por el extremo más
	// próximo a caducar, en lugar de dejar de vigilar a los nuevos.
	oldestKey, oldest := "", time.Time{}
	for key, entry := range l.counters {
		if oldest.IsZero() || entry.resetAt.Before(oldest) {
			oldestKey, oldest = key, entry.resetAt
		}
	}
	delete(l.counters, oldestKey)
}

// Size expone cuántas claves se vigilan. Solo para tests y diagnóstico.
func (l *RateLimiter) Size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.counters)
}
