/*
 * Package conversation lleva la reserva por WhatsApp paso a paso.
 *
 * El motor de citas (internal/booking) sabe qué huecos hay y cómo crear una
 * cita; este paquete solo sabe en qué punto de la conversación está cada
 * cliente y qué preguntarle a continuación. Ninguna regla de negocio se
 * duplica aquí: las horas, la duración y el solape los decide booking.
 *
 * No conoce WhatsApp: recibe texto y devuelve texto. El handler es quien lo
 * conecta al webhook.
 */
package conversation

import (
	"context"
	"sync"
	"time"
)

// Step es el punto de la conversación. El orden es el del flujo.
type Step string

const (
	StepService Step = "service"
	StepDay     Step = "day"
	StepSlot    Step = "slot"
	StepName    Step = "name"
	StepConfirm Step = "confirm"
)

/*
 * State es lo que hay que recordar entre dos mensajes del mismo cliente.
 *
 * Guarda las opciones que se ofrecieron (ServiceIDs, Days, Slots) y no solo la
 * elección: el cliente responde "2", y ese 2 tiene que resolverse contra la
 * misma lista que vio. Recalcularla al recibir la respuesta daría otra cosa si
 * entretanto se ocupó un hueco.
 */
type State struct {
	Step Step

	// Opciones ofrecidas en el paso actual, en el orden en que se enumeraron.
	ServiceIDs []string
	Days       []time.Time
	Slots      []time.Time

	// Elecciones ya hechas.
	ServiceID string
	Day       time.Time
	SlotStart time.Time

	CustomerName string

	/*
	 * Pending es el último mensaje que aportó algo y dejó campos sin cubrir.
	 *
	 * Existe para no perder lo bueno de un mensaje que traía varios datos:
	 * "corte moderno el sábado a las 10", con el sábado cerrado, conserva el
	 * servicio y la hora, y al responder "lunes" la reserva queda completa sin
	 * volver a preguntar por la hora.
	 */
	Pending string

	// Attempts cuenta respuestas que no se entendieron en el paso actual. Se
	// reinicia al avanzar.
	Attempts int

	UpdatedAt time.Time
}

/*
 * Store guarda el estado de las conversaciones vivas.
 *
 * La clave es (businessID, phone) y nunca el teléfono solo: la misma persona
 * puede escribir a dos negocios de KNO, y con la clave equivocada elegir "2"
 * en una barbería avanzaría la conversación de la otra.
 *
 * Es una interfaz —y no un mapa suelto— por lo mismo que MessageDeduplicator:
 * la implementación en memoria no sobrevive a un reinicio ni sirve con varias
 * instancias. Cuando eso importe, se sustituye por una tabla en PostgreSQL sin
 * tocar el resto.
 */
type Store interface {
	Get(ctx context.Context, businessID, phone string) (State, bool, error)
	Save(ctx context.Context, businessID, phone string, state State) error
	Clear(ctx context.Context, businessID, phone string) error
}

// DefaultTTL: una conversación abandonada no debe dejar al cliente atrapado en
// un menú al día siguiente. Pasado este tiempo se empieza de cero.
const DefaultTTL = 15 * time.Minute

// defaultMax es el tope de conversaciones recordadas a la vez.
const defaultMax = 5_000

// MemoryStore guarda las conversaciones en memoria, con caducidad y tope.
// Mismo compromiso que MemoryDeduplicator: con un solo proceso cubre el caso
// real, y la caducidad evita que el mapa crezca sin fin.
type MemoryStore struct {
	mu     sync.Mutex
	states map[string]State
	ttl    time.Duration
	max    int
	// now se inyecta para poder probar la caducidad sin esperar.
	now func() time.Time
}

func NewMemoryStore(ttl time.Duration) *MemoryStore {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &MemoryStore{
		states: make(map[string]State),
		ttl:    ttl,
		max:    defaultMax,
		now:    time.Now,
	}
}

var _ Store = (*MemoryStore)(nil)

// key ata el estado al negocio además de al teléfono. Es la frontera tenant de
// este paquete.
func key(businessID, phone string) string {
	return businessID + "\x00" + phone
}

func (s *MemoryStore) Get(_ context.Context, businessID, phone string) (State, bool, error) {
	if businessID == "" || phone == "" {
		return State{}, false, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	k := key(businessID, phone)
	state, ok := s.states[k]
	if !ok {
		return State{}, false, nil
	}
	if s.now().Sub(state.UpdatedAt) > s.ttl {
		delete(s.states, k)
		return State{}, false, nil
	}
	return state, true, nil
}

func (s *MemoryStore) Save(_ context.Context, businessID, phone string, state State) error {
	if businessID == "" || phone == "" {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.states) >= s.max {
		s.evictExpired()
		// Si tras limpiar sigue lleno, se vacía: perder conversaciones viejas
		// es preferible a crecer sin límite. El cliente reempieza el menú.
		if len(s.states) >= s.max {
			s.states = make(map[string]State, s.max)
		}
	}

	state.UpdatedAt = s.now()
	s.states[key(businessID, phone)] = state
	return nil
}

func (s *MemoryStore) Clear(_ context.Context, businessID, phone string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.states, key(businessID, phone))
	return nil
}

// evictExpired quita lo caducado. Se llama con el lock tomado.
func (s *MemoryStore) evictExpired() {
	now := s.now()
	for k, state := range s.states {
		if now.Sub(state.UpdatedAt) > s.ttl {
			delete(s.states, k)
		}
	}
}
