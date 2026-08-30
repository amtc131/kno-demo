package business

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// selectColumns es la proyección única del recurso. Se declara una sola vez
// para que BySlug y ByID no puedan desalinearse al escanear.
const selectColumns = `id, slug, name, legal_name, category,
	COALESCE(phone, ''), COALESCE(whatsapp, ''), active`

// PostgresRepository lee negocios del esquema de infrastructure/postgres/init.sql.
//
// Sin ORM y sin generación de código: pgx con SQL a la vista. Las consultas van
// siempre parametrizadas ($1), nunca concatenadas.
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

func (r *PostgresRepository) BySlug(ctx context.Context, slug string) (Business, error) {
	const query = `SELECT ` + selectColumns + ` FROM businesses WHERE slug = $1 AND active`
	return r.queryOne(ctx, query, slug)
}

func (r *PostgresRepository) ByID(ctx context.Context, id string) (Business, error) {
	const query = `SELECT ` + selectColumns + ` FROM businesses WHERE id = $1 AND active`
	return r.queryOne(ctx, query, id)
}

// Ping expone el estado real de la conexión para el health check.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *PostgresRepository) queryOne(ctx context.Context, query string, arg string) (Business, error) {
	var b Business

	err := r.pool.QueryRow(ctx, query, arg).Scan(
		&b.ID,
		&b.Slug,
		&b.Name,
		&b.LegalName,
		&b.Category,
		&b.Phone,
		&b.WhatsApp,
		&b.Active,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		// Se traduce al error del dominio: quien llama no debe conocer pgx.
		return Business{}, ErrNotFound
	}
	if err != nil {
		return Business{}, fmt.Errorf("business: consulta fallida: %w", err)
	}

	return b, nil
}
