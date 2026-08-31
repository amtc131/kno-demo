// Package auth resuelve quién es el usuario y qué negocios administra.
//
// Es el cimiento de la autorización multi-tenant: una vez identificado el
// usuario, sus `Membership` dicen sobre qué `business_id` puede actuar. Los
// endpoints públicos (negocio, galería, imágenes) no pasan por aquí.
package auth

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Roles admitidos. El CHECK del esquema lleva la misma lista.
const RoleOwner = "owner"

var (
	// ErrInvalidCredentials cubre email desconocido, contraseña incorrecta y
	// cuenta desactivada. Es deliberadamente el mismo error para los tres: si
	// se distinguieran, el login serviría para averiguar qué emails existen.
	ErrInvalidCredentials = errors.New("auth: credenciales inválidas")
	// ErrInvalidSession: la cookie no corresponde a ninguna sesión viva.
	ErrInvalidSession = errors.New("auth: sesión inválida o expirada")
	// ErrUserExists: ya hay una cuenta con ese email.
	ErrUserExists = errors.New("auth: el email ya está registrado")
	// ErrUnknownBusiness: no se puede dar de alta una membresía sin negocio.
	ErrUnknownBusiness = errors.New("auth: el negocio no existe")
	// ErrNotFound: usuario inexistente (uso interno, nunca sale al cliente).
	ErrNotFound = errors.New("auth: no encontrado")
)

// User es una cuenta. `PasswordHash` no sale nunca de este paquete hacia una
// respuesta: los handlers construyen su propio DTO.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Membership es el vínculo usuario ↔ negocio, con los datos del negocio que
// necesita `/me` para no obligar a una segunda consulta.
type Membership struct {
	BusinessID   string
	BusinessSlug string
	BusinessName string
	Role         string
}

// Session es una sesión viva. `ID` es el SHA-256 del token de la cookie.
type Session struct {
	ID     string
	UserID string
	// CSRFToken es el valor bueno contra el que se compara la cabecera
	// X-CSRF-Token en las operaciones que modifican estado.
	CSRFToken string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// NormalizeEmail deja el email en la forma en que se guarda y se compara.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Repository es el acceso a usuarios, membresías y sesiones.
type Repository interface {
	CreateUser(ctx context.Context, user User) error
	UserByEmail(ctx context.Context, email string) (User, error)
	UserByID(ctx context.Context, id string) (User, error)

	CreateMembership(ctx context.Context, businessID, userID, role string) error
	// MembershipsByUser devuelve solo los negocios de ese usuario. Es la
	// frontera del aislamiento: nadie ve membresías ajenas.
	MembershipsByUser(ctx context.Context, userID string) ([]Membership, error)

	CreateSession(ctx context.Context, session Session) error
	SessionByID(ctx context.Context, id string) (Session, error)
	DeleteSession(ctx context.Context, id string) error
	// DeleteSessionsByUser cierra todas las sesiones de un usuario.
	DeleteSessionsByUser(ctx context.Context, userID string) error
	// DeleteExpiredSessions retira las sesiones vencidas. Se invoca de forma
	// oportunista al iniciar sesión; no hay proceso en segundo plano.
	DeleteExpiredSessions(ctx context.Context, before time.Time) error
}
