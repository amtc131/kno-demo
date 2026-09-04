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
	"time"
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

	// Enlaces publicados por el negocio. Vacíos mientras no los tenga:
	// el bot prefiere decir que no los tiene a inventarlos.
	BookingURL string
	MapsURL    string

	// Timezone es el nombre IANA de la zona del negocio ("America/Mexico_City").
	// Vacío mientras no se conozca: sin ella no se puede decir si está abierto
	// ahora, y suponer la del servidor daría una respuesta equivocada.
	Timezone string
}

// Service es un servicio del catálogo tal y como está hoy en el esquema.
// No lleva descripción porque esa columna todavía no existe.
type Service struct {
	ID         string
	Name       string
	PriceCents int
	Duration   string

	// DurationMinutes es la misma duración en minutos, que es lo que necesita
	// el motor de citas: "30 min" sirve para contestar, no para calcular.
	// Cero mientras la columna duration_minutes esté vacía; en ese caso booking
	// se niega a calcular disponibilidad en vez de suponer una duración.
	DurationMinutes int
}

/*
 * DayHours es el horario de un día.
 *
 * Weekday usa la numeración de `time.Weekday` (0 = domingo), la misma que
 * guarda la columna day_of_week: así no hay conversión entre la base y el
 * servicio. Las horas se guardan en minutos desde medianoche —enteros, sin
 * zona horaria— porque un horario publicado es "de 8 a 5" en la hora local del
 * negocio, no un instante. Con Closed en verdadero, ambos valen cero.
 */
type DayHours struct {
	Weekday       time.Weekday
	Closed        bool
	OpensMinutes  int
	ClosesMinutes int
}

// Repository es la fuente de negocios del bot. La implementación en memoria
// sirve para tests; la de PostgreSQL entra detrás de esta misma interfaz.
type Repository interface {
	ByPhoneNumberID(ctx context.Context, phoneNumberID string) (Business, error)
	// ByID resuelve el negocio por su identificador. Lo necesita todo lo que
	// arranca de un businessId ya conocido en vez de un phone_number_id.
	ByID(ctx context.Context, businessID string) (Business, error)
	ServicesByBusinessID(ctx context.Context, businessID string) ([]Service, error)
	HoursByBusinessID(ctx context.Context, businessID string) ([]DayHours, error)
}

// MemoryRepository indexa los negocios por el phone_number_id que los recibe.
type MemoryRepository struct {
	byPhoneNumberID map[string]Business
	byID            map[string]Business
	services        map[string][]Service
	hours           map[string][]DayHours
}

// NewMemoryRepository copia lo recibido: los datos son inmutables desde fuera.
func NewMemoryRepository(
	byPhoneNumberID map[string]Business,
	services map[string][]Service,
	hours map[string][]DayHours,
) *MemoryRepository {
	repo := &MemoryRepository{
		byPhoneNumberID: make(map[string]Business, len(byPhoneNumberID)),
		byID:            make(map[string]Business, len(byPhoneNumberID)),
		services:        make(map[string][]Service, len(services)),
		hours:           make(map[string][]DayHours, len(hours)),
	}
	for phoneNumberID, b := range byPhoneNumberID {
		repo.byPhoneNumberID[phoneNumberID] = b
		// El índice por id se deriva de los mismos negocios: no hay una segunda
		// fuente que pueda desincronizarse.
		repo.byID[b.ID] = b
	}
	for businessID, list := range services {
		repo.services[businessID] = append([]Service(nil), list...)
	}
	for businessID, list := range hours {
		repo.hours[businessID] = append([]DayHours(nil), list...)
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

func (r *MemoryRepository) ByID(_ context.Context, businessID string) (Business, error) {
	if businessID == "" {
		return Business{}, ErrEmptyBusinessID
	}

	b, ok := r.byID[businessID]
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

func (r *MemoryRepository) HoursByBusinessID(_ context.Context, businessID string) ([]DayHours, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}
	return append([]DayHours(nil), r.hours[businessID]...), nil
}
