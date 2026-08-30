package metadata

import (
	"context"
	"errors"
	"testing"
	"time"
)

func sample(businessID, imageID string, createdAt time.Time) Image {
	return Image{
		BusinessID:         businessID,
		ImageID:            imageID,
		ImageURL:           "/api/v1/images/" + businessID + "/" + imageID + "/image.webp",
		ThumbnailURL:       "/api/v1/images/" + businessID + "/" + imageID + "/thumbnail.webp",
		Width:              800,
		Height:             600,
		OriginalSizeBytes:  1000,
		OutputSizeBytes:    400,
		ThumbnailSizeBytes: 100,
		ContentType:        "image/jpeg",
		CreatedAt:          createdAt,
	}
}

func TestMemoryCreateYByID(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	if err := repo.Create(ctx, sample("yin-barber", "img1", time.Now())); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.ByID(ctx, "yin-barber", "img1")
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if got.ImageID != "img1" || got.Width != 800 {
		t.Errorf("imagen inesperada: %+v", got)
	}
}

func TestMemoryListaVacia(t *testing.T) {
	images, err := NewMemoryRepository().ListByBusiness(context.Background(), "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}
	if images == nil {
		t.Fatal("la lista vacía no debe ser nil")
	}
	if len(images) != 0 {
		t.Errorf("len = %d, se esperaba 0", len(images))
	}
}

func TestMemoryImagenInexistente(t *testing.T) {
	_, err := NewMemoryRepository().ByID(context.Background(), "yin-barber", "no-existe")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestMemoryOrdenDescendente(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	base := time.Now().UTC()

	// Se insertan desordenadas a propósito.
	for _, c := range []struct {
		id     string
		offset time.Duration
	}{
		{"vieja", -2 * time.Hour},
		{"nueva", 0},
		{"media", -1 * time.Hour},
	} {
		if err := repo.Create(ctx, sample("yin-barber", c.id, base.Add(c.offset))); err != nil {
			t.Fatalf("Create(%s): %v", c.id, err)
		}
	}

	images, err := repo.ListByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}

	want := []string{"nueva", "media", "vieja"}
	for i, id := range want {
		if images[i].ImageID != id {
			t.Fatalf("orden = %v, se esperaba %v", ids(images), want)
		}
	}
}

func TestMemoryAislamientoEntreNegocios(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	now := time.Now()

	// Mismo imageId en dos negocios distintos.
	if err := repo.Create(ctx, sample("yin-barber", "img1", now)); err != nil {
		t.Fatalf("Create(yin): %v", err)
	}
	if err := repo.Create(ctx, sample("salon-maria", "img1", now)); err != nil {
		t.Fatalf("Create(maria): %v", err)
	}

	yin, err := repo.ListByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness(yin): %v", err)
	}
	if len(yin) != 1 || yin[0].BusinessID != "yin-barber" {
		t.Fatalf("la lista de yin-barber trae datos ajenos: %+v", yin)
	}

	got, err := repo.ByID(ctx, "salon-maria", "img1")
	if err != nil {
		t.Fatalf("ByID(maria): %v", err)
	}
	if got.BusinessID != "salon-maria" {
		t.Errorf("ByID devolvió el negocio equivocado: %+v", got)
	}

	// Un negocio sin imágenes no ve las del otro.
	otro, err := repo.ListByBusiness(ctx, "taller-juan")
	if err != nil {
		t.Fatalf("ListByBusiness(taller-juan): %v", err)
	}
	if len(otro) != 0 {
		t.Errorf("taller-juan no debería tener imágenes: %+v", otro)
	}
}

func ids(images []Image) []string {
	out := make([]string, len(images))
	for i, img := range images {
		out[i] = img.ImageID
	}
	return out
}
