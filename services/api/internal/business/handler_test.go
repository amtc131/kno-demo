package business

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer() *http.ServeMux {
	mux := http.NewServeMux()
	repo := NewMemoryRepository(Seed())
	NewHandler(repo, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)
	return mux
}

func TestGetBySlugDevuelveElNegocio(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/businesses/yin-barber", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}

	var got Business
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if got.ID != "yin-barber" || got.Name != "Yin Barber" {
		t.Errorf("negocio inesperado: %+v", got)
	}
}

func TestGetBySlugDesconocidoDevuelve404(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/businesses/no-existe", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}
}

func TestNoSeMezclanNegocios(t *testing.T) {
	repo := NewMemoryRepository(Seed())

	b, err := repo.BySlug(context.Background(), "salon-maria")
	if err != nil {
		t.Fatalf("BySlug devolvió error: %v", err)
	}
	if b.ID != "salon-maria" {
		t.Fatalf("BySlug devolvió el negocio equivocado: %+v", b)
	}
}

func TestByIDDevuelveNotFound(t *testing.T) {
	repo := NewMemoryRepository(Seed())
	if _, err := repo.ByID(context.Background(), "taller-juan"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}
