package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/*
 * PostgresDeduplicator recuerda los mensajes ya atendidos en la base.
 *
 * Es la implementación que hace falta para operar: MemoryDeduplicator pierde la
 * memoria al reiniciar, y un reenvío de Meta llegado justo después se atiende
 * como si fuera nuevo, con lo que el cliente recibe la misma respuesta dos
 * veces. Con la tabla, un despliegue o un reinicio dejan de ser visibles para
 * quien está escribiendo.
 *
 * Mismo contrato que la de memoria: se sustituye una por otra en main.go sin
 * tocar el handler.
 */
type PostgresDeduplicator struct {
	pool *pgxpool.Pool
	ttl  time.Duration
	// marks cuenta inserciones para podar de vez en cuando, sin goroutine de
	// fondo ni tarea programada.
	marks atomic.Uint64
	// now se inyecta para poder probar la caducidad sin esperar.
	now func() time.Time
}

// purgeEvery es cada cuántas marcas se limpian las caducadas. Suficientemente
// alto para no pagar un DELETE por mensaje, suficientemente bajo para que la
// tabla no crezca sin control en un piloto.
const purgeEvery = 500

func NewPostgresDeduplicator(pool *pgxpool.Pool, ttl time.Duration) *PostgresDeduplicator {
	if ttl <= 0 {
		ttl = DefaultDedupTTL
	}
	return &PostgresDeduplicator{pool: pool, ttl: ttl, now: time.Now}
}

var _ MessageDeduplicator = (*PostgresDeduplicator)(nil)

/*
 * Seen dice si el mensaje ya se atendió dentro de la ventana.
 *
 * La condición de antigüedad va en la consulta y no depende de que la limpieza
 * haya pasado: una fila vieja que siga en la tabla no bloquea un id reutilizado.
 */
func (d *PostgresDeduplicator) Seen(ctx context.Context, messageID string) (bool, error) {
	if messageID == "" {
		return false, nil
	}

	const query = `SELECT 1 FROM processed_messages
		WHERE message_id = $1 AND received_at > $2`

	var found int
	err := d.pool.QueryRow(ctx, query, messageID, d.now().Add(-d.ttl)).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("whatsapp: no se pudo comprobar el duplicado: %w", err)
	}

	return true, nil
}

/*
 * Mark registra el mensaje como atendido.
 *
 * ON CONFLICT actualiza la marca de tiempo en vez de fallar: si el mismo id
 * vuelve tras caducar, la ventana se cuenta desde ahora.
 *
 * Queda una ventana conocida, la misma que ya tenía la implementación en
 * memoria: dos entregas del mismo wamid procesadas a la vez pueden pasar las
 * dos por Seen antes de que ninguna llegue a Mark. Cerrarla del todo pide un
 * reclamo atómico (un solo INSERT que diga si ganó), y eso cambia la interfaz
 * MessageDeduplicator. Los reenvíos reales de Meta llegan con segundos de
 * diferencia, no simultáneos.
 */
func (d *PostgresDeduplicator) Mark(ctx context.Context, messageID string) error {
	if messageID == "" {
		return nil
	}

	const query = `INSERT INTO processed_messages (message_id, received_at)
		VALUES ($1, $2)
		ON CONFLICT (message_id) DO UPDATE SET received_at = EXCLUDED.received_at`

	if _, err := d.pool.Exec(ctx, query, messageID, d.now()); err != nil {
		return fmt.Errorf("whatsapp: no se pudo registrar el mensaje: %w", err)
	}

	if d.marks.Add(1)%purgeEvery == 0 {
		// La poda es mantenimiento, no parte de atender el mensaje: si falla,
		// el mensaje ya está registrado y la respuesta sigue su camino.
		_ = d.purge(ctx)
	}

	return nil
}

// purge borra las marcas que ya no pueden distinguir un duplicado.
func (d *PostgresDeduplicator) purge(ctx context.Context) error {
	const query = `DELETE FROM processed_messages WHERE received_at <= $1`

	if _, err := d.pool.Exec(ctx, query, d.now().Add(-d.ttl)); err != nil {
		return fmt.Errorf("whatsapp: no se pudieron limpiar los mensajes vistos: %w", err)
	}
	return nil
}
