// Package gallery es la capa editorial sobre las imágenes de un negocio: qué
// enseña, con qué título y en qué orden.
//
// Vive en la API y no en el servicio de imágenes a propósito: decidir qué se
// publica es dominio del negocio, no del procesamiento de archivos. El servicio
// de imágenes solo sabe de píxeles y bytes.
package gallery

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound: no hay elemento con ese id para ese negocio.
	ErrNotFound = errors.New("gallery: elemento no encontrado")
	// ErrUnknownImage: la imagen no existe, o pertenece a otro negocio. La
	// clave foránea compuesta no distingue entre ambos casos, y desde fuera
	// tampoco debería: en los dos, ese negocio no puede publicarla.
	ErrUnknownImage = errors.New("gallery: la imagen no existe para ese negocio")
)

// Item es un elemento de la galería junto con los datos de su imagen.
//
// La parte editorial (título, texto alternativo, orden, publicado) sale de
// `gallery_items`; las rutas y dimensiones vienen de `images` por JOIN, para
// que el frontend resuelva la galería con una sola petición.
type Item struct {
	BusinessID    string
	GalleryItemID string
	ImageID       string
	Title         string
	AltText       string
	Position      int
	Published     bool
	CreatedAt     time.Time
	UpdatedAt     time.Time

	// De `images`: rutas relativas, no URLs. La URL se compone al responder.
	ImagePath     string
	ThumbnailPath string
	Width         int
	Height        int
}

// Repository es el acceso a la galería.
//
// Todas las operaciones reciben el businessID: no existe forma de pedir un
// elemento sin decir de qué negocio es.
type Repository interface {
	Create(ctx context.Context, item Item) error
	// ListPublishedByBusiness es lo que ve el público.
	ListPublishedByBusiness(ctx context.Context, businessID string) ([]Item, error)
	// ListByBusiness incluye lo no publicado; es para el panel del dueño.
	ListByBusiness(ctx context.Context, businessID string) ([]Item, error)
	ByID(ctx context.Context, businessID, galleryItemID string) (Item, error)
	// Update aplica solo los campos presentes en Changes y devuelve el
	// elemento ya actualizado.
	Update(ctx context.Context, businessID, galleryItemID string, changes Changes) (Item, error)
	// Delete retira el elemento de la galería. NO toca la imagen: el archivo y
	// su fila en la tabla images siguen existiendo, porque la misma imagen
	// puede tener otros usos.
	Delete(ctx context.Context, businessID, galleryItemID string) error
}

/*
 * Changes son los campos editables de un elemento.
 *
 * Punteros a propósito: es la única forma de distinguir "no lo mandaron" de
 * "lo mandaron con valor cero". Sin esto, published:false y position:0 serían
 * indistinguibles de omitirlos.
 */
type Changes struct {
	Title     *string
	AltText   *string
	Position  *int
	Published *bool
}

// IsEmpty dice si no hay nada que cambiar.
func (c Changes) IsEmpty() bool {
	return c.Title == nil && c.AltText == nil && c.Position == nil && c.Published == nil
}
