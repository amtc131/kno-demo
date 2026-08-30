package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// LocalStorage guarda los archivos en disco, bajo un directorio por negocio:
//
//	{root}/{businessId}/{imageId}/{name}
//
// Es la implementación de desarrollo. El aislamiento entre negocios es
// estructural: la ruta se compone siempre a partir del businessId validado.
type LocalStorage struct {
	root string
	// baseURL antepone el host cuando el servicio se sirve detrás de otro
	// dominio. Vacío deja las URLs relativas, que es lo habitual en desarrollo.
	baseURL string
}

func NewLocalStorage(root, baseURL string) *LocalStorage {
	return &LocalStorage{root: root, baseURL: baseURL}
}

// path compone la ruta en disco solo si la referencia es válida.
func (s *LocalStorage) path(ref ObjectRef) (string, error) {
	if err := ref.Validate(); err != nil {
		return "", err
	}
	return filepath.Join(s.root, ref.BusinessID, ref.ImageID, ref.Name), nil
}

func (s *LocalStorage) Save(_ context.Context, ref ObjectRef, data []byte) error {
	target, err := s.path(ref)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("storage: no se pudo crear el directorio: %w", err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("storage: no se pudo escribir el archivo: %w", err)
	}
	return nil
}

func (s *LocalStorage) Open(_ context.Context, ref ObjectRef) (io.ReadCloser, error) {
	target, err := s.path(ref)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(target)
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("storage: no se pudo abrir el archivo: %w", err)
	}
	return file, nil
}

func (s *LocalStorage) RemoveAll(_ context.Context, businessID, imageID string) error {
	// Se valida antes de borrar nada: un segmento sin comprobar aquí sería un
	// `rm -rf` con entrada del usuario.
	if !ValidSegment(businessID) || !ValidSegment(imageID) {
		return fmt.Errorf("%w: businessId=%q imageId=%q", ErrInvalidRef, businessID, imageID)
	}

	if err := os.RemoveAll(filepath.Join(s.root, businessID, imageID)); err != nil {
		return fmt.Errorf("storage: no se pudo borrar el directorio: %w", err)
	}
	return nil
}

func (s *LocalStorage) Key(ref ObjectRef) string {
	return fmt.Sprintf("%s/%s/%s", ref.BusinessID, ref.ImageID, ref.Name)
}

func (s *LocalStorage) URL(ref ObjectRef) string {
	return s.baseURL + "/api/v1/images/" + s.Key(ref)
}
