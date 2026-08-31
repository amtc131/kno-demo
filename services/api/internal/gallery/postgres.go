package gallery

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// foreignKeyViolation es el SQLSTATE de PostgreSQL cuando la pareja
// (business_id, image_id) no existe en `images`.
const foreignKeyViolation = "23503"

/*
 * El JOIN se hace en la base y no en el cliente: el frontend pide la galería una
 * vez y recibe título e imagen juntos, sin tener que hablar también con el
 * servicio de imágenes.
 *
 * Se une por las dos columnas, no solo por image_id: unir por una sola dejaría
 * la puerta abierta a cruzar negocios si algún día la clave foránea cambiara.
 */
const selectItems = `
	SELECT g.business_id, g.gallery_item_id, g.image_id, g.title, g.alt_text,
	       g.position, g.published, g.created_at, g.updated_at,
	       i.image_path, i.thumbnail_path, i.width, i.height
	  FROM gallery_items g
	  JOIN images i
	    ON i.business_id = g.business_id AND i.image_id = g.image_id`

// orderPublic deja primero lo que el negocio puso primero. `created_at DESC`
// desempata de forma estable cuando varias comparten posición.
const orderPublic = ` ORDER BY g.position ASC, g.created_at DESC, g.gallery_item_id ASC`

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, item Item) error {
	const query = `
		INSERT INTO gallery_items (
			business_id, gallery_item_id, image_id, title, alt_text, position, published
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		item.BusinessID, item.GalleryItemID, item.ImageID,
		item.Title, item.AltText, item.Position, item.Published,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return ErrUnknownImage
	}
	if err != nil {
		return fmt.Errorf("gallery: no se pudo insertar: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListPublishedByBusiness(ctx context.Context, businessID string) ([]Item, error) {
	const query = selectItems + ` WHERE g.business_id = $1 AND g.published` + orderPublic
	return r.list(ctx, query, businessID)
}

func (r *PostgresRepository) ListByBusiness(ctx context.Context, businessID string) ([]Item, error) {
	const query = selectItems + ` WHERE g.business_id = $1` + orderPublic
	return r.list(ctx, query, businessID)
}

func (r *PostgresRepository) ByID(ctx context.Context, businessID, galleryItemID string) (Item, error) {
	// Siempre por las dos columnas: buscar solo por gallery_item_id permitiría
	// alcanzar el elemento de otro negocio.
	const query = selectItems + ` WHERE g.business_id = $1 AND g.gallery_item_id = $2`

	item, err := scan(r.pool.QueryRow(ctx, query, businessID, galleryItemID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, err
	}
	return item, nil
}

func (r *PostgresRepository) list(ctx context.Context, query, businessID string) ([]Item, error) {
	rows, err := r.pool.Query(ctx, query, businessID)
	if err != nil {
		return nil, fmt.Errorf("gallery: consulta fallida: %w", err)
	}
	defer rows.Close()

	// Nunca nil: una galería vacía es una lista vacía, no null.
	items := make([]Item, 0)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gallery: lectura fallida: %w", err)
	}
	return items, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scan(s scanner) (Item, error) {
	var item Item
	err := s.Scan(
		&item.BusinessID,
		&item.GalleryItemID,
		&item.ImageID,
		&item.Title,
		&item.AltText,
		&item.Position,
		&item.Published,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.ImagePath,
		&item.ThumbnailPath,
		&item.Width,
		&item.Height,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, err
	}
	if err != nil {
		return Item{}, fmt.Errorf("gallery: no se pudo leer la fila: %w", err)
	}
	return item, nil
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) Update(
	ctx context.Context,
	businessID, galleryItemID string,
	changes Changes,
) (Item, error) {
	/*
	 * COALESCE deja intacto lo que no venga: los parámetros nulos (punteros
	 * nil) no pisan la columna. Así una sola sentencia sirve para cualquier
	 * combinación de campos sin construir SQL dinámico.
	 *
	 * El WHERE lleva siempre las dos columnas: sin business_id, un id de otro
	 * negocio sería editable.
	 */
	const query = `
		UPDATE gallery_items
		   SET title     = COALESCE($3, title),
		       alt_text  = COALESCE($4, alt_text),
		       position  = COALESCE($5, position),
		       published = COALESCE($6, published),
		       updated_at = now()
		 WHERE business_id = $1 AND gallery_item_id = $2`

	tag, err := r.pool.Exec(ctx, query, businessID, galleryItemID,
		changes.Title, changes.AltText, changes.Position, changes.Published)
	if err != nil {
		return Item{}, fmt.Errorf("gallery: no se pudo actualizar: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return Item{}, ErrNotFound
	}

	// Se relee para devolver el elemento con los datos de su imagen.
	return r.ByID(ctx, businessID, galleryItemID)
}

func (r *PostgresRepository) Delete(ctx context.Context, businessID, galleryItemID string) error {
	// Solo desaparece el elemento de la galería; la fila de images se queda.
	const query = `DELETE FROM gallery_items WHERE business_id = $1 AND gallery_item_id = $2`

	tag, err := r.pool.Exec(ctx, query, businessID, galleryItemID)
	if err != nil {
		return fmt.Errorf("gallery: no se pudo eliminar: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
