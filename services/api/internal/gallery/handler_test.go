package gallery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/api/internal/business"
)

const imageBase = "http://localhost:8083"

func item(businessID, id string, position int, published bool) Item {
	return Item{
		BusinessID:    businessID,
		GalleryItemID: id,
		ImageID:       "img-" + id,
		Title:         "Trabajo reciente",
		AltText:       "Trabajo de " + businessID,
		Position:      position,
		Published:     published,
		ImagePath:     businessID + "/img-" + id + "/image.webp",
		ThumbnailPath: businessID + "/img-" + id + "/thumbnail.webp",
		Width:         800,
		Height:        600,
	}
}

func newTestHandler(t *testing.T) (*http.ServeMux, *MemoryRepository) {
	t.Helper()

	repo := NewMemoryRepository()
	mux := http.NewServeMux()
	NewHandler(repo, business.NewMemoryRepository(business.Seed()), imageBase,
		slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)

	return mux, repo
}

func get(t *testing.T, mux *http.ServeMux, slug string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/businesses/"+slug+"/gallery", nil))
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) ListResponse {
	t.Helper()
	var list ListResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return list
}

func TestCreateYByID(t *testing.T) {
	_, repo := newTestHandler(t)
	ctx := context.Background()

	if err := repo.Create(ctx, item("yin-barber", "g1", 1, true)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.ByID(ctx, "yin-barber", "g1")
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if got.Title != "Trabajo reciente" || got.Position != 1 || !got.Published {
		t.Errorf("elemento inesperado: %+v", got)
	}
}

func TestByIDInexistente(t *testing.T) {
	_, repo := newTestHandler(t)

	if _, err := repo.ByID(context.Background(), "yin-barber", "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestImagenDeOtroNegocioRechazada(t *testing.T) {
	_, repo := newTestHandler(t)
	// Solo yin-barber es dueño de esa imagen.
	repo.KnownImages = map[string]bool{"yin-barber/img-g1": true}

	bad := item("salon-maria", "g1", 1, true)
	bad.ImageID = "img-g1" // la imagen de yin-barber

	if err := repo.Create(context.Background(), bad); !errors.Is(err, ErrUnknownImage) {
		t.Fatalf("se esperaba ErrUnknownImage, se obtuvo %v", err)
	}
}

func TestSoloDevuelvePublicados(t *testing.T) {
	mux, repo := newTestHandler(t)
	ctx := context.Background()

	if err := repo.Create(ctx, item("yin-barber", "publicada", 1, true)); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Create(ctx, item("yin-barber", "borrador", 2, false)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	list := decode(t, get(t, mux, "yin-barber"))
	if len(list.Items) != 1 {
		t.Fatalf("len = %d, se esperaba 1: %+v", len(list.Items), list.Items)
	}
	if list.Items[0].ID != "publicada" {
		t.Errorf("se devolvió %q", list.Items[0].ID)
	}

	// ListByBusiness sí ve las dos: es la vista del panel.
	all, err := repo.ListByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("ListByBusiness devolvió %d, se esperaban 2", len(all))
	}
}

func TestOrdenPorPosition(t *testing.T) {
	mux, repo := newTestHandler(t)
	ctx := context.Background()

	// Se crean desordenadas a propósito.
	for _, c := range []struct {
		id       string
		position int
	}{{"tercera", 3}, {"primera", 1}, {"segunda", 2}} {
		if err := repo.Create(ctx, item("yin-barber", c.id, c.position, true)); err != nil {
			t.Fatalf("Create(%s): %v", c.id, err)
		}
	}

	list := decode(t, get(t, mux, "yin-barber"))
	want := []string{"primera", "segunda", "tercera"}
	for i, id := range want {
		if list.Items[i].ID != id {
			t.Fatalf("orden = %v, se esperaba %v", itemIDs(list), want)
		}
	}
}

func TestDesempatePorFechaDescendente(t *testing.T) {
	_, repo := newTestHandler(t)
	ctx := context.Background()
	base := time.Now().UTC()

	vieja := item("yin-barber", "vieja", 1, true)
	vieja.CreatedAt = base.Add(-time.Hour)
	nueva := item("yin-barber", "nueva", 1, true)
	nueva.CreatedAt = base

	if err := repo.Create(ctx, vieja); err != nil {
		t.Fatalf("Create(vieja): %v", err)
	}
	if err := repo.Create(ctx, nueva); err != nil {
		t.Fatalf("Create(nueva): %v", err)
	}

	items, err := repo.ListPublishedByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListPublishedByBusiness: %v", err)
	}
	if items[0].GalleryItemID != "nueva" {
		t.Errorf("con la misma posición debe ir primero la más reciente: %+v", items)
	}
}

func TestAislamientoEntreNegocios(t *testing.T) {
	mux, repo := newTestHandler(t)
	ctx := context.Background()

	if err := repo.Create(ctx, item("yin-barber", "g1", 1, true)); err != nil {
		t.Fatalf("Create(yin): %v", err)
	}
	if err := repo.Create(ctx, item("salon-maria", "g2", 1, true)); err != nil {
		t.Fatalf("Create(maria): %v", err)
	}

	yin := decode(t, get(t, mux, "yin-barber"))
	if len(yin.Items) != 1 || yin.Items[0].ID != "g1" {
		t.Fatalf("la galería de yin-barber trae datos ajenos: %+v", yin.Items)
	}

	maria := decode(t, get(t, mux, "salon-maria"))
	if len(maria.Items) != 1 || maria.Items[0].ID != "g2" {
		t.Fatalf("la galería de salon-maria trae datos ajenos: %+v", maria.Items)
	}
}

func TestGaleriaVacia(t *testing.T) {
	mux, _ := newTestHandler(t)

	rec := get(t, mux, "yin-barber")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}

	list := decode(t, rec)
	if list.Items == nil {
		t.Fatal("items no debe ser null")
	}
	if len(list.Items) != 0 {
		t.Errorf("len = %d, se esperaba 0", len(list.Items))
	}
}

func TestNegocioInexistente(t *testing.T) {
	mux, _ := newTestHandler(t)

	if rec := get(t, mux, "no-existe"); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}
}

func TestURLsSeComponenAlResponder(t *testing.T) {
	mux, repo := newTestHandler(t)

	if err := repo.Create(context.Background(), item("yin-barber", "g1", 1, true)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	list := decode(t, get(t, mux, "yin-barber"))
	got := list.Items[0]

	if got.ImageURL != imageBase+"/api/v1/images/yin-barber/img-g1/image.webp" {
		t.Errorf("imageUrl = %q", got.ImageURL)
	}
	if got.ThumbnailURL != imageBase+"/api/v1/images/yin-barber/img-g1/thumbnail.webp" {
		t.Errorf("thumbnailUrl = %q", got.ThumbnailURL)
	}
	if got.AltText == "" || got.Width != 800 || got.Height != 600 {
		t.Errorf("faltan datos de la imagen: %+v", got)
	}
}

func TestFalloDeBaseDevuelve500(t *testing.T) {
	mux, repo := newTestHandler(t)
	repo.FailList = errors.New("la base no responde")

	if rec := get(t, mux, "yin-barber"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, se esperaba 500", rec.Code)
	}
}

func itemIDs(list ListResponse) []string {
	out := make([]string, len(list.Items))
	for i, item := range list.Items {
		out[i] = item.ID
	}
	return out
}
