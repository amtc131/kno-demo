package gallery

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newPostgresRepo prepara la base: limpia galería e imágenes y siembra una
// imagen por negocio, porque `gallery_items` no puede existir sin ellas.
func newPostgresRepo(t *testing.T) *PostgresRepository {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida: se omite el test de integración")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("no se pudo crear el pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("PostgreSQL no responde: %v", err)
	}
	t.Cleanup(pool.Close)

	clean := func() {
		for _, table := range []string{"gallery_items", "images"} {
			if _, err := pool.Exec(context.Background(), "DELETE FROM "+table); err != nil {
				t.Fatalf("no se pudo limpiar %s: %v", table, err)
			}
		}
	}
	clean()
	t.Cleanup(clean)

	for _, businessID := range []string{"yin-barber", "salon-maria"} {
		imageID := "img-" + businessID
		_, err := pool.Exec(ctx, `
			INSERT INTO images (
				business_id, image_id, image_path, thumbnail_path, image_url, thumbnail_url,
				width, height, original_size_bytes, output_size_bytes,
				thumbnail_size_bytes, content_type
			) VALUES ($1, $2, $3, $4, '', '', 800, 600, 1000, 400, 100, 'image/webp')`,
			businessID, imageID,
			businessID+"/"+imageID+"/image.webp",
			businessID+"/"+imageID+"/thumbnail.webp",
		)
		if err != nil {
			t.Fatalf("no se pudo sembrar la imagen de %s: %v", businessID, err)
		}
	}

	return NewPostgresRepository(pool)
}

func pgItem(businessID, id string, position int, published bool) Item {
	return Item{
		BusinessID:    businessID,
		GalleryItemID: id,
		ImageID:       "img-" + businessID,
		Title:         "Trabajo reciente",
		AltText:       "Trabajo de " + businessID,
		Position:      position,
		Published:     published,
	}
}

func TestPostgresCreateYByID(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.Create(ctx, pgItem("yin-barber", "g1", 2, true)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.ByID(ctx, "yin-barber", "g1")
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if got.Title != "Trabajo reciente" || got.Position != 2 || !got.Published {
		t.Errorf("elemento inesperado: %+v", got)
	}
	// El JOIN trae los datos de la imagen.
	if got.ImagePath != "yin-barber/img-yin-barber/image.webp" {
		t.Errorf("imagePath = %q", got.ImagePath)
	}
	if got.Width != 800 || got.Height != 600 {
		t.Errorf("dimensiones = %dx%d", got.Width, got.Height)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Error("las marcas de tiempo vinieron vacías")
	}
}

func TestPostgresByIDInexistente(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.ByID(context.Background(), "yin-barber", "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestPostgresImagenDeOtroNegocioRechazada(t *testing.T) {
	repo := newPostgresRepo(t)

	// salon-maria intenta publicar la imagen de yin-barber: la clave foránea
	// compuesta no tiene ninguna fila que case.
	cruzado := pgItem("salon-maria", "g1", 1, true)
	cruzado.ImageID = "img-yin-barber"

	if err := repo.Create(context.Background(), cruzado); !errors.Is(err, ErrUnknownImage) {
		t.Fatalf("se esperaba ErrUnknownImage, se obtuvo %v", err)
	}
}

func TestPostgresImagenInexistente(t *testing.T) {
	repo := newPostgresRepo(t)

	fantasma := pgItem("yin-barber", "g1", 1, true)
	fantasma.ImageID = "no-existe"

	if err := repo.Create(context.Background(), fantasma); !errors.Is(err, ErrUnknownImage) {
		t.Fatalf("se esperaba ErrUnknownImage, se obtuvo %v", err)
	}
}

func TestPostgresSoloDevuelvePublicados(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.Create(ctx, pgItem("yin-barber", "publicada", 1, true)); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Create(ctx, pgItem("yin-barber", "borrador", 2, false)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	published, err := repo.ListPublishedByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListPublishedByBusiness: %v", err)
	}
	if len(published) != 1 || published[0].GalleryItemID != "publicada" {
		t.Fatalf("lo no publicado se filtró mal: %+v", published)
	}

	all, err := repo.ListByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("ListByBusiness devolvió %d, se esperaban 2", len(all))
	}
}

func TestPostgresOrdenPorPosition(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	for _, c := range []struct {
		id       string
		position int
	}{{"tercera", 3}, {"primera", 1}, {"segunda", 2}} {
		if err := repo.Create(ctx, pgItem("yin-barber", c.id, c.position, true)); err != nil {
			t.Fatalf("Create(%s): %v", c.id, err)
		}
	}

	items, err := repo.ListPublishedByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListPublishedByBusiness: %v", err)
	}

	want := []string{"primera", "segunda", "tercera"}
	for i, id := range want {
		if items[i].GalleryItemID != id {
			t.Fatalf("orden inesperado en la posición %d: %q", i, items[i].GalleryItemID)
		}
	}
}

func TestPostgresAislamientoEntreNegocios(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	// Mismo gallery_item_id en dos negocios: la PK compuesta lo permite.
	if err := repo.Create(ctx, pgItem("yin-barber", "g1", 1, true)); err != nil {
		t.Fatalf("Create(yin): %v", err)
	}
	if err := repo.Create(ctx, pgItem("salon-maria", "g1", 1, true)); err != nil {
		t.Fatalf("Create(maria): %v", err)
	}

	yin, err := repo.ListPublishedByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListPublishedByBusiness(yin): %v", err)
	}
	if len(yin) != 1 || yin[0].BusinessID != "yin-barber" {
		t.Fatalf("la galería de yin-barber trae datos ajenos: %+v", yin)
	}
	if yin[0].ImagePath != "yin-barber/img-yin-barber/image.webp" {
		t.Errorf("el JOIN cruzó imágenes: %q", yin[0].ImagePath)
	}
}

func TestPostgresGaleriaVacia(t *testing.T) {
	repo := newPostgresRepo(t)

	items, err := repo.ListPublishedByBusiness(context.Background(), "yin-barber")
	if err != nil {
		t.Fatalf("ListPublishedByBusiness: %v", err)
	}
	if items == nil {
		t.Fatal("la lista vacía no debe ser nil")
	}
	if len(items) != 0 {
		t.Errorf("len = %d, se esperaba 0", len(items))
	}
}
