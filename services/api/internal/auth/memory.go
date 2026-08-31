package auth

import (
	"context"
	"sync"
	"time"
)

// MemoryRepository guarda usuarios, membresías y sesiones en memoria. Existe
// para los tests: comprobar un 401 no debería necesitar una base de datos.
type MemoryRepository struct {
	mu          sync.RWMutex
	usersByID   map[string]User
	memberships map[string][]Membership
	sessions    map[string]Session
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		usersByID:   make(map[string]User),
		memberships: make(map[string][]Membership),
		sessions:    make(map[string]Session),
	}
}

func (r *MemoryRepository) CreateUser(_ context.Context, user User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.usersByID {
		if existing.Email == user.Email {
			return ErrUserExists
		}
	}
	r.usersByID[user.ID] = user
	return nil
}

func (r *MemoryRepository) UserByEmail(_ context.Context, email string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.usersByID {
		if user.Email == email {
			return user, nil
		}
	}
	return User{}, ErrNotFound
}

func (r *MemoryRepository) UserByID(_ context.Context, id string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.usersByID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func (r *MemoryRepository) CreateMembership(_ context.Context, businessID, userID, role string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.memberships[userID] = append(r.memberships[userID], Membership{
		BusinessID:   businessID,
		BusinessSlug: businessID,
		BusinessName: businessID,
		Role:         role,
	})
	return nil
}

func (r *MemoryRepository) MembershipsByUser(_ context.Context, userID string) ([]Membership, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stored := r.memberships[userID]
	// Nunca nil: un usuario sin negocios devuelve lista vacía.
	out := make([]Membership, len(stored))
	copy(out, stored)
	return out, nil
}

func (r *MemoryRepository) CreateSession(_ context.Context, session Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.sessions[session.ID] = session
	return nil
}

func (r *MemoryRepository) SessionByID(_ context.Context, id string) (Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, ok := r.sessions[id]
	if !ok {
		return Session{}, ErrNotFound
	}
	return session, nil
}

func (r *MemoryRepository) DeleteSession(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.sessions, id)
	return nil
}

func (r *MemoryRepository) DeleteExpiredSessions(_ context.Context, before time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, session := range r.sessions {
		if !before.Before(session.ExpiresAt) {
			delete(r.sessions, id)
		}
	}
	return nil
}

func (r *MemoryRepository) DeleteSessionsByUser(_ context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, session := range r.sessions {
		if session.UserID == userID {
			delete(r.sessions, id)
		}
	}
	return nil
}

// SetActive facilita los tests de cuenta desactivada.
func (r *MemoryRepository) SetActive(userID string, active bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if user, ok := r.usersByID[userID]; ok {
		user.Active = active
		r.usersByID[userID] = user
	}
}

var _ Repository = (*MemoryRepository)(nil)
