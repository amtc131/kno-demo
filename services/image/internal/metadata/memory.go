package metadata

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryRepository guarda la metadata en memoria. Existe para los tests del
// handler, que no deberían necesitar una base de datos para comprobar códigos
// de estado.
type MemoryRepository struct {
	mu sync.RWMutex
	// Indexado por negocio: el aislamiento es la propia estructura.
	byBusiness map[string][]Image
	// FailCreate simula un fallo de persistencia.
	FailCreate error
	// KnownBusinesses, si no está vacío, imita la clave foránea del esquema.
	KnownBusinesses map[string]bool
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byBusiness: make(map[string][]Image)}
}

func (r *MemoryRepository) Create(_ context.Context, image Image) error {
	if r.FailCreate != nil {
		return r.FailCreate
	}
	if len(r.KnownBusinesses) > 0 && !r.KnownBusinesses[image.BusinessID] {
		return ErrUnknownBusiness
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if image.CreatedAt.IsZero() {
		image.CreatedAt = time.Now().UTC()
	}
	r.byBusiness[image.BusinessID] = append(r.byBusiness[image.BusinessID], image)
	return nil
}

func (r *MemoryRepository) ListByBusiness(_ context.Context, businessID string) ([]Image, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stored := r.byBusiness[businessID]
	images := make([]Image, len(stored))
	copy(images, stored)

	sort.SliceStable(images, func(i, j int) bool {
		return images[i].CreatedAt.After(images[j].CreatedAt)
	})
	return images, nil
}

func (r *MemoryRepository) ByID(_ context.Context, businessID, imageID string) (Image, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, image := range r.byBusiness[businessID] {
		if image.ImageID == imageID {
			return image, nil
		}
	}
	return Image{}, ErrNotFound
}

var _ Repository = (*MemoryRepository)(nil)
