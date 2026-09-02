package whatsapp

import (
	"context"
	"testing"
	"time"
)

func TestMemoryDeduplicatorRecuerdaLoMarcado(t *testing.T) {
	ctx := context.Background()
	dedup := NewMemoryDeduplicator(time.Minute)

	seen, err := dedup.Seen(ctx, "wamid.uno")
	if err != nil || seen {
		t.Fatalf("Seen antes de Mark = %v, %v", seen, err)
	}

	if err := dedup.Mark(ctx, "wamid.uno"); err != nil {
		t.Fatalf("Mark: %v", err)
	}

	if seen, err = dedup.Seen(ctx, "wamid.uno"); err != nil || !seen {
		t.Fatalf("Seen tras Mark = %v, %v", seen, err)
	}
	// Cada mensaje es independiente.
	if seen, _ = dedup.Seen(ctx, "wamid.dos"); seen {
		t.Error("otro id no debería estar marcado")
	}
}

func TestMemoryDeduplicatorOlvidaLoCaducado(t *testing.T) {
	ctx := context.Background()
	dedup := NewMemoryDeduplicator(time.Minute)

	// Reloj controlado: la caducidad se prueba sin esperar un minuto.
	now := time.Now()
	dedup.now = func() time.Time { return now }

	if err := dedup.Mark(ctx, "wamid.viejo"); err != nil {
		t.Fatalf("Mark: %v", err)
	}

	now = now.Add(2 * time.Minute)
	if seen, _ := dedup.Seen(ctx, "wamid.viejo"); seen {
		t.Error("pasado el TTL debería haberse olvidado")
	}
}

func TestMemoryDeduplicatorNoCreceSinLimite(t *testing.T) {
	ctx := context.Background()
	dedup := NewMemoryDeduplicator(time.Minute)
	dedup.max = 10

	for i := 0; i < 50; i++ {
		if err := dedup.Mark(ctx, "wamid."+string(rune('a'+i%26))+string(rune('0'+i/26))); err != nil {
			t.Fatalf("Mark: %v", err)
		}
	}

	if len(dedup.seen) > dedup.max {
		t.Fatalf("el mapa creció hasta %d, con tope %d", len(dedup.seen), dedup.max)
	}
}

func TestMemoryDeduplicatorTTLPorDefecto(t *testing.T) {
	if dedup := NewMemoryDeduplicator(0); dedup.ttl != DefaultDedupTTL {
		t.Errorf("ttl = %v, se esperaba el valor por defecto", dedup.ttl)
	}
}
