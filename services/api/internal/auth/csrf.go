package auth

import (
	"crypto/subtle"
	"net/http"

	"github.com/amtc131/kno-demo/services/api/internal/httpx"
)

// CSRFCookieName es la cookie que el frontend SÍ puede leer, para repetir su
// valor en la cabecera.
const CSRFCookieName = "kno_csrf"

// CSRFHeaderName es donde el cliente devuelve el token.
const CSRFHeaderName = "X-CSRF-Token"

/*
 * CSRF por doble envío atado a la sesión.
 *
 * Al iniciar sesión se emiten dos cookies: la de sesión (HttpOnly, ilegible
 * desde JavaScript) y la del token CSRF (legible). El cliente lee la segunda y
 * la repite en X-CSRF-Token; el servidor compara esa cabecera con el token que
 * guardó junto a la sesión.
 *
 * Un sitio ajeno puede provocar que el navegador envíe la cookie de sesión, pero
 * no puede leer la cookie CSRF (le bloquea el mismo-origen) ni añadir cabeceras
 * personalizadas a una petición entre sitios sin pasar antes por un preflight
 * que CORS rechazará. Atarlo a la sesión —en vez del doble envío simple— añade
 * que tampoco baste con lograr fijar una cookie en el dominio: habría que
 * acertar además el valor guardado en la base.
 *
 * SameSite=Lax sigue puesto en la cookie de sesión, pero como capa adicional,
 * no como única defensa.
 */

// RequireCSRF protege las operaciones que modifican estado. Debe envolverse por
// dentro de RequireAuth: necesita la sesión que aquel deja en el contexto.
//
// GET, HEAD y OPTIONS pasan sin comprobación: no cambian nada.
func RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		session, ok := SessionFrom(r.Context())
		if !ok || session.CSRFToken == "" {
			forbidden(w)
			return
		}

		sent := r.Header.Get(CSRFHeaderName)
		// Comparación en tiempo constante: comparar con == filtraría cuántos
		// caracteres iniciales acertó quien lo intenta.
		if subtle.ConstantTimeCompare([]byte(sent), []byte(session.CSRFToken)) != 1 {
			forbidden(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func forbidden(w http.ResponseWriter) {
	httpx.Error(w, http.StatusForbidden, "csrf_token_invalid",
		"falta la cabecera "+CSRFHeaderName+" o no coincide con la sesión")
}
