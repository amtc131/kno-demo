// Package storage guarda los archivos de un negocio.
//
// La interfaz es lo importante: hoy la implementa LocalStorage sobre disco y
// mañana la implementará S3/R2. Los handlers dependen de `Storage`, así que
// cambiar de backend no los toca.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// ErrNotFound lo devuelve Open cuando el objeto no existe.
var ErrNotFound = errors.New("storage: objeto no encontrado")

// ErrInvalidRef indica un identificador que no puede usarse en una ruta.
var ErrInvalidRef = errors.New("storage: referencia inválida")

/*
 * Solo minúsculas, dígitos y guiones. Es deliberadamente estricto: cualquier
 * cosa que pudiera salirse del directorio del negocio ("..", "/", "\", rutas
 * absolutas, bytes nulos) simplemente no pasa el filtro. La defensa contra path
 * traversal es esta lista blanca, no una lista de patrones prohibidos.
 */
var segmentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// ValidSegment dice si un valor puede usarse como segmento de ruta. Lo usa el
// handler para rechazar el businessId antes de tocar el disco.
func ValidSegment(value string) bool {
	return segmentPattern.MatchString(value) && !strings.Contains(value, "..")
}

// ObjectRef identifica un archivo dentro del espacio de un negocio.
type ObjectRef struct {
	BusinessID string
	ImageID    string
	Name       string
}

// Validate comprueba que los tres segmentos sean seguros para componer rutas.
func (r ObjectRef) Validate() error {
	for label, value := range map[string]string{
		"businessId": r.BusinessID,
		"imageId":    r.ImageID,
		"name":       r.Name,
	} {
		if !segmentPattern.MatchString(value) || strings.Contains(value, "..") {
			return fmt.Errorf("%w: %s=%q", ErrInvalidRef, label, value)
		}
	}
	return nil
}

// Storage es el contrato de almacenamiento de archivos.
type Storage interface {
	Save(ctx context.Context, ref ObjectRef, data []byte) error
	Open(ctx context.Context, ref ObjectRef) (io.ReadCloser, error)
	// RemoveAll borra todos los archivos de una imagen. Se usa para deshacer
	// una subida cuya metadata no llegó a persistirse; no hay endpoint que lo
	// exponga.
	RemoveAll(ctx context.Context, businessID, imageID string) error
	// Key es la ruta relativa del objeto dentro del almacenamiento. Es lo que
	// se persiste: no depende del dominio ni del entorno.
	Key(ref ObjectRef) string
	// URL es la dirección con la que un cliente pide el archivo. Se compone a
	// partir de Key, así que cambia con el entorno sin tocar los datos.
	URL(ref ObjectRef) string
}
