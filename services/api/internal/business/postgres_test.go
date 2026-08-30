package business

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newPostgresRepo abre el pool contra la base de pruebas. Si TEST_DATABASE_URL
// no está definida, el test se salta: `go test ./...` sigue siendo ejecutable
// sin PostgreSQL y en CI el job de integración sí la define.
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

	return NewPostgresRepository(pool)
}

func TestPostgresBySlug(t *testing.T) {
	repo := newPostgresRepo(t)

	b, err := repo.BySlug(context.Background(), "yin-barber")
	if err != nil {
		t.Fatalf("BySlug devolvió error: %v", err)
	}
	if b.ID != "yin-barber" {
		t.Errorf("ID = %q", b.ID)
	}
	if b.Name == "" || b.LegalName == "" || b.Category == "" {
		t.Errorf("faltan campos en el negocio leído: %+v", b)
	}
	if !b.Active {
		t.Error("el negocio debería estar activo")
	}
}

func TestPostgresBySlugDesconocido(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.BySlug(context.Background(), "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestPostgresByID(t *testing.T) {
	repo := newPostgresRepo(t)

	b, err := repo.ByID(context.Background(), "salon-maria")
	if err != nil {
		t.Fatalf("ByID devolvió error: %v", err)
	}
	if b.Slug != "salon-maria" {
		t.Errorf("Slug = %q", b.Slug)
	}
}

// Cada consulta debe devolver exactamente el negocio pedido: si el filtro por
// slug se rompiera, este test lo detecta.
func TestPostgresNoMezclaNegocios(t *testing.T) {
	repo := newPostgresRepo(t)

	yin, err := repo.BySlug(context.Background(), "yin-barber")
	if err != nil {
		t.Fatalf("BySlug(yin-barber): %v", err)
	}
	maria, err := repo.BySlug(context.Background(), "salon-maria")
	if err != nil {
		t.Fatalf("BySlug(salon-maria): %v", err)
	}

	if yin.ID == maria.ID {
		t.Fatalf("dos slugs distintos devolvieron el mismo negocio: %q", yin.ID)
	}
}

func TestPostgresPing(t *testing.T) {
	repo := newPostgresRepo(t)

	if err := repo.Ping(context.Background()); err != nil {
		t.Fatalf("Ping devolvió error: %v", err)
	}
}
