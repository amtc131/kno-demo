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

func TestPostgresBusinessTraeLosEnlaces(t *testing.T) {
	repo := newPostgresRepo(t)

	b, err := repo.ByPhoneNumberID(context.Background(), testPhoneNumberID)
	if err != nil {
		t.Fatalf("ByPhoneNumberID: %v", err)
	}
	if b.BookingURL == "" {
		t.Error("booking_url vacío: el seed no llegó")
	}
	if b.MapsURL == "" {
		t.Error("maps_url vacío: el seed no llegó")
	}
}

func TestPostgresHoursByBusinessID(t *testing.T) {
	repo := newPostgresRepo(t)

	week, err := repo.HoursByBusinessID(context.Background(), testBusinessID)
	if err != nil {
		t.Fatalf("HoursByBusinessID devolvió error: %v", err)
	}
	if len(week) != 7 {
		t.Fatalf("días = %d, se esperaban 7", len(week))
	}

	// La consulta ordena para leerse: lunes primero, domingo al final.
	if week[0].Weekday != time.Monday {
		t.Errorf("primer día = %v, se esperaba lunes", week[0].Weekday)
	}
	if week[6].Weekday != time.Sunday {
		t.Errorf("último día = %v, se esperaba domingo", week[6].Weekday)
	}

	seen := map[time.Weekday]bool{}
	for _, d := range week {
		if seen[d.Weekday] {
			t.Fatalf("día duplicado: %v", d.Weekday)
		}
		seen[d.Weekday] = true

		switch d.Weekday {
		case time.Saturday, time.Sunday:
			if !d.Closed {
				t.Errorf("%v debería estar cerrado", d.Weekday)
			}
		default:
			if d.Closed {
				t.Errorf("%v no debería estar cerrado", d.Weekday)
			}
			if d.OpensMinutes != 8*60 || d.ClosesMinutes != 17*60 {
				t.Errorf("%v = %d–%d, se esperaba 480–1020",
					d.Weekday, d.OpensMinutes, d.ClosesMinutes)
			}
		}
	}
}

// El otro negocio no tiene horario publicado: la consulta de uno no puede
// arrastrar los días del otro.
func TestPostgresHoursNoMezclaNegocios(t *testing.T) {
	repo := newPostgresRepo(t)

	week, err := repo.HoursByBusinessID(context.Background(), otherBusinessID)
	if err != nil {
		t.Fatalf("HoursByBusinessID(%s): %v", otherBusinessID, err)
	}
	if len(week) != 0 {
		t.Fatalf("días de %s = %d, se esperaba 0", otherBusinessID, len(week))
	}
}

func TestPostgresHoursSinBusinessID(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.HoursByBusinessID(context.Background(), ""); !errors.Is(err, ErrEmptyBusinessID) {
		t.Fatalf("se esperaba ErrEmptyBusinessID, se obtuvo %v", err)
	}
}

func TestPostgresBusinessTraeElTimezone(t *testing.T) {
	repo := newPostgresRepo(t)

	b, err := repo.ByPhoneNumberID(context.Background(), testPhoneNumberID)
	if err != nil {
		t.Fatalf("ByPhoneNumberID: %v", err)
	}
	if b.Timezone == "" {
		t.Fatal("timezone vacío: el seed no llegó")
	}
	// Debe ser una zona que el sistema reconozca, no un texto cualquiera.
	if _, err := time.LoadLocation(b.Timezone); err != nil {
		t.Fatalf("timezone no cargable: %v", err)
	}
}
