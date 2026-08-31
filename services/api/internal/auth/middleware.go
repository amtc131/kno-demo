package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/amtc131/kno-demo/services/api/internal/httpx"
)

// Las claves son privadas para que nadie pueda escribir la identidad desde
// fuera de este paquete: si estuvieran bajo una clave pública, cualquier
// middleware podría inventarse un usuario autenticado.
type userContextKey struct{}
type sessionContextKey struct{}

// UserFrom devuelve el usuario autenticado de la petición.
func UserFrom(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userContextKey{}).(User)
	return user, ok
}

// SessionFrom devuelve la sesión activa. La usa la comprobación CSRF.
func SessionFrom(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(Session)
	return session, ok
}

// WithIdentity deja usuario y sesión en el contexto. Exportada para que otros
// paquetes puedan simular una petición autenticada en sus tests.
func WithIdentity(ctx context.Context, user User, session Session) context.Context {
	ctx = context.WithValue(ctx, userContextKey{}, user)
	return context.WithValue(ctx, sessionContextKey{}, session)
}

// RequireAuth exige sesión válida. Los endpoints públicos (negocio, galería,
// imágenes) no se envuelven con esto y siguen abiertos.
//
// Para una escritura, se compone con RequireCSRF:
//
//	service.RequireAuth(logger, auth.RequireCSRF(handler))
//
// y, cuando existan escrituras por negocio, con `Service.CanManage`.
func (s *Service) RequireAuth(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil {
			unauthorized(w)
			return
		}

		user, session, err := s.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, ErrInvalidSession) {
			unauthorized(w)
			return
		}
		if err != nil {
			// Fallo de infraestructura, no de credenciales. Nunca se registra
			// el token ni el email.
			logger.Error("no se pudo verificar la sesión", slog.String("error", err.Error()))
			httpx.Error(w, http.StatusInternalServerError, "internal_error",
				"no se pudo verificar la sesión")
			return
		}

		next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), user, session)))
	})
}

func unauthorized(w http.ResponseWriter) {
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", "necesitas iniciar sesión")
}
