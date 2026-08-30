package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthDevuelveOK(t *testing.T) {
	rec := httptest.NewRecorder()
	Health("kno-bot", func() map[string]string {
		return map[string]string{"ai_provider": "mock"}
	})(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}

	var body HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("status = %q", body.Status)
	}
	if body.Service != "kno-bot" {
		t.Errorf("service = %q", body.Service)
	}
	if body.Details["ai_provider"] != "mock" {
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
