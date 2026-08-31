package auth

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// protectedMux monta una escritura de prueba detrás de RequireAuth + RequireCSRF,
// que es exactamente la composición que usarán las mutaciones de galería.
func (f fixture) protectedMux() *http.ServeMux {
	mux := http.NewServeMux()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	escritura := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("escrito"))
	})
	lectura := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("leido"))
	})

	mux.Handle("POST /prueba", f.service.RequireAuth(logger, RequireCSRF(escritura)))
	mux.Handle("GET /prueba", f.service.RequireAuth(logger, RequireCSRF(lectura)))
	return mux
}

func do(mux *http.ServeMux, method, path string, session, csrf *http.Cookie, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if session != nil {
		req.AddCookie(session)
	}
	if csrf != nil {
		req.AddCookie(csrf)
	}
	if header != "" {
		req.Header.Set(CSRFHeaderName, header)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCSRFValidoPermiteEscritura(t *testing.T) {
	f := newFixture(t)
	login := f.login(t, testEmail, testPassword)
	session, csrf := sessionCookie(t, login), csrfCookieFrom(t, login)

	rec := do(f.protectedMux(), http.MethodPost, "/prueba", session, csrf, csrf.Value)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "escrito" {
		t.Errorf("la petición no llegó al handler: %q", rec.Body.String())
	}
}

func TestCSRFFaltanteBloquea(t *testing.T) {
	f := newFixture(t)
	login := f.login(t, testEmail, testPassword)
	session, csrf := sessionCookie(t, login), csrfCookieFrom(t, login)

	// Cookie presente pero sin cabecera: es justo lo que puede provocar un
	// sitio ajeno, porque no puede leer la cookie ni añadir cabeceras.
	rec := do(f.protectedMux(), http.MethodPost, "/prueba", session, csrf, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

func TestCSRFInvalidoBloquea(t *testing.T) {
	f := newFixture(t)
	login := f.login(t, testEmail, testPassword)
	session, csrf := sessionCookie(t, login), csrfCookieFrom(t, login)

	rec := do(f.protectedMux(), http.MethodPost, "/prueba", session, csrf, "token-inventado")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

// El token está atado a la sesión: el de otra sesión no sirve. Eso es lo que
// distingue esto de un doble envío simple.
func TestCSRFDeOtraSesionNoSirve(t *testing.T) {
	f := newFixture(t)

	primera := f.login(t, testEmail, testPassword)
	segunda := f.login(t, testEmail, testPassword)

	rec := do(f.protectedMux(), http.MethodPost, "/prueba",
		sessionCookie(t, primera), csrfCookieFrom(t, segunda), csrfCookieFrom(t, segunda).Value)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

func TestCSRFSinSesionEs401(t *testing.T) {
	f := newFixture(t)

	// Sin sesión no se llega siquiera a comprobar el token: manda RequireAuth.
	rec := do(f.protectedMux(), http.MethodPost, "/prueba", nil, nil, "lo-que-sea")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

// Los métodos seguros no cambian estado y no deben pedir token.
func TestCSRFNoBloqueaLecturas(t *testing.T) {
	f := newFixture(t)
	session := sessionCookie(t, f.login(t, testEmail, testPassword))

	rec := do(f.protectedMux(), http.MethodGet, "/prueba", session, nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}
	if rec.Body.String() != "leido" {
		t.Errorf("la lectura no llegó al handler: %q", rec.Body.String())
	}
}

// La cookie CSRF debe ser legible por JavaScript; si fuera HttpOnly el cliente
// no podría devolver su valor en la cabecera.
func TestCookieCSRFEsLegiblePorElCliente(t *testing.T) {
	f := newFixture(t)
	csrf := csrfCookieFrom(t, f.login(t, testEmail, testPassword))

	if csrf.HttpOnly {
		t.Error("la cookie CSRF no debe ser HttpOnly")
	}
	if csrf.Value == "" {
		t.Error("la cookie CSRF vino vacía")
	}
	// Y la de sesión sí debe serlo.
	if !sessionCookie(t, f.login(t, testEmail, testPassword)).HttpOnly {
		t.Error("la cookie de sesión debe seguir siendo HttpOnly")
	}
}
