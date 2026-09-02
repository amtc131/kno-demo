package gallery

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryRepository guarda la galería en memoria. Existe para los tests del
// handler, que no deberían necesitar una base de datos para comprobar códigos
// de estado y orden.
type MemoryRepository struct {
	mu         sync.RWMutex
	byBusiness map[string][]Item
	// KnownImages imita la clave foránea compuesta: la clave es
	// "businessID/imageID". Vacío desactiva la comprobación.
	KnownImages map[string]bool
	// FailList simula un fallo de la base de datos al listar.
	FailList error
	// FailCreate simula un fallo al insertar: es el caso interesante de la
	// subida, donde la imagen ya está guardada al otro lado.
	FailCreate error
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byBusiness: make(map[string][]Item)}
}

func (r *MemoryRepository) Create(_ context.Context, item Item) error {
	if r.FailCreate != nil {
		return r.FailCreate
	}
	if len(r.KnownImages) > 0 && !r.KnownImages[item.BusinessID+"/"+item.ImageID] {
		return ErrUnknownImage
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = now
	}

	/*
	 * Imita el JOIN con images: en PostgreSQL las rutas y dimensiones no las
	 * escribe quien crea el elemento, sino que salen de la fila de la imagen.
	 * Aquí se derivan del mismo diseño fijo del almacenamiento para que el
	 * handler reciba lo mismo con uno u otro repositorio.
	 */
	if item.ImagePath == "" {
		item.ImagePath = item.BusinessID + "/" + item.ImageID + "/image.webp"
		item.ThumbnailPath = item.BusinessID + "/" + item.ImageID + "/thumbnail.webp"
		item.Width, item.Height = 800, 600
	}

	r.byBusiness[item.BusinessID] = append(r.byBusiness[item.BusinessID], item)
	return nil
}

func (r *MemoryRepository) ListPublishedByBusiness(ctx context.Context, businessID string) ([]Item, error) {
	all, err := r.ListByBusiness(ctx, businessID)
	if err != nil {
		return nil, err
	}

	published := make([]Item, 0, len(all))
	for _, item := range all {
		if item.Published {
			published = append(published, item)
		}
	}
	return published, nil
}

func (r *MemoryRepository) ListByBusiness(_ context.Context, businessID string) ([]Item, error) {
	if r.FailList != nil {
		return nil, r.FailList
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	stored := r.byBusiness[businessID]
	items := make([]Item, len(stored))
	copy(items, stored)

	// Mismo criterio que el SQL: posición y, a igualdad, lo más reciente antes.
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Position != items[j].Position {
			return items[i].Position < items[j].Position
		}
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		}
		return items[i].GalleryItemID < items[j].GalleryItemID
	})
	return items, nil
}

func (r *MemoryRepository) ByID(_ context.Context, businessID, galleryItemID string) (Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, item := range r.byBusiness[businessID] {
		if item.GalleryItemID == galleryItemID {
			return item, nil
		}
	}
	return Item{}, ErrNotFound
}

var _ Repository = (*MemoryRepository)(nil)

func (r *MemoryRepository) Update(
	_ context.Context,
	businessID, galleryItemID string,
	changes Changes,
) (Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Siempre dentro del negocio indicado: nunca se busca solo por id.
	for i, item := range r.byBusiness[businessID] {
		if item.GalleryItemID != galleryItemID {
			continue
		}

		if changes.Title != nil {
			item.Title = *changes.Title
		}
		if changes.AltText != nil {
			item.AltText = *changes.AltText
		}
		if changes.Position != nil {
			item.Position = *changes.Position
		}
		if changes.Published != nil {
			item.Published = *changes.Published
		}
		item.UpdatedAt = time.Now().UTC()

		r.byBusiness[businessID][i] = item
		return item, nil
	}
	return Item{}, ErrNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, businessID, galleryItemID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, item := range r.byBusiness[businessID] {
		if item.GalleryItemID == galleryItemID {
			r.byBusiness[businessID] = append(
				r.byBusiness[businessID][:i], r.byBusiness[businessID][i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
