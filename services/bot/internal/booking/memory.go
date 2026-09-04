package booking

import (
	"context"
	"sort"
	"sync"
	"time"
)

/*
 * MemoryRepository guarda las citas en memoria.
 *
 * Existe para que los tests de Service no necesiten PostgreSQL, igual que
 * gallery.MemoryRepository. Imita a propósito la restricción de exclusión de la
 * migración —rechaza el solape con una cita confirmada del mismo negocio— para
 * que la regla que se prueba aquí sea la misma que garantiza la base y no una
 * versión relajada.
 */
type MemoryRepository struct {
	mu          sync.RWMutex
	byBusiness  map[string][]Appointment
	FailCreate  error
	FailListing error
	// BeforeCreate se ejecuta dentro del candado de Create, justo antes de
	// comprobar el solape. Sirve para provocar la carrera en un test: la
	// reserva "que llega a la vez" se inserta desde aquí.
	BeforeCreate func()
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byBusiness: make(map[string][]Appointment)}
}

var _ Repository = (*MemoryRepository)(nil)

func (r *MemoryRepository) Create(_ context.Context, a Appointment) error {
	if a.BusinessID == "" {
		return ErrEmptyBusinessID
	}
	if r.FailCreate != nil {
		return r.FailCreate
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.BeforeCreate != nil {
		hook := r.BeforeCreate
		// Se desarma antes de llamar para que el hook pueda usar el repositorio
		// sin volver a entrar aquí.
		r.BeforeCreate = nil
		hook()
	}

	if a.Status == StatusConfirmed && r.overlapsLocked(a) {
		return ErrSlotTaken
	}

	r.byBusiness[a.BusinessID] = append(r.byBusiness[a.BusinessID], a)
	return nil
}

// overlapsLocked replica el índice parcial de la base: solo estorban las citas
// confirmadas del mismo negocio.
func (r *MemoryRepository) overlapsLocked(a Appointment) bool {
	for _, existing := range r.byBusiness[a.BusinessID] {
		if existing.Status != StatusConfirmed {
			continue
		}
		if existing.ID == a.ID {
			continue
		}
		if existing.Overlaps(a.StartsAt, a.EndsAt) {
			return true
		}
	}
	return false
}

func (r *MemoryRepository) ByID(_ context.Context, businessID, appointmentID string) (Appointment, error) {
	if businessID == "" {
		return Appointment{}, ErrEmptyBusinessID
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, a := range r.byBusiness[businessID] {
		if a.ID == appointmentID {
			return a, nil
		}
	}
	// La cita puede existir en otro negocio; desde aquí no existe.
	return Appointment{}, ErrNotFound
}

func (r *MemoryRepository) ListInRange(_ context.Context, businessID string, from, to time.Time) ([]Appointment, error) {
	if businessID == "" {
		return nil, ErrEmptyBusinessID
	}
	if r.FailListing != nil {
		return nil, r.FailListing
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []Appointment
	for _, a := range r.byBusiness[businessID] {
		if a.Overlaps(from, to) {
			list = append(list, a)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].StartsAt.Before(list[j].StartsAt) })
	return list, nil
}

func (r *MemoryRepository) Cancel(_ context.Context, businessID, appointmentID string, at time.Time) error {
	if businessID == "" {
		return ErrEmptyBusinessID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	list := r.byBusiness[businessID]
	for i := range list {
		if list[i].ID != appointmentID {
			continue
		}
		list[i].Status = StatusCancelled
		list[i].UpdatedAt = at
		return nil
	}
	return ErrNotFound
}
