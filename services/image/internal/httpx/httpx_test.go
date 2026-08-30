package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeHealth(t *testing.T, rec *httptest.ResponseRecorder) HealthResponse {
	t.Helper()
	var body HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return body
}

func TestHealthConDependenciasSanas(t *testing.T) {
	rec := httptest.NewRecorder()
	Health("kno-image", map[string]CheckFunc{
		"database": func(context.Context) error { return nil },
	})(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}

	body := decodeHealth(t, rec)
	if body.Status != "ok" {
		t.Errorf("status = %q", body.Status)
	}
	if body.Service != "kno-image" {
		t.Errorf("service = %q", body.Service)
	}
	if body.Details["database"] != "ok" {
		t.Errorf("details = %v", body.Details)
	}
}

func TestHealthConDependenciaCaidaDevuelve503(t *testing.T) {
	rec := httptest.NewRecorder()
	Health("kno-image", map[string]CheckFunc{
		"database": func(context.Context) error { return errors.New("connection refused") },
	})(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, se esperaba 503", rec.Code)
	}

	body := decodeHealth(t, rec)
	if body.Status != "degraded" {
		t.Errorf("status = %q, se esperaba degraded", body.Status)
	}
	if body.Details["database"] != "connection refused" {
		t.Errorf("details = %v", body.Details)
	}
}

func TestErrorUsaElCuerpoEstandar(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, http.StatusNotFound, "not_found", "no existe")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}

	var body ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if body.Error != "not_found" || body.Message != "no existe" {
		t.Errorf("cuerpo inesperado: %+v", body)
	}
}
