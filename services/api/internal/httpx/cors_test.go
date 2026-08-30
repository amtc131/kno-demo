package httpx

import (
	"net/http"
	"net/http/httptest"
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
