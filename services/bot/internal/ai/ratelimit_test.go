package ai

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// countingInterpreter cuenta cuántas llamadas llegaron al modelo de verdad.
type countingInterpreter struct {
	mu    sync.Mutex
	calls int
}

func (c *countingInterpreter) Name() string { return "contador" }

func (c *countingInterpreter) Interpret(context.Context, string) (Interpretation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	return Interpretation{Intent: IntentServices, Confidence: 1}, nil
}

func (c *countingInterpreter) total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

func TestRateLimitedCortaAlSuperarElTope(t *testing.T) {
	inner := &countingInterpreter{}
	limited := NewRateLimited(inner, 3, time.Minute)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := limited.Interpret(ctx, "algo"); err != nil {
			t.Fatalf("la llamada %d debería pasar: %v", i+1, err)
		}
	}

	if _, err := limited.Interpret(ctx, "algo"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("se esperaba ErrRateLimited, se obtuvo %v", err)
	}

	// La llamada bloqueada no llega al proveedor: ese es el punto.
	if inner.total() != 3 {
		t.Fatalf("llamadas al modelo = %d, se esperaban 3", inner.total())
	}
}

// Pasada la ventana se vuelve a permitir.
func TestRateLimitedSeRecuperaTrasLaVentana(t *testing.T) {
	inner := &countingInterpreter{}
	limited := NewRateLimited(inner, 1, 40*time.Millisecond)
	ctx := context.Background()

	if _, err := limited.Interpret(ctx, "algo"); err != nil {
		t.Fatalf("la primera llamada debería pasar: %v", err)
	}
	if _, err := limited.Interpret(ctx, "algo"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("la segunda debería estar limitada, se obtuvo %v", err)
	}

	time.Sleep(60 * time.Millisecond)

	if _, err := limited.Interpret(ctx, "algo"); err != nil {
		t.Fatalf("tras la ventana debería volver a pasar: %v", err)
	}
	if inner.total() != 2 {
		t.Fatalf("llamadas al modelo = %d, se esperaban 2", inner.total())
	}
}

// Con el tope en cero no se limita: es la forma de apagarlo.
func TestRateLimitedConTopeCeroNoLimita(t *testing.T) {
	inner := &countingInterpreter{}
	limited := NewRateLimited(inner, 0, time.Minute)

	for i := 0; i < 50; i++ {
		if _, err := limited.Interpret(context.Background(), "algo"); err != nil {
			t.Fatalf("no debería limitar: %v", err)
		}
	}
	if inner.total() != 50 {
		t.Fatalf("llamadas al modelo = %d", inner.total())
	}
}

// El contador se toca desde varias goroutines: el webhook atiende en paralelo.
func TestRateLimitedEsSeguroEnConcurrencia(t *testing.T) {
	inner := &countingInterpreter{}
	const tope = 10
	limited := NewRateLimited(inner, tope, time.Minute)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = limited.Interpret(context.Background(), "algo")
		}()
	}
	wg.Wait()

	if got := inner.total(); got != tope {
		t.Fatalf("llamadas al modelo = %d, se esperaban exactamente %d", got, tope)
	}
}

func TestRateLimitedConservaElNombre(t *testing.T) {
	limited := NewRateLimited(&countingInterpreter{}, 1, time.Minute)

	if limited.Name() != "contador" {
		t.Fatalf("Name = %q: el decorador debe ser transparente", limited.Name())
	}
}
