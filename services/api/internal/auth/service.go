package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

/*
 * dummyHash existe para que un email desconocido cueste lo mismo que uno
 * conocido. Sin esto, el login respondería antes cuando la cuenta no existe y
 * eso bastaría para enumerar usuarios midiendo tiempos.
 */
var dummyHash = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")

// Service concentra la lógica de sesión. No conoce HTTP: eso es del handler.
type Service struct {
	repo Repository
	ttl  time.Duration
	cost int
	// now se inyecta para poder probar la expiración sin esperar.
	now func() time.Time
}

func NewService(repo Repository, ttl time.Duration, cost int) *Service {
	return &Service{repo: repo, ttl: ttl, cost: cost, now: time.Now}
}

// Credentials son los dos secretos que se emiten al abrir sesión: el de la
// cookie HttpOnly y el que el cliente repetirá en X-CSRF-Token.
type Credentials struct {
	SessionToken string
	CSRFToken    string
}

// Login valida las credenciales y abre una sesión. El token de sesión no se
// guarda en ninguna parte: en la base solo queda su SHA-256.
func (s *Service) Login(ctx context.Context, email, password string) (Credentials, User, error) {
	user, err := s.repo.UserByEmail(ctx, NormalizeEmail(email))

	if errors.Is(err, ErrNotFound) {
		// Se compara igualmente contra un hash de relleno para no acortar el
		// tiempo de respuesta cuando la cuenta no existe.
		_ = VerifyPassword(string(dummyHash), password)
		return Credentials{}, User{}, ErrInvalidCredentials
	}
	if err != nil {
		return Credentials{}, User{}, err
	}

	if err := VerifyPassword(user.PasswordHash, password); err != nil {
		return Credentials{}, User{}, ErrInvalidCredentials
	}

	// La cuenta desactivada se comprueba después del hash, y devuelve el mismo
	// error: el cliente no debe poder distinguir los tres casos.
	if !user.Active {
		return Credentials{}, User{}, ErrInvalidCredentials
	}

	token, err := newToken()
	if err != nil {
		return Credentials{}, User{}, err
	}
	csrfToken, err := newToken()
	if err != nil {
		return Credentials{}, User{}, err
	}

	now := s.now().UTC()
	session := Session{
		ID:        hashToken(token),
		UserID:    user.ID,
		CSRFToken: csrfToken,
		CreatedAt: now,
		ExpiresAt: now.Add(s.ttl),
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return Credentials{}, User{}, err
	}

	/*
	 * Limpieza oportunista de sesiones vencidas. Un login es poco frecuente y
	 * la consulta va por el índice de expires_at, así que sale prácticamente
	 * gratis y evita montar un worker solo para esto. Si falla, no se aborta el
	 * login: es mantenimiento, no parte de la operación.
	 */
	_ = s.repo.DeleteExpiredSessions(ctx, now)

	return Credentials{SessionToken: token, CSRFToken: csrfToken}, user, nil
}

// Authenticate resuelve usuario y sesión a partir del token de la cookie. La
// sesión hace falta para comprobar el token CSRF.
func (s *Service) Authenticate(ctx context.Context, token string) (User, Session, error) {
	if token == "" {
		return User{}, Session{}, ErrInvalidSession
	}

	session, err := s.repo.SessionByID(ctx, hashToken(token))
	if errors.Is(err, ErrNotFound) {
		return User{}, Session{}, ErrInvalidSession
	}
	if err != nil {
		return User{}, Session{}, err
	}

	if !s.now().UTC().Before(session.ExpiresAt) {
		// Caducada: se retira de paso para que la tabla no crezca sin límite.
		_ = s.repo.DeleteSession(ctx, session.ID)
		return User{}, Session{}, ErrInvalidSession
	}

	user, err := s.repo.UserByID(ctx, session.UserID)
	if errors.Is(err, ErrNotFound) {
		return User{}, Session{}, ErrInvalidSession
	}
	if err != nil {
		return User{}, Session{}, err
	}

	// Desactivar una cuenta invalida sus sesiones sin tener que borrarlas.
	if !user.Active {
		return User{}, Session{}, ErrInvalidSession
	}

	return user, session, nil
}

// Logout cierra la sesión del token. Es idempotente: cerrar una sesión que ya
// no existe no es un error.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, hashToken(token))
}

// Memberships devuelve los negocios que administra el usuario.
func (s *Service) Memberships(ctx context.Context, userID string) ([]Membership, error) {
	return s.repo.MembershipsByUser(ctx, userID)
}

// CanManage responde si el usuario puede actuar sobre ese negocio. Todavía no
// lo usa ningún endpoint —no hay escrituras administrativas— pero es la puerta
// por la que pasarán cuando existan.
func (s *Service) CanManage(ctx context.Context, userID, businessID string) (bool, error) {
	memberships, err := s.repo.MembershipsByUser(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, m := range memberships {
		if m.BusinessID == businessID {
			return true, nil
		}
	}
	return false, nil
}

// Register crea una cuenta. Solo lo usa el sembrador de desarrollo; no hay
// endpoint público de registro.
func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	hash, err := HashPassword(password, s.cost)
	if err != nil {
		return User{}, err
	}

	id, err := newID("usr")
	if err != nil {
		return User{}, err
	}

	now := s.now().UTC()
	user := User{
		ID:           id,
		Email:        NormalizeEmail(email),
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return User{}, err
	}
	return user, nil
}

// GrantOwnership da a un usuario el rol de dueño de un negocio.
func (s *Service) GrantOwnership(ctx context.Context, businessID, userID string) error {
	return s.repo.CreateMembership(ctx, businessID, userID, RoleOwner)
}

// newToken genera el secreto de sesión: 32 bytes aleatorios en base64url.
func newToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("auth: no se pudo generar el token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// hashToken es lo único que se guarda de un token.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newID(prefix string) (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("auth: no se pudo generar el id: %w", err)
	}
	return prefix + "-" + hex.EncodeToString(b[:]), nil
}
