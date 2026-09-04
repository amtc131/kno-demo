package booking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Service es el motor de citas: toda la lógica de negocio de Booking V1.
 *
 * No conoce HTTP ni WhatsApp. El día que exista la conversación de reserva,
 * será un handler el que traduzca mensajes a estas tres llamadas; la regla de
 * qué hueco es válido seguirá viviendo aquí.
 *
 * Supuestos de V1, deliberados y documentados: un solo recurso por negocio
 * (dos citas confirmadas nunca pueden solaparse), sin descansos, sin festivos
 * y sin margen entre citas. Los tres primeros entran ampliando el horario que
 * ya lee businesses; el cuarto, sumando minutos al calcular el paso.
 */
type Service struct {
	businesses   business.Repository
	appointments Repository

	// now se inyecta para poder probar "no ofrecer huecos ya pasados" sin
	// depender del reloj real. Mismo patrón que auth.Service.
	now func() time.Time
}

func NewService(businesses business.Repository, appointments Repository) *Service {
	return &Service{businesses: businesses, appointments: appointments, now: time.Now}
}

// NewAppointment son los datos que entran a CreateAppointment.
//
// No lleva EndsAt a propósito: el fin sale de la duración real del servicio y
// no de lo que diga el cliente. Tampoco lleva Status: una cita nace confirmada.
type NewAppointment struct {
	BusinessID    string
	ServiceID     string
	CustomerName  string
	CustomerPhone string
	StartsAt      time.Time
	Notes         string
}

/*
 * GetAvailableSlots devuelve los huecos libres de un servicio en un día.
 *
 * `date` se lee por su año/mes/día en la zona del negocio: quien pregunta por
 * el 12 de marzo pregunta por el 12 de marzo allí, no en la zona del servidor.
 *
 * Un día cerrado devuelve una lista vacía y ningún error: que el negocio no
 * abra el domingo no es un fallo.
 */
func (s *Service) GetAvailableSlots(ctx context.Context, businessID, serviceID string, date time.Time) ([]Slot, error) {
	day, err := s.resolveDay(ctx, businessID, serviceID, date)
	if err != nil {
		if errors.Is(err, ErrBusinessClosed) {
			return nil, nil
		}
		return nil, err
	}

	busy, err := s.appointments.ListInRange(ctx, businessID, day.opensAt, day.closesAt)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var slots []Slot

	/*
	 * El paso es la propia duración del servicio: las citas se encadenan una
	 * detrás de otra. Es lo más simple que cumple V1 y no inventa una
	 * granularidad que el negocio no ha pedido. Un margen entre citas o una
	 * rejilla fija (cada 15 min) se añaden aquí, cambiando el paso.
	 */
	step := day.duration
	for start := day.opensAt; !start.Add(day.duration).After(day.closesAt); start = start.Add(step) {
		end := start.Add(day.duration)

		// Un hueco que ya empezó no se puede reservar. Solo afecta al día en
		// curso; para fechas futuras la comparación nunca es cierta.
		if start.Before(now) {
			continue
		}
		if overlapsAny(busy, start, end) {
			continue
		}

		slots = append(slots, Slot{StartsAt: start, EndsAt: end})
	}

	return slots, nil
}

/*
 * CreateAppointment valida y reserva.
 *
 * El orden importa: primero lo que depende solo de los datos recibidos, después
 * lo que necesita el catálogo y el horario, y al final la escritura. La
 * comprobación de solape previa existe para poder devolver ErrSlotTaken con
 * sentido; quien garantiza que no haya dos citas a la vez es la restricción de
 * exclusión de PostgreSQL, no esta lectura.
 */
func (s *Service) CreateAppointment(ctx context.Context, req NewAppointment) (Appointment, error) {
	if req.CustomerName == "" || req.CustomerPhone == "" {
		return Appointment{}, ErrMissingCustomer
	}
	if req.StartsAt.IsZero() {
		return Appointment{}, ErrInvalidStart
	}

	day, err := s.resolveDay(ctx, req.BusinessID, req.ServiceID, req.StartsAt)
	if err != nil {
		return Appointment{}, err
	}

	// La hora de inicio se sitúa en la zona del negocio antes de compararla con
	// el horario: el mismo instante, leído donde se aplica la regla.
	start := req.StartsAt.In(day.location)
	end := start.Add(day.duration)

	now := s.now()
	if start.Before(now) {
		return Appointment{}, ErrInvalidStart
	}
	if start.Before(day.opensAt) || end.After(day.closesAt) {
		return Appointment{}, ErrOutsideBusinessHours
	}

	busy, err := s.appointments.ListInRange(ctx, req.BusinessID, start, end)
	if err != nil {
		return Appointment{}, err
	}
	if overlapsAny(busy, start, end) {
		return Appointment{}, ErrSlotTaken
	}

	id, err := newAppointmentID()
	if err != nil {
		return Appointment{}, err
	}

	appointment := Appointment{
		ID:            id,
		BusinessID:    req.BusinessID,
		ServiceID:     req.ServiceID,
		CustomerName:  req.CustomerName,
		CustomerPhone: req.CustomerPhone,
		StartsAt:      start,
		EndsAt:        end,
		Status:        StatusConfirmed,
		Notes:         req.Notes,
		CreatedAt:     now.UTC(),
		UpdatedAt:     now.UTC(),
	}

	// Aquí es donde la carrera se resuelve de verdad: si otra reserva entró
	// entre el ListInRange de arriba y este INSERT, la base la rechaza.
	if err := s.appointments.Create(ctx, appointment); err != nil {
		return Appointment{}, err
	}

	return appointment, nil
}

// CancelAppointment marca la cita como cancelada. El businessID no es
// decorativo: sin él, un id de cita bastaría para cancelar la de otro negocio.
func (s *Service) CancelAppointment(ctx context.Context, businessID, appointmentID string) error {
	if businessID == "" {
		return ErrEmptyBusinessID
	}
	if appointmentID == "" {
		return ErrNotFound
	}
	return s.appointments.Cancel(ctx, businessID, appointmentID, s.now().UTC())
}

// GetAppointment devuelve una cita del negocio indicado.
func (s *Service) GetAppointment(ctx context.Context, businessID, appointmentID string) (Appointment, error) {
	if businessID == "" {
		return Appointment{}, ErrEmptyBusinessID
	}
	return s.appointments.ByID(ctx, businessID, appointmentID)
}

/*
 * resolvedDay es todo lo que hace falta saber de un día concreto para poder
 * ofrecer o aceptar una cita: dónde vive el negocio, entre qué instantes abre
 * y cuánto dura el servicio.
 */
type resolvedDay struct {
	location *time.Location
	opensAt  time.Time
	closesAt time.Time
	duration time.Duration
}

/*
 * resolveDay reúne negocio, servicio y horario, que es lo que comparten
 * GetAvailableSlots y CreateAppointment.
 *
 * Devuelve ErrBusinessClosed cuando el negocio no abre ese día: quien ofrece
 * huecos lo traduce a lista vacía, quien intenta reservar lo trata como error.
 */
func (s *Service) resolveDay(ctx context.Context, businessID, serviceID string, date time.Time) (resolvedDay, error) {
	if businessID == "" {
		return resolvedDay{}, ErrEmptyBusinessID
	}
	if serviceID == "" {
		return resolvedDay{}, ErrUnknownService
	}
	if date.IsZero() {
		return resolvedDay{}, ErrInvalidStart
	}

	biz, err := s.businesses.ByID(ctx, businessID)
	if err != nil {
		return resolvedDay{}, err
	}
	if biz.Timezone == "" {
		return resolvedDay{}, ErrNoTimezone
	}
	loc, err := time.LoadLocation(biz.Timezone)
	if err != nil {
		return resolvedDay{}, fmt.Errorf("%w: %s", ErrNoTimezone, biz.Timezone)
	}

	duration, err := s.serviceDuration(ctx, businessID, serviceID)
	if err != nil {
		return resolvedDay{}, err
	}

	week, err := s.businesses.HoursByBusinessID(ctx, businessID)
	if err != nil {
		return resolvedDay{}, err
	}

	local := date.In(loc)
	hours, ok := dayHours(week, local.Weekday())
	// Sin fila para ese día no se inventa un horario: el negocio no lo tiene
	// publicado, así que no se puede reservar.
	if !ok || hours.Closed {
		return resolvedDay{}, ErrBusinessClosed
	}

	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	return resolvedDay{
		location: loc,
		opensAt:  midnight.Add(time.Duration(hours.OpensMinutes) * time.Minute),
		closesAt: midnight.Add(time.Duration(hours.ClosesMinutes) * time.Minute),
		duration: duration,
	}, nil
}

// serviceDuration busca el servicio en el catálogo del negocio. Que un servicio
// de otro negocio no aparezca aquí es el aislamiento haciendo su trabajo: el
// catálogo se lee siempre acotado por business_id.
func (s *Service) serviceDuration(ctx context.Context, businessID, serviceID string) (time.Duration, error) {
	catalog, err := s.businesses.ServicesByBusinessID(ctx, businessID)
	if err != nil {
		return 0, err
	}

	for _, svc := range catalog {
		if svc.ID != serviceID {
			continue
		}
		if svc.DurationMinutes <= 0 {
			return 0, ErrServiceWithoutDuration
		}
		return time.Duration(svc.DurationMinutes) * time.Minute, nil
	}

	return 0, ErrUnknownService
}

// dayHours busca el día dentro de la semana recibida. Equivale a hoursForDay de
// whatsapp/schedule.go, que no es exportable desde aquí.
func dayHours(week []business.DayHours, day time.Weekday) (business.DayHours, bool) {
	for _, d := range week {
		if d.Weekday == day {
			return d, true
		}
	}
	return business.DayHours{}, false
}

// overlapsAny aplica la regla de solape solo a las citas vivas: una cancelada
// no ocupa nada, igual que en el índice parcial de la base.
func overlapsAny(list []Appointment, start, end time.Time) bool {
	for _, a := range list {
		if a.Status != StatusConfirmed {
			continue
		}
		if a.Overlaps(start, end) {
			return true
		}
	}
	return false
}

// newAppointmentID sigue el formato del resto del repo: prefijo y hexadecimal
// aleatorio (ver auth.newID y newGalleryItemID).
func newAppointmentID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("booking: no se pudo generar el id de la cita: %w", err)
	}
	return "apt-" + hex.EncodeToString(b[:]), nil
}
