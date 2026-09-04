package whatsapp

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

/*
 * Tests de integración del deduplicador en PostgreSQL.
 *
 * Misma estrategia que el resto: sin TEST_DATABASE_URL se saltan, para que
 * `go test ./...` siga siendo ejecutable sin base.
 *
 * Lo que solo se puede comprobar aquí es lo que motivó la tabla: que un
 * reinicio del bot no borre la memoria de qué mensajes ya se contestaron.
 */
func newPostgresDedup(t *testing.T, ttl time.Duration) (*PostgresDeduplicator, *pgxpool.Pool) {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida: se omite el test de integración")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("no se pudo crear el pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("PostgreSQL no responde: %v", err)
	}
	t.Cleanup(pool.Close)

	return NewPostgresDeduplicator(pool, ttl), pool
}

// cleanupMessages borra las marcas del test. Es el único sitio del paquete que
// hace DELETE sobre processed_messages.
func cleanupMessages(t *testing.T, pool *pgxpool.Pool, ids ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = pool.Exec(context.Background(),
				`DELETE FROM processed_messages WHERE message_id = $1`, id)
		}
	})
}

func TestPostgresDedupMarcaYReconoce(t *testing.T) {
	dedup, pool := newPostgresDedup(t, DefaultDedupTTL)
	ctx := context.Background()

	const id = "wamid.test.dedup.basico"
	cleanupMessages(t, pool, id)

	seen, err := dedup.Seen(ctx, id)
	if err != nil {
		t.Fatalf("Seen: %v", err)
	}
	if seen {
		t.Fatal("un mensaje nuevo no puede estar visto")
	}

	if err := dedup.Mark(ctx, id); err != nil {
		t.Fatalf("Mark: %v", err)
	}

	seen, err = dedup.Seen(ctx, id)
	if err != nil {
		t.Fatalf("Seen: %v", err)
	}
	if !seen {
		t.Fatal("tras marcarlo debería reconocerse como visto")
	}
}

/*
 * El caso que justifica la tabla.
 *
 * Un deduplicador nuevo sobre el mismo pool es lo que ve el bot después de
 * reiniciarse: el proceso perdió su memoria, pero el reenvío de Meta debe
 * seguir descartándose.
 */
func TestPostgresDedupSobreviveAlReinicio(t *testing.T) {
	dedup, pool := newPostgresDedup(t, DefaultDedupTTL)
	ctx := context.Background()

	const id = "wamid.test.dedup.reinicio"
	cleanupMessages(t, pool, id)

	if err := dedup.Mark(ctx, id); err != nil {
		t.Fatalf("Mark: %v", err)
	}

	// Otro proceso, misma base.
	reiniciado := NewPostgresDeduplicator(pool, DefaultDedupTTL)

	seen, err := reiniciado.Seen(ctx, id)
	if err != nil {
		t.Fatalf("Seen: %v", err)
	}
	if !seen {
		t.Fatal("tras un reinicio el mensaje debería seguir marcado como visto")
	}

	// Y con la implementación en memoria, el mismo escenario falla: es el
	// comportamiento que esta tabla viene a corregir.
	enMemoria := NewMemoryDeduplicator(DefaultDedupTTL)
	if seen, _ := enMemoria.Seen(ctx, id); seen {
		t.Fatal("el deduplicador en memoria no puede saber nada tras un reinicio")
	}
}

// Marcar dos veces el mismo id no es un error: la clave primaria no debe
// hacer fallar un reenvío.
func TestPostgresDedupMarcarDosVecesNoFalla(t *testing.T) {
	dedup, pool := newPostgresDedup(t, DefaultDedupTTL)
	ctx := context.Background()

	const id = "wamid.test.dedup.repetido"
	cleanupMessages(t, pool, id)

	for i := 0; i < 3; i++ {
		if err := dedup.Mark(ctx, id); err != nil {
			t.Fatalf("Mark %d: %v", i+1, err)
		}
	}

	var filas int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM processed_messages WHERE message_id = $1`, id).Scan(&filas); err != nil {
		t.Fatalf("consulta: %v", err)
	}
	if filas != 1 {
		t.Errorf("debería quedar una sola fila, hay %d", filas)
	}
}

/*
 * Pasada la ventana, el id deja de considerarse visto.
 *
 * La condición está en la consulta, no en que la limpieza haya corrido: una
 * fila vieja que siga en la tabla no debe bloquear nada.
 */
func TestPostgresDedupCaduca(t *testing.T) {
	dedup, pool := newPostgresDedup(t, 30*time.Minute)
	ctx := context.Background()

	const id = "wamid.test.dedup.caducado"
	cleanupMessages(t, pool, id)

	base := time.Now().UTC()
	dedup.now = func() time.Time { return base }
	if err := dedup.Mark(ctx, id); err != nil {
		t.Fatalf("Mark: %v", err)
	}

	// Dentro de la ventana sigue visto.
	dedup.now = func() time.Time { return base.Add(29 * time.Minute) }
	if seen, _ := dedup.Seen(ctx, id); !seen {
		t.Error("dentro de la ventana debería seguir visto")
	}

	// Fuera de la ventana, no.
	dedup.now = func() time.Time { return base.Add(31 * time.Minute) }
	if seen, _ := dedup.Seen(ctx, id); seen {
		t.Error("pasada la ventana no debería contar como visto")
	}
}

// La poda borra lo caducado y respeta lo vigente.
func TestPostgresDedupPoda(t *testing.T) {
	dedup, pool := newPostgresDedup(t, 30*time.Minute)
	ctx := context.Background()

	const viejo = "wamid.test.dedup.poda.viejo"
	const nuevo = "wamid.test.dedup.poda.nuevo"
	cleanupMessages(t, pool, viejo, nuevo)

	base := time.Now().UTC()

	dedup.now = func() time.Time { return base.Add(-2 * time.Hour) }
	if err := dedup.Mark(ctx, viejo); err != nil {
		t.Fatalf("Mark viejo: %v", err)
	}

	dedup.now = func() time.Time { return base }
	if err := dedup.Mark(ctx, nuevo); err != nil {
		t.Fatalf("Mark nuevo: %v", err)
	}

	if err := dedup.purge(ctx); err != nil {
		t.Fatalf("purge: %v", err)
	}

	var quedaViejo, quedaNuevo int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM processed_messages WHERE message_id = $1`, viejo).Scan(&quedaViejo); err != nil {
		t.Fatalf("consulta: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM processed_messages WHERE message_id = $1`, nuevo).Scan(&quedaNuevo); err != nil {
		t.Fatalf("consulta: %v", err)
	}

	if quedaViejo != 0 {
		t.Error("la marca caducada debería haberse borrado")
	}
	if quedaNuevo != 1 {
		t.Error("la marca vigente no debería borrarse")
	}
}

// Un id vacío no se guarda ni se consulta: no identifica ningún mensaje.
func TestPostgresDedupIgnoraIdVacio(t *testing.T) {
	dedup, _ := newPostgresDedup(t, DefaultDedupTTL)
	ctx := context.Background()

	if seen, err := dedup.Seen(ctx, ""); err != nil || seen {
		t.Errorf("un id vacío nunca está visto: seen=%v err=%v", seen, err)
	}
	if err := dedup.Mark(ctx, ""); err != nil {
		t.Errorf("marcar un id vacío no debería fallar: %v", err)
	}
}
