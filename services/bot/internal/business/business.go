/*
 * Package business resuelve a qué negocio (tenant) pertenece un mensaje.
 *
 * Es la frontera de aislamiento del bot: el transporte de WhatsApp solo conoce
 * un phone_number_id, y todo lo que se lea después va acotado por el
 * businessId que sale de aquí. Mismo contrato que
 * services/api/internal/business, con las consultas que necesita el bot.
 */
package business

import (
	"context"
	"errors"
)

var (
	// ErrNotFound lo devuelve cualquier Repository cuando el negocio no existe.
	ErrNotFound = errors.New("business: no encontrado")

	// ErrEmptyBusinessID protege la frontera tenant: una lectura sin negocio
	// no debe poder escribirse, ni siquiera por descuido.
	ErrEmptyBusinessID = errors.New("business: businessId obligatorio")
)

// Business es lo mínimo que el bot necesita para saber a quién atiende.
// Deliberadamente más corto que el de la API: aquí no hace falta más.
type Business struct {
	ID   string
	Slug string
	Name string
}

// Service es un servicio del catálogo tal y como está hoy en el esquema.
// No lleva descripción porque esa columna todavía no existe.
type Service struct {
	ID         string
	Name       string
	PriceCents int
	Duration   string
}

// Repository es la fuente de negocios del bot. La implementación en memoria
// sirve para tests; la de PostgreSQL entra detrás de esta misma interfaz.
type Repository interface {
	ByPhoneNumberID(ctx context.Context, phoneNumberID string) (Business, error)
	ServicesByBusinessID(ctx context.Context, businessID string) ([]Service, error)
}

// MemoryRepository indexa los negocios por el phone_number_id que los recibe.
type MemoryRepository struct {
	byPhoneNumberID map[string]Business
	services        map[string][]Service
}

// NewMemoryRepository copia lo recibido: los datos son inmutables desde fuera.
func NewMemoryRepository(
	byPhoneNumberID map[string]Business,
	services map[string][]Service,
) *MemoryRepository {
	repo := &MemoryRepository{
		byPhoneNumberID: make(map[string]Business, len(byPhoneNumberID)),
		services:        make(map[string][]Service, len(services)),
	}
	for phoneNumberID, b := range byPhoneNumberID {
		repo.byPhoneNumberID[phoneNumberID] = b
	}
	for businessID, list := range services {
		repo.services[businessID] = append([]Service(nil), list...)
	}
	return repo
}

func (r *MemoryRepository) ByPhoneNumberID(_ context.Context, phoneNumberID string) (Business, error) {
	// Un número vacío no identifica a nadie: antes de caer en un negocio por
	// defecto, se prefiere no responder.
	if phoneNumberID == "" {
		return Business{}, ErrNotFound
	}

	b, ok := r.byPhoneNumberID[phoneNumberID]
	if !ok {
		return Business{}, ErrNotFound
	}
	return b, nil
}

func (r *MemoryRepository) ServicesByBusinessID(_ context.Context, businessID string) ([]Service, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}
	return append([]Service(nil), r.services[businessID]...), nil
}
