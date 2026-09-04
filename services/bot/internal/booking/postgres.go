package booking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// appointmentColumns es la proyección única de la cita, declarada una sola vez
// para que no pueda desalinearse con el Scan. Mismo patrón que
// business.businessColumns.
const appointmentColumns = `id, business_id, COALESCE(service_id, ''),
	customer_name, customer_phone, starts_at, ends_at, status, notes,
	created_at, updated_at`

/*
 * exclusionViolation es el SQLSTATE que devuelve PostgreSQL cuando una fila
 * choca con una restricción EXCLUDE. Es la forma en que la base dice "ese hueco
 * ya está cogido" y llega igual tanto si la otra cita se insertó hace una hora
 * como si entró un microsegundo antes desde otra conexión.
 */
const exclusionViolation = "23P01"

// PostgresRepository lee y escribe las citas del esquema de
// infrastructure/postgres/migrations. Sin ORM: pgx con SQL a la vista y siempre
// parametrizado.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Ambas implementaciones deben seguir cumpliendo el mismo contrato.
var (
	_ Repository = (*PostgresRepository)(nil)
	_ Repository = (*MemoryRepository)(nil)
)

/*
 * Create inserta la cita.
 *
 * Aquí es donde se resuelve la doble reserva: no hay transacción explícita ni
 * bloqueo, porque la restricción appointments_sin_solape ya hace imposible que
 * entren dos citas confirmadas solapadas del mismo negocio. De dos INSERT
 * concurrentes, uno gana y el otro recibe 23P01.
 */
func (r *PostgresRepository) Create(ctx context.Context, a Appointment) error {
	if a.BusinessID == "" {
		return ErrEmptyBusinessID
	}

	const query = `INSERT INTO appointments
		(id, business_id, service_id, customer_name, customer_phone,
		 starts_at, ends_at, status, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err := r.pool.Exec(ctx, query,
		a.ID, a.BusinessID, a.ServiceID, a.CustomerName, a.CustomerPhone,
		a.StartsAt, a.EndsAt, string(a.Status), a.Notes, a.CreatedAt, a.UpdatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == exclusionViolation {
		return ErrSlotTaken
	}
	if err != nil {
		return fmt.Errorf("booking: no se pudo crear la cita: %w", err)
	}

	return nil
}

// ByID acota siempre por business_id: con un id de cita suelto no se llega a la
// cita de otro negocio, ni siquiera acertando el identificador.
func (r *PostgresRepository) ByID(ctx context.Context, businessID, appointmentID string) (Appointment, error) {
	if businessID == "" {
		return Appointment{}, ErrEmptyBusinessID
	}

	const query = `SELECT ` + appointmentColumns + ` FROM appointments
		WHERE business_id = $1 AND id = $2`

	a, err := scanAppointment(r.pool.QueryRow(ctx, query, businessID, appointmentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Appointment{}, ErrNotFound
	}
	if err != nil {
		return Appointment{}, fmt.Errorf("booking: consulta de la cita fallida: %w", err)
	}

	return a, nil
}

/*
 * ListInRange devuelve las citas que se solapan con [from, to).
 *
 * La condición es de solape y no de "empieza dentro": una cita que arrancó
 * antes de la ventana pero sigue viva dentro de ella también ocupa sitio. El
 * orden lo pone la consulta para que la disponibilidad no dependa del plan de
 * ejecución.
 */
func (r *PostgresRepository) ListInRange(ctx context.Context, businessID string, from, to time.Time) ([]Appointment, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}

	const query = `SELECT ` + appointmentColumns + ` FROM appointments
		WHERE business_id = $1 AND starts_at < $3 AND ends_at > $2
		ORDER BY starts_at`

	rows, err := r.pool.Query(ctx, query, businessID, from, to)
	if err != nil {
		return nil, fmt.Errorf("booking: consulta de citas fallida: %w", err)
	}
	defer rows.Close()

	var list []Appointment
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, fmt.Errorf("booking: cita ilegible: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("booking: lectura de citas interrumpida: %w", err)
	}

	return list, nil
}

/*
 * Cancel cambia el estado, nunca borra la fila.
 *
 * Al quedar fuera del índice parcial de appointments_sin_solape, la cita
 * cancelada deja de bloquear el hueco en el mismo instante: liberar
 * disponibilidad no necesita ningún paso adicional.
 *
 * Es idempotente: cancelar dos veces la misma cita no es un error.
 */
func (r *PostgresRepository) Cancel(ctx context.Context, businessID, appointmentID string, at time.Time) error {
	if businessID == "" {
		return ErrEmptyBusinessID
	}

	const query = `UPDATE appointments SET status = $3, updated_at = $4
		WHERE business_id = $1 AND id = $2`

	tag, err := r.pool.Exec(ctx, query, businessID, appointmentID, string(StatusCancelled), at)
	if err != nil {
		return fmt.Errorf("booking: no se pudo cancelar la cita: %w", err)
	}
	// Sin filas tocadas, o la cita no existe o es de otro negocio. Las dos
	// cosas se responden igual.
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// Ping expone el estado real de la conexión, igual que en business.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

// scanner cubre a la vez pgx.Row y pgx.Rows, que es lo único que necesita
// scanAppointment para servir a ByID y a ListInRange sin duplicar el Scan.
type scanner interface {
	Scan(dest ...any) error
}

func scanAppointment(row scanner) (Appointment, error) {
	var (
		a      Appointment
		status string
	)
	err := row.Scan(&a.ID, &a.BusinessID, &a.ServiceID, &a.CustomerName,
		&a.CustomerPhone, &a.StartsAt, &a.EndsAt, &status, &a.Notes,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return Appointment{}, err
	}
	a.Status = Status(status)
	return a, nil
}
