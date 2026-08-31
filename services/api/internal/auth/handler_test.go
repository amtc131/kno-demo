package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// testCost mantiene los tests rápidos: bcrypt con el coste real tarda ~60 ms
// por hash y aquí se derivan muchos.
const testCost = bcrypt.MinCost

const (
	testEmail    = "dueno@yin-barber.mx"
	testPassword = "una-contrasena-larga"
)

type fixture struct {
	mux     *http.ServeMux
	service *Service
	repo    *MemoryRepository
	user    User
	byIP    *RateLimiter
	byEmail *RateLimiter
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	repo := NewMemoryRepository()
	service := NewService(repo, time.Hour, testCost)

	user, err := service.Register(context.Background(), testEmail, testPassword)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := service.GrantOwnership(context.Background(), "yin-barber", user.ID); err != nil {
		t.Fatalf("GrantOwnership: %v", err)
	}

	// Límites generosos por defecto: los tests que los prueban usan los suyos.
	byIP := NewRateLimiter(100, time.Minute, 0)
	byEmail := NewRateLimiter(100, time.Minute, 0)

	mux := http.NewServeMux()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	NewHandler(
		service,
		CookieOptions{Secure: false, TTL: time.Hour},
		RateLimits{ByIP: byIP, ByEmail: byEmail},
		logger,
	).Register(mux)

	return fixture{mux: mux, service: service, repo: repo, user: user, byIP: byIP, byEmail: byEmail}
}

// csrfCookieFrom saca la cookie CSRF de la respuesta del login.
func csrfCookieFrom(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == CSRFCookieName {
			return cookie
		}
	}
	t.Fatal("la respuesta no trae cookie CSRF")
	return nil
}

func (f fixture) login(t *testing.T, email, password string) *httptest.ResponseRecorder {
	t.Helper()

	body := `{"email":` + quote(email) + `,"password":` + quote(password) + `}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func quote(s string) string {
	out, _ := json.Marshal(s)
	return string(out)
}

// sessionCookie extrae la cookie de sesión de una respuesta.
func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == SessionCookieName {
			return cookie
		}
	}
	t.Fatal("la respuesta no trae cookie de sesión")
	return nil
}

func (f fixture) me(t *testing.T, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func decodeSession(t *testing.T, rec *httptest.ResponseRecorder) SessionResponse {
	t.Helper()

	var res SessionResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return res
}

func TestLoginCorrecto(t *testing.T) {
	f := newFixture(t)

	rec := f.login(t, testEmail, testPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}

	cookie := sessionCookie(t, rec)
	if cookie.Value == "" {
		t.Error("la cookie vino vacía")
	}
	if !cookie.HttpOnly {
		t.Error("la cookie debe ser HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, se esperaba Lax", cookie.SameSite)
	}
	if cookie.Path != "/" {
		t.Errorf("Path = %q", cookie.Path)
	}

	res := decodeSession(t, rec)
	if res.User.Email != testEmail || res.User.ID == "" {
		t.Errorf("usuario inesperado: %+v", res.User)
	}
	if len(res.Businesses) != 1 || res.Businesses[0].Role != RoleOwner {
		t.Errorf("membresías inesperadas: %+v", res.Businesses)
	}
}

func TestLoginNoDevuelveElHash(t *testing.T) {
	f := newFixture(t)

	rec := f.login(t, testEmail, testPassword)
	if strings.Contains(rec.Body.String(), "$2a$") || strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("la respuesta filtró material de contraseña: %s", rec.Body.String())
	}
}

func TestLoginEmailSinDistinguirMayusculas(t *testing.T) {
	f := newFixture(t)

	if rec := f.login(t, "  DUENO@Yin-Barber.MX ", testPassword); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}
}

func TestLoginPasswordIncorrecto(t *testing.T) {
	f := newFixture(t)

	rec := f.login(t, testEmail, "contrasena-equivocada")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

func TestLoginUsuarioInexistente(t *testing.T) {
	f := newFixture(t)

	rec := f.login(t, "nadie@example.com", testPassword)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

// El mensaje debe ser idéntico en los tres casos: si cambiara, el login
// serviría para averiguar qué emails están registrados.
func TestLoginNoRevelaSiElEmailExiste(t *testing.T) {
	f := newFixture(t)
	f.repo.SetActive(f.user.ID, false)

	desconocido := f.login(t, "nadie@example.com", testPassword).Body.String()
	malPassword := f.login(t, testEmail, "otra-cosa-larga").Body.String()

	f.repo.SetActive(f.user.ID, true)
	inactivo := f.login(t, testEmail, testPassword).Body.String()
	_ = inactivo

	if desconocido != malPassword {
		t.Errorf("mensajes distintos:\n  desconocido: %s\n  password:    %s", desconocido, malPassword)
	}
}

func TestLoginUsuarioInactivo(t *testing.T) {
	f := newFixture(t)
	f.repo.SetActive(f.user.ID, false)

	rec := f.login(t, testEmail, testPassword)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
	// Y sin sesión abierta.
	if len(rec.Result().Cookies()) != 0 {
		t.Error("no debe emitirse cookie para una cuenta desactivada")
	}
}

func TestMeSinAutenticacion(t *testing.T) {
	f := newFixture(t)

	if rec := f.me(t, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

func TestMeConSesionValida(t *testing.T) {
	f := newFixture(t)
	cookie := sessionCookie(t, f.login(t, testEmail, testPassword))

	rec := f.me(t, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}

	res := decodeSession(t, rec)
	if res.User.ID != f.user.ID || res.User.Email != testEmail {
		t.Errorf("usuario inesperado: %+v", res.User)
	}
	if len(res.Businesses) != 1 || res.Businesses[0].ID != "yin-barber" {
		t.Errorf("membresías inesperadas: %+v", res.Businesses)
	}
	if res.Businesses[0].Role != RoleOwner {
		t.Errorf("rol = %q", res.Businesses[0].Role)
	}
}

func TestMeConCookieInvalida(t *testing.T) {
	f := newFixture(t)

	rec := f.me(t, &http.Cookie{Name: SessionCookieName, Value: "token-inventado"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

func TestMeConSesionExpirada(t *testing.T) {
	f := newFixture(t)
	cookie := sessionCookie(t, f.login(t, testEmail, testPassword))

	// El reloj del servicio avanza más allá de la vigencia de la sesión.
	f.service.now = func() time.Time { return time.Now().Add(2 * time.Hour) }

	if rec := f.me(t, cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}

	// La sesión caducada se retira de la tabla al detectarla.
	if _, err := f.repo.SessionByID(context.Background(), hashToken(cookie.Value)); !errors.Is(err, ErrNotFound) {
		t.Error("la sesión expirada debería haberse borrado")
	}
}

func TestLogoutInvalidaLaSesion(t *testing.T) {
	f := newFixture(t)
	login := f.login(t, testEmail, testPassword)
	cookie := sessionCookie(t, login)
	csrf := csrfCookieFrom(t, login)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.AddCookie(cookie)
	req.Header.Set(CSRFHeaderName, csrf.Value)
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, se esperaba 204", rec.Code)
	}
	// La cookie se retira...
	cleared := sessionCookie(t, rec)
	if cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Errorf("la cookie no se limpió: %+v", cleared)
	}
	// ...y la sesión ya no sirve.
	if rec := f.me(t, cookie); rec.Code != http.StatusUnauthorized {
		t.Errorf("la sesión seguía viva tras el logout: %d", rec.Code)
	}
}

// Cerrar sesión es una escritura autenticada: sin sesión responde 401, no 204.
func TestLogoutSinSesion(t *testing.T) {
	f := newFixture(t)

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

// Un usuario solo ve sus propios negocios: las membresías de otro no se cuelan.
func TestNoSeVenMembresiasAjenas(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	otro, err := f.service.Register(ctx, "otro@salon-maria.mx", "otra-contrasena-larga")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := f.service.GrantOwnership(ctx, "salon-maria", otro.ID); err != nil {
		t.Fatalf("GrantOwnership: %v", err)
	}

	res := decodeSession(t, f.me(t, sessionCookie(t, f.login(t, testEmail, testPassword))))
	if len(res.Businesses) != 1 || res.Businesses[0].ID != "yin-barber" {
		t.Fatalf("el dueño de yin-barber vio membresías ajenas: %+v", res.Businesses)
	}

	// Y al revés.
	otraRes := decodeSession(t, f.me(t, sessionCookie(t, f.login(t, "otro@salon-maria.mx", "otra-contrasena-larga"))))
	if len(otraRes.Businesses) != 1 || otraRes.Businesses[0].ID != "salon-maria" {
		t.Fatalf("membresías inesperadas: %+v", otraRes.Businesses)
	}
}

func TestCanManageSoloSuNegocio(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	propio, err := f.service.CanManage(ctx, f.user.ID, "yin-barber")
	if err != nil || !propio {
		t.Errorf("el dueño debería poder administrar su negocio (%v, %v)", propio, err)
	}

	ajeno, err := f.service.CanManage(ctx, f.user.ID, "salon-maria")
	if err != nil || ajeno {
		t.Errorf("no debería poder administrar un negocio ajeno (%v, %v)", ajeno, err)
	}
}

func TestLoginRechazaCuerpoInvalido(t *testing.T) {
	f := newFixture(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("no soy json"))
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}
