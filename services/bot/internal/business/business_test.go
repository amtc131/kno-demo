package business

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	testPhoneNumberID = "1356378820884738"
	testBusinessID    = "yin-barber"
	otherBusinessID   = "salon-maria"
)

func newTestRepo() *MemoryRepository {
	return NewMemoryRepository(
		map[string]Business{
			testPhoneNumberID: {
				ID: testBusinessID, Slug: "yin-barber", Name: "Yin Barber",
				BookingURL: "https://ejemplo.test/reservas",
				MapsURL:    "https://ejemplo.test/mapa",
			},
		},
		map[string][]Service{
			testBusinessID: {
				{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, Duration: "30 min"},
				{ID: "corte-barba", Name: "Servicio de barba y corte", PriceCents: 18000, Duration: "1 h"},
			},
			otherBusinessID: {
				{ID: "tinte", Name: "Tinte", PriceCents: 45000, Duration: "2 h"},
			},
		},
		map[string][]DayHours{
			testBusinessID: {
				{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020},
				{Weekday: time.Sunday, Closed: true},
			},
			otherBusinessID: {
				{Weekday: time.Saturday, OpensMinutes: 600, ClosesMinutes: 1200},
			},
		},
	)
}

func TestByPhoneNumberIDConocido(t *testing.T) {
	repo := newTestRepo()

	b, err := repo.ByPhoneNumberID(context.Background(), testPhoneNumberID)
	if err != nil {
		t.Fatalf("ByPhoneNumberID devolvió error: %v", err)
	}
	if b.ID != testBusinessID {
		t.Errorf("ID = %q, se esperaba %q", b.ID, testBusinessID)
	}
	if b.Slug == "" || b.Name == "" {
		t.Errorf("faltan campos en el negocio: %+v", b)
	}
}

// Un número que no está asociado a ningún negocio no debe caer en uno por
// defecto: es la garantía de que no se responde en nombre de otro tenant.
func TestByPhoneNumberIDDesconocido(t *testing.T) {
	repo := newTestRepo()

	b, err := repo.ByPhoneNumberID(context.Background(), "999999999999999")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
	if b.ID != "" {
		t.Errorf("no debería devolverse negocio alguno, llegó %q", b.ID)
	}
}

func TestByPhoneNumberIDVacio(t *testing.T) {
	repo := newTestRepo()

	if _, err := repo.ByPhoneNumberID(context.Background(), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestServicesByBusinessID(t *testing.T) {
	repo := newTestRepo()

	list, err := repo.ServicesByBusinessID(context.Background(), testBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID devolvió error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("servicios = %d, se esperaban 2", len(list))
	}
	if list[0].Name == "" || list[0].Duration == "" || list[0].PriceCents == 0 {
		t.Errorf("servicio incompleto: %+v", list[0])
	}
}

// El aislamiento es la razón de ser de este paquete: el catálogo de un negocio
// no puede contener nada de otro.
func TestServicesByBusinessIDNoMezclaNegocios(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	yin, err := repo.ServicesByBusinessID(ctx, testBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID(%s): %v", testBusinessID, err)
	}
	maria, err := repo.ServicesByBusinessID(ctx, otherBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID(%s): %v", otherBusinessID, err)
	}

	for _, s := range yin {
		for _, other := range maria {
			if s.ID == other.ID {
				t.Fatalf("el servicio %q aparece en los dos negocios", s.ID)
			}
		}
	}
	if len(maria) != 1 {
		t.Errorf("servicios de %s = %d, se esperaba 1", otherBusinessID, len(maria))
	}
}

func TestServicesByBusinessIDVacioEsError(t *testing.T) {
	repo := newTestRepo()

	list, err := repo.ServicesByBusinessID(context.Background(), "")
	if !errors.Is(err, ErrEmptyBusinessID) {
		t.Fatalf("se esperaba ErrEmptyBusinessID, se obtuvo %v", err)
	}
	if list != nil {
		t.Errorf("sin negocio no debe devolverse catálogo alguno, llegaron %d", len(list))
	}
}

func TestServicesByBusinessIDDesconocidoNoEsError(t *testing.T) {
	repo := newTestRepo()

	list, err := repo.ServicesByBusinessID(context.Background(), "no-existe")
	if err != nil {
		t.Fatalf("un negocio sin servicios no es un error: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("servicios = %d, se esperaba 0", len(list))
	}
}

// La copia al construir evita que quien pasó los datos pueda mutarlos después.
func TestMemoryRepositoryCopiaLosDatos(t *testing.T) {
	services := map[string][]Service{
		testBusinessID: {{ID: "corte", Name: "Corte", PriceCents: 10000, Duration: "30 min"}},
	}
	repo := NewMemoryRepository(map[string]Business{}, services, nil)

	services[testBusinessID][0].Name = "Cambiado desde fuera"

	list, err := repo.ServicesByBusinessID(context.Background(), testBusinessID)
	if err != nil {
		t.Fatalf("ServicesByBusinessID: %v", err)
	}
	if list[0].Name != "Corte" {
		t.Fatalf("el repositorio se mutó desde fuera: %q", list[0].Name)
	}
}

func TestHoursByBusinessID(t *testing.T) {
	repo := newTestRepo()

	week, err := repo.HoursByBusinessID(context.Background(), testBusinessID)
	if err != nil {
		t.Fatalf("HoursByBusinessID devolvió error: %v", err)
	}
	if len(week) != 2 {
		t.Fatalf("días = %d, se esperaban 2", len(week))
	}
}

// El horario es tan tenant-scoped como el catálogo: el de un negocio no puede
// contener días de otro.
func TestHoursByBusinessIDNoMezclaNegocios(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	yin, err := repo.HoursByBusinessID(ctx, testBusinessID)
	if err != nil {
		t.Fatalf("HoursByBusinessID(%s): %v", testBusinessID, err)
	}
	maria, err := repo.HoursByBusinessID(ctx, otherBusinessID)
	if err != nil {
		t.Fatalf("HoursByBusinessID(%s): %v", otherBusinessID, err)
	}

	if len(maria) != 1 || maria[0].Weekday != time.Saturday {
		t.Fatalf("el horario de %s no es el suyo: %+v", otherBusinessID, maria)
	}
	for _, d := range yin {
		if d.Weekday == time.Saturday {
			t.Fatalf("se coló el sábado de %s en %s", otherBusinessID, testBusinessID)
		}
	}
}

func TestHoursByBusinessIDVacioEsError(t *testing.T) {
	repo := newTestRepo()

	if _, err := repo.HoursByBusinessID(context.Background(), ""); !errors.Is(err, ErrEmptyBusinessID) {
		t.Fatalf("se esperaba ErrEmptyBusinessID, se obtuvo %v", err)
	}
}

func TestByPhoneNumberIDDevuelveLosEnlaces(t *testing.T) {
	repo := newTestRepo()

	b, err := repo.ByPhoneNumberID(context.Background(), testPhoneNumberID)
	if err != nil {
		t.Fatalf("ByPhoneNumberID: %v", err)
	}
	if b.BookingURL == "" || b.MapsURL == "" {
		t.Fatalf("faltan los enlaces del negocio: %+v", b)
	}
}
