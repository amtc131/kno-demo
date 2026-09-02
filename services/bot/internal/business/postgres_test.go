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

func TestPostgresByPhoneNumberID(t *testing.T) {
	repo := newPostgresRepo(t)

	b, err := repo.ByPhoneNumberID(context.Background(), testPhoneNumberID)
	if err != nil {
		t.Fatalf("ByPhoneNumberID devolvió error: %v", err)
	}
	if b.ID != testBusinessID {
		t.Errorf("ID = %q, se esperaba %q", b.ID, testBusinessID)
	}
	if b.Slug == "" || b.Name == "" {
		t.Errorf("faltan campos en el negocio leído: %+v", b)
	}
}

func TestPostgresByPhoneNumberIDDesconocido(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.ByPhoneNumberID(context.Background(), "999999999999999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

// Una cadena vacía no debe llegar siquiera a consultar: con la columna
// nullable, cualquier descuido aquí es un fallo de aislamiento.
func TestPostgresByPhoneNumberIDVacio(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.ByPhoneNumberID(context.Background(), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestPostgresServicesByBusinessID(t *testing.T) {
	repo := newPostgresRepo(t)

	list, err := repo.ServicesByBusinessID(context.Background(), testBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID devolvió error: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("servicios de %s = %d, se esperaban 3", testBusinessID, len(list))
	}
	for _, s := range list {
		if s.ID == "" || s.Name == "" || s.Duration == "" || s.PriceCents <= 0 {
			t.Errorf("servicio incompleto: %+v", s)
		}
	}
}

// El otro negocio no tiene catálogo todavía: que la consulta de uno no arrastre
// filas del otro es justo lo que se comprueba.
func TestPostgresServicesNoMezclaNegocios(t *testing.T) {
	repo := newPostgresRepo(t)

	list, err := repo.ServicesByBusinessID(context.Background(), otherBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID(%s): %v", otherBusinessID, err)
	}
	if len(list) != 0 {
		t.Fatalf("servicios de %s = %d, se esperaba 0", otherBusinessID, len(list))
	}
}

func TestPostgresServicesSinBusinessID(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.ServicesByBusinessID(context.Background(), ""); !errors.Is(err, ErrEmptyBusinessID) {
		t.Fatalf("se esperaba ErrEmptyBusinessID, se obtuvo %v", err)
	}
}

func TestPostgresPing(t *testing.T) {
	repo := newPostgresRepo(t)

	if err := repo.Ping(context.Background()); err != nil {
		t.Fatalf("Ping devolvió error: %v", err)
	}
}
