package conversation

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStoreGuardaYRecupera(t *testing.T) {
	store := NewMemoryStore(DefaultTTL)
	ctx := context.Background()

	if _, ok, _ := store.Get(ctx, yin, phone); ok {
		t.Fatal("un store nuevo no debería tener nada")
	}

	if err := store.Save(ctx, yin, phone, State{Step: StepDay, ServiceID: "corte"}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	state, ok, err := store.Get(ctx, yin, phone)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !ok {
		t.Fatal("debería recuperar lo guardado")
	}
	if state.Step != StepDay || state.ServiceID != "corte" {
		t.Errorf("estado distinto al guardado: %+v", state)
	}
	if state.UpdatedAt.IsZero() {
		t.Error("Save debería sellar la marca de tiempo")
	}
}

/*
 * La clave incluye el negocio.
 *
 * Es el invariante multi-tenant de este paquete: la misma persona puede estar
 * reservando en dos negocios a la vez y sus conversaciones no pueden tocarse.
 */
func TestMemoryStoreAislaPorNegocio(t *testing.T) {
	store := NewMemoryStore(DefaultTTL)
	ctx := context.Background()

	if err := store.Save(ctx, yin, phone, State{Step: StepService}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.Save(ctx, maria, phone, State{Step: StepConfirm}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	yinState, _, _ := store.Get(ctx, yin, phone)
	mariaState, _, _ := store.Get(ctx, maria, phone)
	if yinState.Step != StepService {
		t.Errorf("el estado de yin se contaminó: %q", yinState.Step)
	}
	if mariaState.Step != StepConfirm {
		t.Errorf("el estado de maria se contaminó: %q", mariaState.Step)
	}

	// Limpiar uno no toca al otro.
	if err := store.Clear(ctx, yin, phone); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if _, ok, _ := store.Get(ctx, yin, phone); ok {
		t.Error("yin debería haberse limpiado")
	}
	if _, ok, _ := store.Get(ctx, maria, phone); !ok {
		t.Error("maria no debería haberse limpiado")
	}
}

func TestMemoryStoreCaduca(t *testing.T) {
	store := NewMemoryStore(15 * time.Minute)
	ctx := context.Background()

	base := time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return base }

	if err := store.Save(ctx, yin, phone, State{Step: StepSlot}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Justo dentro de la ventana sigue viva.
	store.now = func() time.Time { return base.Add(14 * time.Minute) }
	if _, ok, _ := store.Get(ctx, yin, phone); !ok {
		t.Error("dentro del TTL la conversación debería seguir viva")
	}

	// Pasada la ventana, se empieza de cero.
	store.now = func() time.Time { return base.Add(16 * time.Minute) }
	if _, ok, _ := store.Get(ctx, yin, phone); ok {
		t.Error("pasado el TTL la conversación debería haber caducado")
	}
}

// Sin negocio o sin teléfono no hay clave que valga: no se guarda nada.
func TestMemoryStoreIgnoraClavesIncompletas(t *testing.T) {
	store := NewMemoryStore(DefaultTTL)
	ctx := context.Background()

	if err := store.Save(ctx, "", phone, State{Step: StepDay}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.Save(ctx, yin, "", State{Step: StepDay}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if _, ok, _ := store.Get(ctx, "", phone); ok {
		t.Error("sin negocio no debería recuperar nada")
	}
	if _, ok, _ := store.Get(ctx, yin, ""); ok {
		t.Error("sin teléfono no debería recuperar nada")
	}
}

func TestNewMemoryStoreAplicaTTLPorDefecto(t *testing.T) {
	if got := NewMemoryStore(0).ttl; got != DefaultTTL {
		t.Errorf("un TTL no válido debería caer en el de por defecto, es %s", got)
	}
}
