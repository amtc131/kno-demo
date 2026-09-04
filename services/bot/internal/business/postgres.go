package business

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// businessColumns es la proyección única del negocio, declarada una sola vez
// para que no pueda desalinearse con el Scan.
const businessColumns = `id, slug, name,
	COALESCE(booking_url, ''), COALESCE(maps_url, ''), COALESCE(timezone, '')`

// PostgresRepository lee del esquema de infrastructure/postgres/init.sql.
//
// Sin ORM: pgx con SQL a la vista y siempre parametrizado ($1), nunca
// concatenado. Mismo patrón que services/api/internal/business.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository envuelve un pool ya conectado.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Ambas implementaciones deben seguir cumpliendo el mismo contrato.
var (
	_ Repository = (*PostgresRepository)(nil)
	_ Repository = (*MemoryRepository)(nil)
)

/*
 * ByPhoneNumberID traduce el número de Meta en el negocio que lo usa.
 *
 * El filtro `active` es parte del aislamiento: un negocio dado de baja deja de
 * responder, no pasa a responder como otro.
 */
func (r *PostgresRepository) ByPhoneNumberID(ctx context.Context, phoneNumberID string) (Business, error) {
	if phoneNumberID == "" {
		return Business{}, ErrNotFound
	}

	const query = `SELECT ` + businessColumns + ` FROM businesses
		WHERE whatsapp_phone_number_id = $1 AND active`

	var b Business
	err := r.pool.QueryRow(ctx, query, phoneNumberID).
		Scan(&b.ID, &b.Slug, &b.Name, &b.BookingURL, &b.MapsURL, &b.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		// Se traduce al error del dominio: quien llama no debe conocer pgx.
		return Business{}, ErrNotFound
	}
	if err != nil {
		return Business{}, fmt.Errorf("business: consulta por phone_number_id fallida: %w", err)
	}

	return b, nil
}

/*
 * ByID resuelve el negocio por su identificador.
 *
 * Mismo filtro `active` que ByPhoneNumberID: un negocio dado de baja no
 * responde ni por un camino ni por el otro.
 */
func (r *PostgresRepository) ByID(ctx context.Context, businessID string) (Business, error) {
	if businessID == "" {
		return Business{}, ErrEmptyBusinessID
	}

	const query = `SELECT ` + businessColumns + ` FROM businesses
		WHERE id = $1 AND active`

	var b Business
	err := r.pool.QueryRow(ctx, query, businessID).
		Scan(&b.ID, &b.Slug, &b.Name, &b.BookingURL, &b.MapsURL, &b.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return Business{}, ErrNotFound
	}
	if err != nil {
		return Business{}, fmt.Errorf("business: consulta por id fallida: %w", err)
	}

	return b, nil
}

// ServicesByBusinessID lee el catálogo de un negocio. El business_id es
// obligatorio: sin él la consulta devolvería el catálogo de todos.
func (r *PostgresRepository) ServicesByBusinessID(ctx context.Context, businessID string) ([]Service, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}

	// COALESCE a 0 porque duration_minutes es nullable: el cero es la señal de
	// "sin duración configurada", que booking traduce a negarse a calcular.
	const query = `SELECT id, name, price_cents, duration,
		COALESCE(duration_minutes, 0) FROM services
		WHERE business_id = $1 ORDER BY price_cents, name`

	rows, err := r.pool.Query(ctx, query, businessID)
	if err != nil {
		return nil, fmt.Errorf("business: consulta de servicios fallida: %w", err)
	}
	defer rows.Close()

	var list []Service
	for rows.Next() {
		var s Service
		if err := rows.Scan(&s.ID, &s.Name, &s.PriceCents, &s.Duration, &s.DurationMinutes); err != nil {
			return nil, fmt.Errorf("business: servicio ilegible: %w", err)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("business: lectura de servicios interrumpida: %w", err)
	}

	return list, nil
}

// Ping expone el estado real de la conexión.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

/*
 * HoursByBusinessID devuelve la semana completa en una sola consulta.
 *
 * Las horas se convierten a minutos desde medianoche en SQL para no arrastrar
 * un tipo de fecha hasta el formateo: lo que el bot necesita es "8:00", no un
 * instante. El orden lo pone la consulta —lunes primero, domingo al final—
 * porque es como se lee un horario; el almacenamiento sigue siendo 0=domingo.
 */
func (r *PostgresRepository) HoursByBusinessID(ctx context.Context, businessID string) ([]DayHours, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}

	const query = `SELECT day_of_week::int, closed,
		COALESCE(EXTRACT(HOUR FROM opens_at) * 60 + EXTRACT(MINUTE FROM opens_at), 0)::int,
		COALESCE(EXTRACT(HOUR FROM closes_at) * 60 + EXTRACT(MINUTE FROM closes_at), 0)::int
		FROM business_hours WHERE business_id = $1
		ORDER BY ((day_of_week + 6) % 7)`

	rows, err := r.pool.Query(ctx, query, businessID)
	if err != nil {
		return nil, fmt.Errorf("business: consulta de horario fallida: %w", err)
	}
	defer rows.Close()

	var week []DayHours
	for rows.Next() {
		var (
			day  int
			hour DayHours
		)
		if err := rows.Scan(&day, &hour.Closed, &hour.OpensMinutes, &hour.ClosesMinutes); err != nil {
			return nil, fmt.Errorf("business: horario ilegible: %w", err)
		}
		hour.Weekday = time.Weekday(day)
		week = append(week, hour)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("business: lectura del horario interrumpida: %w", err)
	}

	return week, nil
}
