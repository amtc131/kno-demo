package metadata

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newPostgresRepo abre el pool contra la base de pruebas y deja la tabla limpia
// para el test. Sin TEST_DATABASE_URL el test se salta: `go test ./...` sigue
// siendo ejecutable sin PostgreSQL y en CI el job de integración sí la define.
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
		if _, err := pool.Exec(context.Background(), `DELETE FROM images`); err != nil {
			t.Fatalf("no se pudo limpiar la tabla: %v", err)
		}
	}
	clean()
	t.Cleanup(clean)

	return NewPostgresRepository(pool)
}

func TestPostgresCreateYByID(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	want := sample("yin-barber", "img1", time.Time{})
	if err := repo.Create(ctx, want); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.ByID(ctx, "yin-barber", "img1")
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}

	if got.ImageURL != want.ImageURL || got.ThumbnailURL != want.ThumbnailURL {
		t.Errorf("URLs distintas: %+v", got)
	}
	if got.Width != want.Width || got.Height != want.Height {
		t.Errorf("dimensiones = %dx%d", got.Width, got.Height)
	}
	if got.OriginalSizeBytes != want.OriginalSizeBytes ||
		got.OutputSizeBytes != want.OutputSizeBytes ||
		got.ThumbnailSizeBytes != want.ThumbnailSizeBytes {
		t.Errorf("pesos inesperados: %+v", got)
	}
	if got.ContentType != "image/jpeg" {
		t.Errorf("contentType = %q", got.ContentType)
	}
	// created_at lo pone la base de datos.
	if got.CreatedAt.IsZero() {
		t.Error("created_at vino vacío")
	}
}

func TestPostgresImagenInexistente(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.ByID(context.Background(), "yin-barber", "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestPostgresListaVacia(t *testing.T) {
	repo := newPostgresRepo(t)

	images, err := repo.ListByBusiness(context.Background(), "yin-barber")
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

func TestPostgresOrdenDescendente(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	// created_at lo asigna la base; se insertan en orden conocido y se separan
	// para que las marcas de tiempo no coincidan.
	for _, id := range []string{"vieja", "media", "nueva"} {
		if err := repo.Create(ctx, sample("yin-barber", id, time.Time{})); err != nil {
			t.Fatalf("Create(%s): %v", id, err)
		}
		time.Sleep(5 * time.Millisecond)
	}

	images, err := repo.ListByBusiness(ctx, "yin-barber")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}

	want := []string{"nueva", "media", "vieja"}
	if len(images) != len(want) {
		t.Fatalf("len = %d, se esperaban %d", len(images), len(want))
	}
	for i, id := range want {
		if images[i].ImageID != id {
			t.Fatalf("orden = %v, se esperaba %v", ids(images), want)
		}
	}
}

func TestPostgresAislamientoEntreNegocios(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	// Mismo image_id en dos negocios: la PK compuesta lo permite y no colisiona.
	if err := repo.Create(ctx, sample("yin-barber", "img1", time.Time{})); err != nil {
		t.Fatalf("Create(yin): %v", err)
	}
	if err := repo.Create(ctx, sample("salon-maria", "img1", time.Time{})); err != nil {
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
}

func TestPostgresRechazaNegocioDesconocido(t *testing.T) {
	repo := newPostgresRepo(t)

	err := repo.Create(context.Background(), sample("negocio-fantasma", "img1", time.Time{}))
	if !errors.Is(err, ErrUnknownBusiness) {
		t.Fatalf("se esperaba ErrUnknownBusiness, se obtuvo %v", err)
	}
}
