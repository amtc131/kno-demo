package events

import (
	"context"
	"log/slog"
)

// Publisher entrega eventos a donde corresponda. Los servicios dependen de esta
// interfaz; hoy la implementa LogPublisher y mañana un publicador de Kafka.
type Publisher interface {
	Publish(ctx context.Context, e Event) error
	Close() error
}

// LogPublisher escribe el evento en el log estructurado. Es la implementación
// por defecto mientras no haya broker: deja rastro de todo lo que se publicaría
// sin añadir infraestructura.
type LogPublisher struct {
	logger *slog.Logger
}

// NewLogPublisher devuelve un Publisher que registra en el logger indicado.
func NewLogPublisher(logger *slog.Logger) *LogPublisher {
	if logger == nil {
		logger = slog.Default()
	}
	return &LogPublisher{logger: logger}
}

func (p *LogPublisher) Publish(ctx context.Context, e Event) error {
	if err := e.Validate(); err != nil {
		return err
	}

	p.logger.LogAttrs(ctx, slog.LevelInfo, "evento publicado",
		slog.String("event_id", e.ID),
		slog.String("event_type", e.Type),
		slog.String("topic", e.Topic()),
		slog.String("business_id", e.BusinessID),
	)
	return nil
}

func (p *LogPublisher) Close() error { return nil }
