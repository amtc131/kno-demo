package metadata

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// selectColumns se declara una vez para que las tres consultas escaneen lo
// mismo y no puedan desalinearse.
const selectColumns = `business_id, image_id, image_path, thumbnail_path, image_url, thumbnail_url,
	width, height, original_size_bytes, output_size_bytes, thumbnail_size_bytes,
	content_type, created_at`

// foreignKeyViolation es el SQLSTATE que devuelve PostgreSQL cuando el
// business_id no existe en `businesses`.
const foreignKeyViolation = "23503"

// PostgresRepository implementa Repository sobre la tabla `images`.
// SQL a la vista y siempre parametrizado; sin ORM.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, image Image) error {
	const query = `
		INSERT INTO images (
			business_id, image_id, image_path, thumbnail_path,
			image_url, thumbnail_url,
			width, height, original_size_bytes, output_size_bytes,
			thumbnail_size_bytes, content_type
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := r.pool.Exec(ctx, query,
		image.BusinessID, image.ImageID, image.ImagePath, image.ThumbnailPath,
		image.ImageURL, image.ThumbnailURL,
		image.Width, image.Height, image.OriginalSizeBytes, image.OutputSizeBytes,
		image.ThumbnailSizeBytes, image.ContentType,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return ErrUnknownBusiness
	}
	if err != nil {
		return fmt.Errorf("metadata: no se pudo insertar: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListByBusiness(ctx context.Context, businessID string) ([]Image, error) {
	// Más recientes primero; el índice (business_id, created_at DESC) lo sirve
	// sin ordenar en memoria.
	const query = `SELECT ` + selectColumns + `
		FROM images WHERE business_id = $1 ORDER BY created_at DESC, image_id DESC`

	rows, err := r.pool.Query(ctx, query, businessID)
	if err != nil {
		return nil, fmt.Errorf("metadata: consulta fallida: %w", err)
	}
	defer rows.Close()

	// Nunca nil: un negocio sin imágenes devuelve una lista vacía, no null.
	images := make([]Image, 0)
	for rows.Next() {
		image, err := scan(rows)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("metadata: lectura fallida: %w", err)
	}

	return images, nil
}

func (r *PostgresRepository) ByID(ctx context.Context, businessID, imageID string) (Image, error) {
	// Siempre por (business_id, image_id): buscar solo por image_id permitiría
	// que un negocio alcanzara la imagen de otro.
	const query = `SELECT ` + selectColumns + `
		FROM images WHERE business_id = $1 AND image_id = $2`

	image, err := scan(r.pool.QueryRow(ctx, query, businessID, imageID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Image{}, ErrNotFound
	}
	if err != nil {
		return Image{}, err
	}
	return image, nil
}

// scanner cubre a pgx.Row y pgx.Rows, que comparten la firma de Scan.
type scanner interface {
	Scan(dest ...any) error
}

func scan(s scanner) (Image, error) {
	var img Image
	err := s.Scan(
		&img.BusinessID,
		&img.ImageID,
		&img.ImagePath,
		&img.ThumbnailPath,
		&img.ImageURL,
		&img.ThumbnailURL,
		&img.Width,
		&img.Height,
		&img.OriginalSizeBytes,
		&img.OutputSizeBytes,
		&img.ThumbnailSizeBytes,
		&img.ContentType,
		&img.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Image{}, err
	}
	if err != nil {
		return Image{}, fmt.Errorf("metadata: no se pudo leer la fila: %w", err)
	}
	return img, nil
}

var _ Repository = (*PostgresRepository)(nil)
