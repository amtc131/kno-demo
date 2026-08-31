package auth

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newPostgresRepo limpia usuarios (las sesiones y membresías caen en cascada) y
// devuelve el repositorio. Sin TEST_DATABASE_URL el test se salta.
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
		if _, err := pool.Exec(context.Background(), `DELETE FROM users`); err != nil {
			t.Fatalf("no se pudo limpiar users: %v", err)
		}
	}
	clean()
	t.Cleanup(clean)

	return NewPostgresRepository(pool)
}

func pgUser(id, email string) User {
	return User{ID: id, Email: NormalizeEmail(email), PasswordHash: "$2a$04$hash", Active: true}
}

func TestPostgresCreateUserYLectura(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	want := pgUser("usr-1", "dueno@yin-barber.mx")
	if err := repo.CreateUser(ctx, want); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	byEmail, err := repo.UserByEmail(ctx, "dueno@yin-barber.mx")
	if err != nil {
		t.Fatalf("UserByEmail: %v", err)
	}
	if byEmail.ID != want.ID || !byEmail.Active {
		t.Errorf("usuario inesperado: %+v", byEmail)
	}
	if byEmail.CreatedAt.IsZero() || byEmail.UpdatedAt.IsZero() {
		t.Error("las marcas de tiempo vinieron vacías")
	}

	byID, err := repo.UserByID(ctx, want.ID)
	if err != nil || byID.Email != want.Email {
		t.Errorf("UserByID devolvió %+v (%v)", byID, err)
	}
}

// El índice único es sobre lower(email): dos capitalizaciones son el mismo email.
func TestPostgresEmailUnicoSinDistinguirMayusculas(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.CreateUser(ctx, pgUser("usr-1", "dueno@yin-barber.mx")); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	err := repo.CreateUser(ctx, User{
		ID: "usr-2", Email: "DUENO@YIN-BARBER.MX", PasswordHash: "$2a$04$hash", Active: true,
	})
	if !errors.Is(err, ErrUserExists) {
		t.Fatalf("se esperaba ErrUserExists, se obtuvo %v", err)
	}

	// Y la búsqueda tampoco distingue.
	if _, err := repo.UserByEmail(ctx, "Dueno@Yin-Barber.MX"); err != nil {
		t.Errorf("UserByEmail con otra capitalización: %v", err)
	}
}

func TestPostgresUsuarioInexistente(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.UserByEmail(context.Background(), "nadie@example.com"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestPostgresMembresiasConDatosDelNegocio(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.CreateUser(ctx, pgUser("usr-1", "dueno@yin-barber.mx")); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := repo.CreateMembership(ctx, "yin-barber", "usr-1", RoleOwner); err != nil {
		t.Fatalf("CreateMembership: %v", err)
	}

	memberships, err := repo.MembershipsByUser(ctx, "usr-1")
	if err != nil {
		t.Fatalf("MembershipsByUser: %v", err)
	}
	if len(memberships) != 1 {
		t.Fatalf("len = %d, se esperaba 1", len(memberships))
	}
	// El JOIN con businesses trae slug y nombre reales.
	if memberships[0].BusinessSlug != "yin-barber" || memberships[0].BusinessName == "" {
		t.Errorf("membresía incompleta: %+v", memberships[0])
	}
	if memberships[0].Role != RoleOwner {
		t.Errorf("rol = %q", memberships[0].Role)
	}
}

func TestPostgresNoSeVenMembresiasAjenas(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	for _, c := range []struct{ id, email, business string }{
		{"usr-1", "dueno@yin-barber.mx", "yin-barber"},
		{"usr-2", "otro@salon-maria.mx", "salon-maria"},
	} {
		if err := repo.CreateUser(ctx, pgUser(c.id, c.email)); err != nil {
			t.Fatalf("CreateUser(%s): %v", c.id, err)
		}
		if err := repo.CreateMembership(ctx, c.business, c.id, RoleOwner); err != nil {
			t.Fatalf("CreateMembership(%s): %v", c.id, err)
		}
	}

	yin, err := repo.MembershipsByUser(ctx, "usr-1")
	if err != nil {
		t.Fatalf("MembershipsByUser: %v", err)
	}
	if len(yin) != 1 || yin[0].BusinessID != "yin-barber" {
		t.Fatalf("el usuario vio membresías ajenas: %+v", yin)
	}
}

func TestPostgresMembresiaDeNegocioInexistente(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.CreateUser(ctx, pgUser("usr-1", "dueno@yin-barber.mx")); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	err := repo.CreateMembership(ctx, "negocio-fantasma", "usr-1", RoleOwner)
	if !errors.Is(err, ErrUnknownBusiness) {
		t.Fatalf("se esperaba ErrUnknownBusiness, se obtuvo %v", err)
	}
}

func TestPostgresCicloDeSesion(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	if err := repo.CreateUser(ctx, pgUser("usr-1", "dueno@yin-barber.mx")); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	session := Session{
		ID:        "sesion-hash",
		UserID:    "usr-1",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	got, err := repo.SessionByID(ctx, session.ID)
	if err != nil {
		t.Fatalf("SessionByID: %v", err)
	}
	if got.UserID != "usr-1" || got.ExpiresAt.IsZero() {
		t.Errorf("sesión inesperada: %+v", got)
	}

	if err := repo.DeleteSession(ctx, session.ID); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, err := repo.SessionByID(ctx, session.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("la sesión seguía viva: %v", err)
	}
}

func TestPostgresSesionInexistente(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.SessionByID(context.Background(), "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}
