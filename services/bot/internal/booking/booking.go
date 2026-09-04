/*
 * Package booking es el motor de citas de KNO.
 *
 * Una Appointment es una cita genérica de un negocio: no sabe que existe
 * WhatsApp ni Setmore. Quien la crea puede ser el bot, el panel o un script;
 * la lógica de negocio vive en Service y no se reparte entre handlers.
 *
 * Igual que el resto del bot, el aislamiento multi-tenant es la primera regla:
 * ninguna operación del Repository se puede escribir sin business_id, y con un
 * appointmentID suelto no se llega a la cita de otro negocio.
 */
package booking

import (
	"context"
	"errors"
	"time"
)

// Status son los estados de Booking V1. Coinciden uno a uno con el CHECK de la
// migración 000005: si aquí aparece uno nuevo, la base lo rechaza hasta que se
// añada allí.
type Status string

const (
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
)

var (
	// ErrNotFound: la cita no existe en ese negocio. Es también lo que recibe
	// quien pide una cita ajena con el id correcto: desde fuera, no existe.
	ErrNotFound = errors.New("booking: cita no encontrada")

	// ErrEmptyBusinessID protege la frontera tenant, igual que en business.
	ErrEmptyBusinessID = errors.New("booking: businessId obligatorio")

	// ErrSlotTaken lo devuelve el repositorio cuando el hueco ya está ocupado.
	// En PostgreSQL sale de la restricción de exclusión, no de una lectura
	// previa: es la respuesta correcta también cuando dos reservas llegan a la
	// vez.
	ErrSlotTaken = errors.New("booking: el horario ya está reservado")

	// ErrUnknownService: el servicio no pertenece a ese negocio (o no existe).
	// Un servicio de otro negocio cae aquí, no en un error distinto: el motor
	// no confirma ni desmiente que exista en otro sitio.
	ErrUnknownService = errors.New("booking: el servicio no pertenece al negocio")

	// ErrServiceWithoutDuration: el servicio no tiene duration_minutes. No se
	// supone una duración; se dice que falta el dato.
	ErrServiceWithoutDuration = errors.New("booking: el servicio no tiene duración configurada")

	// ErrNoTimezone: sin zona horaria del negocio no se puede situar un horario
	// publicado en el tiempo real. Mismo criterio que schedule.go.
	ErrNoTimezone = errors.New("booking: el negocio no tiene zona horaria")

	// ErrBusinessClosed: ese día el negocio no abre.
	ErrBusinessClosed = errors.New("booking: el negocio no abre ese día")

	// ErrOutsideBusinessHours: la cita empieza antes de abrir o terminaría
	// después de cerrar.
	ErrOutsideBusinessHours = errors.New("booking: la cita cae fuera del horario del negocio")

	// ErrInvalidStart: sin hora de inicio, o en el pasado.
	ErrInvalidStart = errors.New("booking: hora de inicio inválida")

	// ErrMissingCustomer: una cita sin nombre ni teléfono no sirve para nada.
	ErrMissingCustomer = errors.New("booking: faltan nombre y teléfono del cliente")
)

/*
 * Appointment es una cita.
 *
 * EndsAt no se recibe nunca de fuera: lo calcula Service a partir de la
 * duración real del servicio. Guardarlo, en vez de derivarlo al leer, es lo que
 * permite que la restricción de exclusión de PostgreSQL compare rangos.
 */
type Appointment struct {
	ID         string
	BusinessID string
	ServiceID  string

	// Datos con los que se reservó. Se guardan en la cita y no solo en la ficha
	// del cliente: si el cliente cambia de número, la cita pasada debe seguir
	// diciendo con cuál se hizo.
	CustomerName  string
	CustomerPhone string

	StartsAt time.Time
	EndsAt   time.Time

	Status Status
	Notes  string

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Overlaps aplica la misma regla que la restricción de la base: rangos
// semiabiertos [inicio, fin). Una cita que acaba a las 11:00 y otra que empieza
// a las 11:00 no se solapan.
func (a Appointment) Overlaps(start, end time.Time) bool {
	return a.StartsAt.Before(end) && start.Before(a.EndsAt)
}

// Slot es un hueco libre. Lleva el fin calculado para que quien lo muestre no
// tenga que repetir la aritmética de la duración.
type Slot struct {
	StartsAt time.Time
	EndsAt   time.Time
}

/*
 * Repository es el almacén de citas.
 *
 * Todas las operaciones llevan businessID por delante, incluidas las que ya
 * reciben un appointmentID: es lo que impide leer o cancelar la cita de otro
 * negocio conociendo solo su id.
 */
type Repository interface {
	// Create inserta una cita. Devuelve ErrSlotTaken si se solapa con otra
	// confirmada del mismo negocio.
	Create(ctx context.Context, appointment Appointment) error

	// ByID devuelve una cita del negocio indicado.
	ByID(ctx context.Context, businessID, appointmentID string) (Appointment, error)

	/*
	 * ListInRange devuelve las citas del negocio que se solapan con [from, to),
	 * en cualquier estado.
	 *
	 * El criterio es de solape, no de inicio dentro del rango: así una cita que
	 * empezó antes de la ventana pero sigue viva dentro de ella también aparece,
	 * que es justo lo que la disponibilidad necesita para no ofrecer un hueco
	 * ocupado. Filtrar por estado es de quien llama.
	 */
	ListInRange(ctx context.Context, businessID string, from, to time.Time) ([]Appointment, error)

	// Cancel marca la cita como cancelled. No borra: el historial del negocio
	// incluye lo que se canceló. Es idempotente sobre una cita ya cancelada.
	Cancel(ctx context.Context, businessID, appointmentID string, at time.Time) error
}
