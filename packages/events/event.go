// Package events define el contrato de eventos de dominio de KNO.
//
// La implementación actual solo escribe en el log. El día que entre Kafka, se
// añade un Publisher nuevo en este paquete y los servicios no cambian: ya
// dependen de la interfaz, no de la infraestructura.
package events

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Tipos de evento conocidos. El tipo es también la clave de partición lógica
// (topic) cuando exista un broker.
const (
	TypeMessageReceived = "bot.message.received"
	TypeImageSubmitted  = "image.submitted"
)

// Event es lo que un servicio publica cuando algo relevante ocurre.
//
// BusinessID es obligatorio: el aislamiento multi-tenant se sostiene en que
// ningún evento pueda circular sin dueño.
type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	BusinessID string          `json:"businessId"`
	OccurredAt time.Time       `json:"occurredAt"`
	Payload    json.RawMessage `json:"payload,omitempty"`
}

var (
	ErrMissingType       = errors.New("events: el evento no tiene tipo")
	ErrMissingBusinessID = errors.New("events: el evento no tiene businessId")
)

// New arma un evento con id y marca de tiempo. El payload se serializa a JSON.
func New(eventType, businessID string, payload any) (Event, error) {
	e := Event{
		ID:         newID(),
		Type:       eventType,
		BusinessID: businessID,
		OccurredAt: time.Now().UTC(),
	}

	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return Event{}, fmt.Errorf("events: no se pudo serializar el payload: %w", err)
		}
		e.Payload = raw
	}

	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	return e, nil
}

// Validate rechaza eventos que no podrían enrutarse ni atribuirse a un negocio.
func (e Event) Validate() error {
	if e.Type == "" {
		return ErrMissingType
	}
	if e.BusinessID == "" {
		return ErrMissingBusinessID
	}
	return nil
}

// Topic es el destino lógico del evento. Hoy no lo consume nadie; cuando exista
// un broker, es la única función que decide el nombre del topic.
func (e Event) Topic() string {
	return e.Type
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// rand.Read solo falla si el SO no tiene entropía; el timestamp basta
		// como identificador de respaldo antes que devolver un id vacío.
		return fmt.Sprintf("evt-%d", time.Now().UnixNano())
	}
	return "evt-" + hex.EncodeToString(b[:])
}
