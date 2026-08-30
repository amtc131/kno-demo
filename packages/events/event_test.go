package events

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
)

func TestNewAsignaIDYTimestamp(t *testing.T) {
	e, err := New(TypeMessageReceived, "yin-barber", map[string]string{"text": "hola"})
	if err != nil {
		t.Fatalf("New devolvió error: %v", err)
	}
	if e.ID == "" {
		t.Error("el evento no recibió id")
	}
	if e.OccurredAt.IsZero() {
		t.Error("el evento no recibió marca de tiempo")
	}
	if string(e.Payload) != `{"text":"hola"}` {
		t.Errorf("payload inesperado: %s", e.Payload)
	}
}

func TestNewExigeBusinessID(t *testing.T) {
	if _, err := New(TypeMessageReceived, "", nil); !errors.Is(err, ErrMissingBusinessID) {
		t.Fatalf("se esperaba ErrMissingBusinessID, se obtuvo %v", err)
	}
}

func TestNewExigeTipo(t *testing.T) {
	if _, err := New("", "yin-barber", nil); !errors.Is(err, ErrMissingType) {
		t.Fatalf("se esperaba ErrMissingType, se obtuvo %v", err)
	}
}

func TestTopicUsaElTipo(t *testing.T) {
	e := Event{Type: TypeImageSubmitted, BusinessID: "salon-maria"}
	if e.Topic() != TypeImageSubmitted {
		t.Errorf("topic = %q, se esperaba %q", e.Topic(), TypeImageSubmitted)
	}
}

func TestLogPublisherRechazaEventoSinNegocio(t *testing.T) {
	p := NewLogPublisher(slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer p.Close()

	err := p.Publish(context.Background(), Event{Type: TypeMessageReceived})
	if !errors.Is(err, ErrMissingBusinessID) {
		t.Fatalf("se esperaba ErrMissingBusinessID, se obtuvo %v", err)
	}
}

func TestLogPublisherPublicaEventoValido(t *testing.T) {
	p := NewLogPublisher(slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer p.Close()

	e, err := New(TypeMessageReceived, "yin-barber", nil)
	if err != nil {
		t.Fatalf("New devolvió error: %v", err)
	}
	if err := p.Publish(context.Background(), e); err != nil {
		t.Fatalf("Publish devolvió error: %v", err)
	}
}
