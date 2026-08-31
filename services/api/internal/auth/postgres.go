package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

const userColumns = `id, email, password_hash, active, created_at, updated_at`

// PostgresRepository implementa Repository sobre users, business_memberships y
// sessions. SQL a la vista y siempre parametrizado; sin ORM.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user User) error {
	const query = `
		INSERT INTO users (id, email, password_hash, active)
		VALUES ($1, $2, $3, $4)`

	_, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.PasswordHash, user.Active)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return ErrUserExists
	}
	if err != nil {
		return fmt.Errorf("auth: no se pudo crear el usuario: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UserByEmail(ctx context.Context, email string) (User, error) {
	// lower() en los dos lados: el índice único es sobre lower(email), así que
	// esta consulta lo usa y la comparación no depende de mayúsculas.
	const query = `SELECT ` + userColumns + ` FROM users WHERE lower(email) = lower($1)`
	return scanUser(r.pool.QueryRow(ctx, query, email))
}

func (r *PostgresRepository) UserByID(ctx context.Context, id string) (User, error) {
	const query = `SELECT ` + userColumns + ` FROM users WHERE id = $1`
	return scanUser(r.pool.QueryRow(ctx, query, id))
}

func (r *PostgresRepository) CreateMembership(ctx context.Context, businessID, userID, role string) error {
	const query = `
		INSERT INTO business_memberships (business_id, user_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (business_id, user_id) DO UPDATE SET role = EXCLUDED.role`

	_, err := r.pool.Exec(ctx, query, businessID, userID, role)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return ErrUnknownBusiness
	}
	if err != nil {
		return fmt.Errorf("auth: no se pudo crear la membresía: %w", err)
	}
	return nil
}

func (r *PostgresRepository) MembershipsByUser(ctx context.Context, userID string) ([]Membership, error) {
	// El JOIN trae slug y nombre para que /me responda de una sola consulta.
	const query = `
		SELECT m.business_id, b.slug, b.name, m.role
		  FROM business_memberships m
		  JOIN businesses b ON b.id = m.business_id
		 WHERE m.user_id = $1
		 ORDER BY b.name ASC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: consulta de membresías fallida: %w", err)
	}
	defer rows.Close()

	memberships := make([]Membership, 0)
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.BusinessID, &m.BusinessSlug, &m.BusinessName, &m.Role); err != nil {
			return nil, fmt.Errorf("auth: no se pudo leer la membresía: %w", err)
		}
		memberships = append(memberships, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("auth: lectura de membresías fallida: %w", err)
	}
	return memberships, nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, session Session) error {
	const query = `INSERT INTO sessions (id, user_id, csrf_token, expires_at) VALUES ($1, $2, $3, $4)`

	if _, err := r.pool.Exec(ctx, query, session.ID, session.UserID, session.CSRFToken, session.ExpiresAt); err != nil {
		return fmt.Errorf("auth: no se pudo crear la sesión: %w", err)
	}
	return nil
}

func (r *PostgresRepository) SessionByID(ctx context.Context, id string) (Session, error) {
	const query = `SELECT id, user_id, csrf_token, created_at, expires_at FROM sessions WHERE id = $1`

	var s Session
	err := r.pool.QueryRow(ctx, query, id).Scan(&s.ID, &s.UserID, &s.CSRFToken, &s.CreatedAt, &s.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("auth: no se pudo leer la sesión: %w", err)
	}
	return s, nil
}

func (r *PostgresRepository) DeleteSession(ctx context.Context, id string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id); err != nil {
		return fmt.Errorf("auth: no se pudo cerrar la sesión: %w", err)
	}
	return nil
}

// DeleteExpiredSessions usa el índice de expires_at, así que es barata aunque
// se invoque en cada login.
func (r *PostgresRepository) DeleteExpiredSessions(ctx context.Context, before time.Time) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= $1`, before); err != nil {
		return fmt.Errorf("auth: no se pudieron limpiar las sesiones vencidas: %w", err)
	}
	return nil
}

func (r *PostgresRepository) DeleteSessionsByUser(ctx context.Context, userID string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("auth: no se pudieron cerrar las sesiones: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(s scanner) (User, error) {
	var u User
	err := s.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("auth: no se pudo leer el usuario: %w", err)
	}
	return u, nil
}

var _ Repository = (*PostgresRepository)(nil)
