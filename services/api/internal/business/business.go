// Package business resuelve negocios (tenants). Es la frontera de aislamiento:
// todo lo demás que se añada a la API debe pedir su negocio por aquí.
package business

import (
	"context"
	"errors"
)

// ErrNotFound lo devuelve cualquier Repository cuando el negocio no existe.
var ErrNotFound = errors.New("business: no encontrado")

// Business es la vista pública de un negocio. Deliberadamente más corta que la
// configuración completa que hoy vive en el frontend: la API expone lo que un
// cliente necesita, no el archivo entero.
type Business struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	LegalName string `json:"legalName"`
	Category  string `json:"category"`
	Phone     string `json:"phone"`
	WhatsApp  string `json:"whatsapp"`
	Active    bool   `json:"active"`
}

// Repository es la fuente de negocios. La implementación en memoria sirve para
// desarrollo y tests; la de PostgreSQL entra detrás de esta misma interfaz.
type Repository interface {
	BySlug(ctx context.Context, slug string) (Business, error)
	ByID(ctx context.Context, id string) (Business, error)
}

// MemoryRepository guarda los negocios en memoria, indexados por slug e id.
type MemoryRepository struct {
	bySlug map[string]Business
	byID   map[string]Business
}

// NewMemoryRepository indexa la lista recibida. Los negocios son inmutables
// desde fuera: se copian al construir.
func NewMemoryRepository(list []Business) *MemoryRepository {
	repo := &MemoryRepository{
		bySlug: make(map[string]Business, len(list)),
		byID:   make(map[string]Business, len(list)),
	}
	for _, b := range list {
		repo.bySlug[b.Slug] = b
		repo.byID[b.ID] = b
	}
	return repo
}

func (r *MemoryRepository) BySlug(_ context.Context, slug string) (Business, error) {
	b, ok := r.bySlug[slug]
	if !ok {
		return Business{}, ErrNotFound
	}
	return b, nil
}

func (r *MemoryRepository) ByID(_ context.Context, id string) (Business, error) {
	b, ok := r.byID[id]
	if !ok {
		return Business{}, ErrNotFound
	}
	return b, nil
}

// Seed son los negocios con los que arranca el servicio. Coinciden con los
// slugs que el frontend ya sirve, para que ambos lados hablen del mismo tenant.
func Seed() []Business {
	return []Business{
		{
			ID:        "yin-barber",
			Slug:      "yin-barber",
			Name:      "Yin Barber",
			LegalName: "Yin Barber Barbería y Peluquería",
			Category:  "Barbería y peluquería",
			Phone:     "52 55 0000 0000",
			WhatsApp:  "52 55 0000 0000",
			Active:    true,
		},
		{
			ID:        "salon-maria",
			Slug:      "salon-maria",
			Name:      "Salón María",
			LegalName: "Salón María — Estética y Belleza",
			Category:  "Salón de belleza",
			Phone:     "5215500000000",
			WhatsApp:  "5215500000000",
			Active:    true,
		},
	}
}
