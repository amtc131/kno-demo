package whatsapp

import (
	"context"
	"sync"
	"time"
)

/*
 * MessageDeduplicator recuerda qué mensajes ya se atendieron.
 *
 * Meta reenvía el webhook si no recibe un 200 a tiempo, así que el mismo wamid
 * puede llegar varias veces. Sin esto, el cliente recibiría la respuesta
 * repetida.
 *
 * Es una interfaz —y no un mapa suelto— porque la implementación en memoria no
 * sobrevive a un reinicio ni sirve con varias instancias: cuando eso importe,
 * se sustituye por una tabla en PostgreSQL sin tocar el handler.
 */
type MessageDeduplicator interface {
	Seen(ctx context.Context, messageID string) (bool, error)
	Mark(ctx context.Context, messageID string) error
}

/*
 * MemoryDeduplicator guarda los ids vistos en memoria, con caducidad y tope.
 *
 * En memoria y por instancia, igual que el limitador de intentos de la API: con
 * un solo proceso —que es lo que hay— cubre el caso real, que es el reenvío de
 * Meta a los pocos segundos. La caducidad evita que el mapa crezca sin fin
 * mientras el servicio esté vivo.
 */
type MemoryDeduplicator struct {
	mu   sync.Mutex
	seen map[string]time.Time
	ttl  time.Duration
	max  int
	// now se inyecta para poder probar la caducidad sin esperar.
	now func() time.Time
}

// DefaultDedupTTL cubre de sobra la ventana de reintentos de Meta.
const DefaultDedupTTL = 30 * time.Minute

// defaultDedupMax es el tope de ids recordados; al pasarlo se limpia lo viejo.
const defaultDedupMax = 10_000

func NewMemoryDeduplicator(ttl time.Duration) *MemoryDeduplicator {
	if ttl <= 0 {
		ttl = DefaultDedupTTL
	}
	return &MemoryDeduplicator{
		seen: make(map[string]time.Time),
		ttl:  ttl,
		max:  defaultDedupMax,
		now:  time.Now,
	}
}

var _ MessageDeduplicator = (*MemoryDeduplicator)(nil)

func (d *MemoryDeduplicator) Seen(_ context.Context, messageID string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	at, ok := d.seen[messageID]
	if !ok {
		return false, nil
	}
	if d.now().Sub(at) > d.ttl {
		delete(d.seen, messageID)
		return false, nil
	}
	return true, nil
}

func (d *MemoryDeduplicator) Mark(_ context.Context, messageID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(d.seen) >= d.max {
		d.evictExpired()
		// Si tras limpiar sigue lleno, se vacía: perder memoria de mensajes
		// antiguos es preferible a crecer sin límite.
		if len(d.seen) >= d.max {
			d.seen = make(map[string]time.Time, d.max)
		}
	}

	d.seen[messageID] = d.now()
	return nil
}

// evictExpired quita lo que ya caducó. Se llama con el lock tomado.
func (d *MemoryDeduplicator) evictExpired() {
	now := d.now()
	for id, at := range d.seen {
		if now.Sub(at) > d.ttl {
			delete(d.seen, id)
		}
	}
}
