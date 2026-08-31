package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const allowedOrigin = "http://localhost:5173"

func corsHandler() http.Handler {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return WithCORS([]string{allowedOrigin}, next)
}

func TestCORSOrigenPermitido(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/yin-barber", nil)
	req.Header.Set("Origin", allowedOrigin)

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, se esperaba %q", got, allowedOrigin)
	}
	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, se esperaba Origin", got)
	}
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Errorf("la petición no llegó al handler: %d %q", rec.Code, rec.Body.String())
	}
}

func TestCORSOrigenNoPermitido(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/yin-barber", nil)
	req.Header.Set("Origin", "https://sitio-ajeno.example")

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("no debía haber cabecera CORS, se obtuvo %q", got)
	}
	// La respuesta sale igual; es el navegador quien la bloquea al no ver la
	// cabecera. La API no está haciendo control de acceso aquí.
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, se esperaba 200", rec.Code)
	}
}

func TestCORSPreflightPermitido(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/businesses/yin-barber", nil)
	req.Header.Set("Origin", allowedOrigin)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, se esperaba 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Error("el preflight no declaró los métodos permitidos")
	}
	if rec.Body.Len() != 0 {
		t.Errorf("el preflight no debería llegar al handler: %q", rec.Body.String())
	}
}

func TestCORSSinOrigen(t *testing.T) {
	// Una petición sin Origin (curl, otro servicio) pasa sin cabeceras CORS.
	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("no debía haber cabecera CORS, se obtuvo %q", got)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, se esperaba 200", rec.Code)
	}
}

func TestCORSIgnoraComodin(t *testing.T) {
	// "*" se trata como un origen literal, no como comodín: nunca coincide.
	handler := WithCORS([]string{"*"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "https://cualquiera.example")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("el comodín no debe habilitar orígenes arbitrarios, se obtuvo %q", got)
	}
}

// El preflight debe permitir la cabecera CSRF y las credenciales, o el
// navegador bloqueará toda escritura autenticada.
func TestCORSPermiteCabeceraCSRFYCredenciales(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/logout", nil)
	req.Header.Set("Origin", allowedOrigin)
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "X-CSRF-Token")

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, se esperaba 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "X-CSRF-Token") {
		t.Errorf("Allow-Headers = %q, falta X-CSRF-Token", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Allow-Credentials = %q", got)
	}
	// Con credenciales, el origen NUNCA puede ser comodín.
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Errorf("Allow-Origin = %q, debe ser el origen exacto", got)
	}
}

// Un origen no permitido tampoco recibe permiso para enviar credenciales.
func TestCORSOrigenAjenoNoRecibeCredenciales(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/logout", nil)
	req.Header.Set("Origin", "https://sitio-ajeno.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Allow-Credentials = %q, no debería estar", got)
	}
}

/*
 * Los métodos anunciados deben cubrir todo lo que la API expone. Faltaban PATCH
 * y DELETE, y el navegador bloqueaba las operaciones administrativas de galería
 * en el preflight aunque el endpoint funcionara con curl.
 */
func TestCORSAnunciaLosMetodosDeEscritura(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/admin/businesses/x/gallery/y", nil)
	req.Header.Set("Origin", allowedOrigin)
	req.Header.Set("Access-Control-Request-Method", http.MethodPatch)

	rec := httptest.NewRecorder()
	corsHandler().ServeHTTP(rec, req)

	allowed := rec.Header().Get("Access-Control-Allow-Methods")
	for _, method := range []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"} {
		if !strings.Contains(allowed, method) {
			t.Errorf("Allow-Methods = %q, falta %s", allowed, method)
		}
	}
}
