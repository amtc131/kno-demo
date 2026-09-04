package booking

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

/*
 * Tests de integración del repositorio de citas.
 *
 * Misma estrategia que business/postgres_test.go: sin TEST_DATABASE_URL el test
 * se salta, para que `go test ./...` siga siendo ejecutable sin PostgreSQL.
 *
 * Lo que solo se puede comprobar aquí es la restricción appointments_sin_solape:
 * el repositorio en memoria imita la regla, pero la garantía bajo concurrencia
 * la da la base y hay que verla fallar de verdad.
 */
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

// pgAppointment construye una cita de prueba en un futuro lejano, para no
// chocar con datos reales que pudiera haber en la base de pruebas.
func pgAppointment(t *testing.T, id string, start time.Time, minutes int, status Status) Appointment {
	t.Helper()
	now := time.Now().UTC()
	return Appointment{
		ID:            id,
		BusinessID:    "yin-barber",
		ServiceID:     "corte",
		CustomerName:  "Test " + id,
		CustomerPhone: "5215500000000",
		StartsAt:      start,
		EndsAt:        start.Add(time.Duration(minutes) * time.Minute),
		Status:        status,
		Notes:         "creada por el test",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// cleanup borra las filas del test. Es el único sitio del paquete que hace
// DELETE: en producción cancelar es cambiar el estado, no borrar.
func cleanup(t *testing.T, repo *PostgresRepository, ids ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = repo.pool.Exec(context.Background(),
				`DELETE FROM appointments WHERE business_id = $1 AND id = $2`, "yin-barber", id)
		}
	})
}

func TestPostgresCreateAndRead(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 400).Truncate(time.Hour)
	a := pgAppointment(t, "apt-test-crear", start, 30, StatusConfirmed)
	cleanup(t, repo, a.ID)

	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("no se pudo crear la cita: %v", err)
	}

	got, err := repo.ByID(ctx, a.BusinessID, a.ID)
	if err != nil {
		t.Fatalf("no se pudo leer la cita: %v", err)
	}
	if got.CustomerName != a.CustomerName || got.Status != StatusConfirmed {
		t.Errorf("la cita leída no coincide: %+v", got)
	}
	if !got.StartsAt.Equal(a.StartsAt) || !got.EndsAt.Equal(a.EndsAt) {
		t.Errorf("el rango no se guardó igual: %s-%s", got.StartsAt, got.EndsAt)
	}
}

// Con el id correcto pero otro negocio, la cita no existe.
func TestPostgresTenantIsolation(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 401).Truncate(time.Hour)
	a := pgAppointment(t, "apt-test-tenant", start, 30, StatusConfirmed)
	cleanup(t, repo, a.ID)

	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("no se pudo crear la cita: %v", err)
	}

	if _, err := repo.ByID(ctx, "salon-maria", a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("otro negocio no debería leer la cita: %v", err)
	}
	if err := repo.Cancel(ctx, "salon-maria", a.ID, time.Now().UTC()); !errors.Is(err, ErrNotFound) {
		t.Errorf("otro negocio no debería cancelar la cita: %v", err)
	}

	got, err := repo.ByID(ctx, a.BusinessID, a.ID)
	if err != nil {
		t.Fatalf("la cita debería seguir ahí: %v", err)
	}
	if got.Status != StatusConfirmed {
		t.Errorf("un negocio ajeno alteró el estado: %q", got.Status)
	}
}

/*
 * La restricción de exclusión en acción.
 *
 * Este es el test que justifica la decisión de diseño: sin appointments_sin_solape,
 * las dos inserciones entrarían y el negocio tendría dos clientes a la misma hora.
 */
func TestPostgresRejectsOverlap(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 402).Truncate(time.Hour)
	first := pgAppointment(t, "apt-test-solape-1", start, 30, StatusConfirmed)
	second := pgAppointment(t, "apt-test-solape-2", start.Add(15*time.Minute), 30, StatusConfirmed)
	adjacent := pgAppointment(t, "apt-test-solape-3", start.Add(30*time.Minute), 30, StatusConfirmed)
	cleanup(t, repo, first.ID, second.ID, adjacent.ID)

	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("la primera cita debería entrar: %v", err)
	}
	if err := repo.Create(ctx, second); !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("el solape parcial debería dar ErrSlotTaken, dio: %v", err)
	}
	// Contigua, no solapada: el rango es '[)' y esta sí entra.
	if err := repo.Create(ctx, adjacent); err != nil {
		t.Errorf("una cita contigua debería entrar: %v", err)
	}
}

/*
 * Dos reservas idénticas lanzadas a la vez contra la base real.
 *
 * Exactamente una debe entrar. Es la comprobación de que no hace falta ni
 * transacción explícita ni bloqueo de aplicación.
 */
func TestPostgresConcurrentCreateOnlyOneWins(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 403).Truncate(time.Hour)
	ids := []string{"apt-test-carrera-1", "apt-test-carrera-2"}
	cleanup(t, repo, ids...)

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			err := repo.Create(ctx, pgAppointment(t, id, start, 30, StatusConfirmed))
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}(id)
	}
	wg.Wait()

	var won, lost int
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case errors.Is(err, ErrSlotTaken):
			lost++
		default:
			t.Errorf("error inesperado en la carrera: %v", err)
		}
	}
	if won != 1 || lost != 1 {
		t.Fatalf("exactamente una reserva debía ganar: ganaron %d, perdieron %d", won, lost)
	}
}

// Cancelar saca la cita del índice parcial y el hueco vuelve a estar libre.
func TestPostgresCancelFreesSlot(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 404).Truncate(time.Hour)
	first := pgAppointment(t, "apt-test-cancel-1", start, 30, StatusConfirmed)
	second := pgAppointment(t, "apt-test-cancel-2", start, 30, StatusConfirmed)
	cleanup(t, repo, first.ID, second.ID)

	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("la primera cita debería entrar: %v", err)
	}
	if err := repo.Create(ctx, second); !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("el hueco está ocupado: %v", err)
	}

	if err := repo.Cancel(ctx, first.BusinessID, first.ID, time.Now().UTC()); err != nil {
		t.Fatalf("no se pudo cancelar: %v", err)
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Errorf("tras cancelar, el hueco debería aceptar otra cita: %v", err)
	}

	// La cancelada sigue existiendo: no se borró.
	got, err := repo.ByID(ctx, first.BusinessID, first.ID)
	if err != nil {
		t.Fatalf("la cita cancelada debería seguir existiendo: %v", err)
	}
	if got.Status != StatusCancelled {
		t.Errorf("el estado debería ser cancelled, es %q", got.Status)
	}
}

// ListInRange usa criterio de solape, no de "empieza dentro".
func TestPostgresListInRangeOverlaps(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	start := time.Now().UTC().AddDate(0, 0, 405).Truncate(time.Hour)
	a := pgAppointment(t, "apt-test-rango", start, 60, StatusConfirmed)
	cleanup(t, repo, a.ID)

	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("no se pudo crear la cita: %v", err)
	}

	// Ventana que empieza a mitad de la cita: la cita empezó antes, pero sigue
	// viva dentro y debe aparecer.
	from := start.Add(30 * time.Minute)
	list, err := repo.ListInRange(ctx, a.BusinessID, from, from.Add(15*time.Minute))
	if err != nil {
		t.Fatalf("consulta fallida: %v", err)
	}
	if len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("la cita solapada debería aparecer, se obtuvo %d filas", len(list))
	}

	// Ventana posterior al fin: no debe aparecer.
	after := start.Add(2 * time.Hour)
	list, err = repo.ListInRange(ctx, a.BusinessID, after, after.Add(time.Hour))
	if err != nil {
		t.Fatalf("consulta fallida: %v", err)
	}
	for _, got := range list {
		if got.ID == a.ID {
			t.Error("la cita no solapa esa ventana y no debería aparecer")
		}
	}
}

func TestPostgresEmptyBusinessIDRejected(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if _, err := repo.ByID(ctx, "", "apt-1"); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se lee: %v", err)
	}
	if _, err := repo.ListInRange(ctx, "", time.Now(), time.Now().Add(time.Hour)); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se lista: %v", err)
	}
	if err := repo.Cancel(ctx, "", "apt-1", time.Now()); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se cancela: %v", err)
	}
}
