// Package metadata guarda lo que el servicio sabe de cada imagen procesada:
// dimensiones, pesos, tipo y dónde vive.
//
// Es metadata técnica y nada más. El título, el texto alternativo, la portada o
// el orden en la galería son contenido editorial del negocio y vivirán en otra
// entidad: mezclarlos aquí ataría el ciclo de vida del archivo al de su
// presentación.
package metadata

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound: no hay imagen con ese id para ese negocio.
	ErrNotFound = errors.New("metadata: imagen no encontrada")
	// ErrUnknownBusiness: el negocio no existe, así que su metadata tampoco
	// puede existir.
	ErrUnknownBusiness = errors.New("metadata: el negocio no existe")
)

// Image es la fila de la tabla `images`.
type Image struct {
	BusinessID string
	ImageID    string
	// Rutas relativas dentro del almacenamiento. Son lo estable: la URL se
	// compone al responder, con el dominio de cada entorno.
	ImagePath     string
	ThumbnailPath string
	// URLs ya resueltas en el momento de la subida. Se siguen guardando por
	// compatibilidad, pero no son la fuente de verdad.
	ImageURL           string
	ThumbnailURL       string
	Width              int
	Height             int
	OriginalSizeBytes  int64
	OutputSizeBytes    int64
	ThumbnailSizeBytes int64
	ContentType        string
	CreatedAt          time.Time
}

// Repository es el acceso a la metadata.
//
// Todas las operaciones reciben el businessID: no existe forma de pedir una
// imagen solo por su id, que es lo que mantiene separados a los negocios.
type Repository interface {
	Create(ctx context.Context, image Image) error
	ListByBusiness(ctx context.Context, businessID string) ([]Image, error)
	ByID(ctx context.Context, businessID, imageID string) (Image, error)
}
