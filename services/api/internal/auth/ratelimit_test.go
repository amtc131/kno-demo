package auth

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimiterBloqueaTrasElLimite(t *testing.T) {
	l := NewRateLimiter(3, time.Minute, 0)

	for i := 0; i < 3; i++ {
		if !l.Allowed("clave") {
			t.Fatalf("el intento %d debería permitirse", i+1)
		}
		l.Fail("clave")
	}

	if l.Allowed("clave") {
		t.Error("tras agotar el cupo debería bloquear")
	}
}

func TestRateLimiterNoMezclaClaves(t *testing.T) {
	l := NewRateLimiter(2, time.Minute, 0)

	l.Fail("a@example.com")
	l.Fail("a@example.com")

	if l.Allowed("a@example.com") {
		t.Error("la clave agotada debería estar bloqueada")
	}
	if !l.Allowed("b@example.com") {
		t.Error("otra clave no debería verse afectada")
	}
}

func TestRateLimiterOlvidaAlVencerLaVentana(t *testing.T) {
	l := NewRateLimiter(1, time.Minute, 0)
	base := time.Now()
	l.now = func() time.Time { return base }

	l.Fail("clave")
	if l.Allowed("clave") {
		t.Fatal("debería estar bloqueada dentro de la ventana")
	}

	l.now = func() time.Time { return base.Add(2 * time.Minute) }
	if !l.Allowed("clave") {
		t.Error("pasada la ventana debería volver a permitir")
	}
}

func TestRateLimiterResetLimpiaLaClave(t *testing.T) {
	l := NewRateLimiter(1, time.Minute, 0)

	l.Fail("clave")
	l.Reset("clave")

	if !l.Allowed("clave") {
		t.Error("Reset debería devolver el cupo")
	}
}

func TestRateLimiterDesactivadoConLimiteCero(t *testing.T) {
	l := NewRateLimiter(0, time.Minute, 0)

	for i := 0; i < 100; i++ {
		l.Fail("clave")
	}
	if !l.Allowed("clave") {
		t.Error("con límite 0 no debería bloquear nunca")
	}
}

// La memoria queda acotada aunque lleguen muchísimas claves distintas.
func TestRateLimiterAcotaLaMemoria(t *testing.T) {
	const max = 50
	l := NewRateLimiter(3, time.Minute, max)

	for i := 0; i < max*10; i++ {
		l.Fail(fmt.Sprintf("clave-%d", i))
	}

	if l.Size() > max {
		t.Errorf("se guardaron %d claves, el tope era %d", l.Size(), max)
	}
}

// Las claves vencidas se barren en lugar de acumularse.
func TestRateLimiterBarreLoVencido(t *testing.T) {
	const max = 10
	l := NewRateLimiter(3, time.Minute, max)
	base := time.Now()
	l.now = func() time.Time { return base }

	for i := 0; i < max; i++ {
		l.Fail(fmt.Sprintf("vieja-%d", i))
	}

	l.now = func() time.Time { return base.Add(2 * time.Minute) }
	l.Fail("nueva")

	if l.Size() > 2 {
		t.Errorf("las claves vencidas no se barrieron: quedan %d", l.Size())
	}
}

/* ————————————————— A través del endpoint ————————————————— */

// loginFrom lanza un login desde una IP concreta.
func (f fixture) loginFrom(t *testing.T, ip, email, password string) *httptest.ResponseRecorder {
	t.Helper()

	body := `{"email":` + quote(email) + `,"password":` + quote(password) + `}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":54321"

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func TestLoginRateLimitPorIP(t *testing.T) {
	f := newFixture(t)
	// Cupo de IP muy corto; el de email, holgado, para aislar la causa.
	f.byIP.limit = 2
	f.byEmail.limit = 100

	// Cada intento usa un email distinto: solo puede frenarlo el límite de IP.
	for i := 0; i < 2; i++ {
		rec := f.loginFrom(t, "203.0.113.7", fmt.Sprintf("nadie%d@example.com", i), "mal-password-largo")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("intento %d: status = %d, se esperaba 401", i+1, rec.Code)
		}
	}

	rec := f.loginFrom(t, "203.0.113.7", "otro@example.com", "mal-password-largo")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, se esperaba 429", rec.Code)
	}

	// Otra IP no arrastra el bloqueo.
	if rec := f.loginFrom(t, "198.51.100.4", "otro@example.com", "mal-password-largo"); rec.Code != http.StatusUnauthorized {
		t.Errorf("otra IP devolvió %d, se esperaba 401", rec.Code)
	}
}

func TestLoginRateLimitPorEmail(t *testing.T) {
	f := newFixture(t)
	f.byIP.limit = 100
	f.byEmail.limit = 2

	// El atacante reparte los intentos entre IPs distintas: aun así, el límite
	// por cuenta lo frena.
	for i := 0; i < 2; i++ {
		rec := f.loginFrom(t, fmt.Sprintf("203.0.113.%d", i+1), testEmail, "mal-password-largo")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("intento %d: status = %d, se esperaba 401", i+1, rec.Code)
		}
	}

	rec := f.loginFrom(t, "203.0.113.99", testEmail, "mal-password-largo")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, se esperaba 429", rec.Code)
	}

	// Y el contador no se contagia a otra cuenta.
	if rec := f.loginFrom(t, "203.0.113.99", "otra@example.com", "mal-password-largo"); rec.Code != http.StatusUnauthorized {
		t.Errorf("otra cuenta devolvió %d, se esperaba 401", rec.Code)
	}
}

// El 429 no debe permitir distinguir una cuenta existente de una inventada.
func TestRateLimit429EsGenerico(t *testing.T) {
	f := newFixture(t)
	f.byEmail.limit = 1

	f.loginFrom(t, "203.0.113.7", testEmail, "mal-password-largo")
	existente := f.loginFrom(t, "203.0.113.7", testEmail, "mal-password-largo")

	f.loginFrom(t, "203.0.113.8", "nadie@example.com", "mal-password-largo")
	inventada := f.loginFrom(t, "203.0.113.8", "nadie@example.com", "mal-password-largo")

	if existente.Code != http.StatusTooManyRequests || inventada.Code != http.StatusTooManyRequests {
		t.Fatalf("status: existente=%d inventada=%d", existente.Code, inventada.Code)
	}
	if existente.Body.String() != inventada.Body.String() {
		t.Errorf("cuerpos distintos:\n  existente: %s\n  inventada: %s",
			existente.Body.String(), inventada.Body.String())
	}
}

// Acertar la contraseña limpia el contador de la cuenta.
func TestLoginCorrectoLimpiaElContadorDelEmail(t *testing.T) {
	f := newFixture(t)
	f.byEmail.limit = 3

	f.loginFrom(t, "203.0.113.7", testEmail, "mal-password-largo")
	f.loginFrom(t, "203.0.113.7", testEmail, "mal-password-largo")

	if rec := f.loginFrom(t, "203.0.113.7", testEmail, testPassword); rec.Code != http.StatusOK {
		t.Fatalf("el login correcto devolvió %d", rec.Code)
	}
	if !f.byEmail.Allowed(testEmail) {
		t.Error("tras acertar, la cuenta debería tener el cupo limpio")
	}
}

// Un login correcto no debe consumir cupo.
func TestLoginCorrectoNoConsumeCupo(t *testing.T) {
	f := newFixture(t)
	f.byIP.limit = 2

	for i := 0; i < 5; i++ {
		if rec := f.loginFrom(t, "203.0.113.7", testEmail, testPassword); rec.Code != http.StatusOK {
			t.Fatalf("login %d devolvió %d", i+1, rec.Code)
		}
	}
}
