package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Fixture común.
 *
 * Todas las fechas son fijas y el reloj se inyecta: un test que dependiera de
 * "hoy" fallaría los domingos, que es justo el día que el negocio cierra.
 *
 * 2026-03-02 es lunes; 2026-03-01, domingo.
 */
const (
	yin   = "yin-barber"
	maria = "salon-maria"
)

func testLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatalf("no se pudo cargar la zona horaria: %v", err)
	}
	return loc
}

// newTestService monta el motor con los dos negocios de prueba y un reloj
// detenido el domingo anterior, para que ningún hueco del lunes quede en el
// pasado salvo que el test lo pida.
func newTestService(t *testing.T) (*Service, *MemoryRepository, *time.Location) {
	t.Helper()
	loc := testLocation(t)

	businesses := business.NewMemoryRepository(
		map[string]business.Business{
			"phone-yin":   {ID: yin, Slug: yin, Name: "Yin Barber", Timezone: "America/Mexico_City"},
			"phone-maria": {ID: maria, Slug: maria, Name: "Salón María", Timezone: "America/Mexico_City"},
			// Negocio sin zona horaria: no se puede situar su horario.
			"phone-sinzona": {ID: "sin-zona", Slug: "sin-zona", Name: "Sin zona"},
		},
		map[string][]business.Service{
			yin: {
				{ID: "corte", Name: "Corte", PriceCents: 10000, Duration: "30 min", DurationMinutes: 30},
				{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, Duration: "45 min", DurationMinutes: 45},
				// Sin duration_minutes: la columna existe pero está vacía.
				{ID: "sin-duracion", Name: "Servicio nuevo", PriceCents: 5000, Duration: "?"},
			},
			maria: {
				{ID: "peinado", Name: "Peinado", PriceCents: 20000, Duration: "30 min", DurationMinutes: 30},
			},
			"sin-zona": {
				{ID: "corte", Name: "Corte", PriceCents: 10000, Duration: "30 min", DurationMinutes: 30},
			},
		},
		map[string][]business.DayHours{
			yin: weekHours(8*60, 17*60),
			// Horario distinto a propósito: los slots de un negocio no pueden
			// salir del horario del otro.
			maria:      weekHours(9*60, 13*60),
			"sin-zona": weekHours(8*60, 17*60),
		},
	)

	repo := NewMemoryRepository()
	svc := NewService(businesses, repo)
	svc.now = func() time.Time {
		return time.Date(2026, 3, 1, 12, 0, 0, 0, loc)
	}

	return svc, repo, loc
}

// weekHours abre de lunes a viernes y cierra el fin de semana.
func weekHours(opens, closes int) []business.DayHours {
	week := make([]business.DayHours, 0, 7)
	for d := time.Sunday; d <= time.Saturday; d++ {
		if d == time.Sunday || d == time.Saturday {
			week = append(week, business.DayHours{Weekday: d, Closed: true})
			continue
		}
		week = append(week, business.DayHours{Weekday: d, OpensMinutes: opens, ClosesMinutes: closes})
	}
	return week
}

func monday(loc *time.Location, hour, min int) time.Time {
	return time.Date(2026, 3, 2, hour, min, 0, 0, loc)
}

func sunday(loc *time.Location, hour, min int) time.Time {
	return time.Date(2026, 3, 1, hour, min, 0, 0, loc)
}

// seed mete una cita directamente en el repositorio, saltándose las
// validaciones: sirve para preparar el estado, no para probar la creación.
func seed(t *testing.T, repo *MemoryRepository, businessID string, start time.Time, minutes int, status Status) Appointment {
	t.Helper()
	a := Appointment{
		ID:            "apt-seed-" + start.Format("1504") + "-" + businessID,
		BusinessID:    businessID,
		ServiceID:     "corte",
		CustomerName:  "Cliente",
		CustomerPhone: "5215500000000",
		StartsAt:      start,
		EndsAt:        start.Add(time.Duration(minutes) * time.Minute),
		Status:        status,
	}
	if err := repo.Create(context.Background(), a); err != nil {
		t.Fatalf("no se pudo sembrar la cita: %v", err)
	}
	return a
}

func slotStarts(slots []Slot) []string {
	out := make([]string, 0, len(slots))
	for _, s := range slots {
		out = append(out, s.StartsAt.Format("15:04"))
	}
	return out
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// --- 1. negocio cerrado -----------------------------------------------------

func TestGetAvailableSlotsBusinessClosed(t *testing.T) {
	svc, _, loc := newTestService(t)

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", sunday(loc, 0, 0))
	if err != nil {
		t.Fatalf("un día cerrado no es un error: %v", err)
	}
	if len(slots) != 0 {
		t.Fatalf("se esperaban 0 huecos el domingo, hay %d: %v", len(slots), slotStarts(slots))
	}
}

// --- 2. servicio de 30 minutos ---------------------------------------------

func TestGetAvailableSlotsThirtyMinutes(t *testing.T) {
	svc, _, loc := newTestService(t)

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	// De 08:00 a 17:00 caben 18 cortes de media hora.
	if len(slots) != 18 {
		t.Fatalf("se esperaban 18 huecos, hay %d: %v", len(slots), slotStarts(slots))
	}
	if got := slots[0].StartsAt.Format("15:04"); got != "08:00" {
		t.Errorf("el primer hueco debería ser 08:00, es %s", got)
	}
	if got := slots[len(slots)-1].StartsAt.Format("15:04"); got != "16:30" {
		t.Errorf("el último hueco debería empezar a las 16:30, empieza a las %s", got)
	}
	if got := slots[len(slots)-1].EndsAt.Format("15:04"); got != "17:00" {
		t.Errorf("el último hueco debería acabar justo al cierre, acaba a las %s", got)
	}
}

// --- 3. una cita existente elimina su hueco ---------------------------------

func TestGetAvailableSlotsExistingAppointmentRemovesSlot(t *testing.T) {
	svc, repo, loc := newTestService(t)
	seed(t, repo, yin, monday(loc, 10, 0), 30, StatusConfirmed)

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	starts := slotStarts(slots)
	if len(slots) != 17 {
		t.Fatalf("se esperaban 17 huecos, hay %d: %v", len(slots), starts)
	}
	if contains(starts, "10:00") {
		t.Errorf("el hueco de las 10:00 está ocupado y no debería ofrecerse: %v", starts)
	}
	// El de las 10:30 empieza justo cuando acaba la cita: rangos [inicio, fin).
	if !contains(starts, "10:30") {
		t.Errorf("el hueco de las 10:30 es contiguo, no solapado, y debería seguir libre: %v", starts)
	}
}

// --- 4. una cita cancelada no bloquea ---------------------------------------

func TestGetAvailableSlotsCancelledDoesNotBlock(t *testing.T) {
	svc, repo, loc := newTestService(t)
	seed(t, repo, yin, monday(loc, 10, 0), 30, StatusCancelled)

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(slots) != 18 {
		t.Fatalf("una cita cancelada no ocupa: se esperaban 18 huecos, hay %d", len(slots))
	}
	if !contains(slotStarts(slots), "10:00") {
		t.Error("el hueco de la cita cancelada debería estar libre")
	}
}

// --- 5. un servicio que terminaría después del cierre no aparece ------------

func TestGetAvailableSlotsNeverEndsAfterClosing(t *testing.T) {
	svc, _, loc := newTestService(t)

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte-moderno", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	// 540 minutos de jornada entre 45 son 12 huecos; el último empieza a las
	// 16:15 y acaba justo al cierre. Un decimotercero acabaría a las 17:45.
	if len(slots) != 12 {
		t.Fatalf("se esperaban 12 huecos de 45 min, hay %d: %v", len(slots), slotStarts(slots))
	}

	closesAt := monday(loc, 17, 0)
	for _, s := range slots {
		if s.EndsAt.After(closesAt) {
			t.Errorf("el hueco de las %s acaba a las %s, después del cierre",
				s.StartsAt.Format("15:04"), s.EndsAt.Format("15:04"))
		}
	}
	if got := slots[len(slots)-1].StartsAt.Format("15:04"); got != "16:15" {
		t.Errorf("el último hueco debería empezar a las 16:15, empieza a las %s", got)
	}
}

// --- 6. creación correcta ---------------------------------------------------

func TestCreateAppointment(t *testing.T) {
	svc, _, loc := newTestService(t)

	got, err := svc.CreateAppointment(context.Background(), NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0),
		Notes:         "primera vez",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if got.ID == "" {
		t.Error("la cita debería tener id generado")
	}
	if got.Status != StatusConfirmed {
		t.Errorf("una cita nace confirmada, no %q", got.Status)
	}
	// El fin no se recibe: sale de la duración real del servicio.
	if want := monday(loc, 9, 30); !got.EndsAt.Equal(want) {
		t.Errorf("el fin debería calcularse a los 30 min (%s), es %s", want, got.EndsAt)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Error("la cita debería llevar marcas de tiempo")
	}

	// Y queda recuperable por su negocio.
	stored, err := svc.GetAppointment(context.Background(), yin, got.ID)
	if err != nil {
		t.Fatalf("la cita creada debería poder leerse: %v", err)
	}
	if stored.CustomerName != "Ana" || stored.Notes != "primera vez" {
		t.Errorf("los datos del cliente no se guardaron: %+v", stored)
	}
}

// --- 7. doble reserva rechazada ---------------------------------------------

func TestCreateAppointmentRejectsDoubleBooking(t *testing.T) {
	svc, _, loc := newTestService(t)
	req := NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0),
	}

	if _, err := svc.CreateAppointment(context.Background(), req); err != nil {
		t.Fatalf("la primera cita debería entrar: %v", err)
	}

	req.CustomerName = "Beto"
	req.CustomerPhone = "5215500000002"
	if _, err := svc.CreateAppointment(context.Background(), req); !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("la segunda cita debería chocar con ErrSlotTaken, dio: %v", err)
	}
}

// Solape parcial: no hace falta que coincidan las horas exactas para chocar.
func TestCreateAppointmentRejectsPartialOverlap(t *testing.T) {
	svc, repo, loc := newTestService(t)
	seed(t, repo, yin, monday(loc, 9, 15), 30, StatusConfirmed)

	_, err := svc.CreateAppointment(context.Background(), NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0), // 09:00-09:30 pisa 09:15-09:45
	})
	if !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("un solape parcial debería dar ErrSlotTaken, dio: %v", err)
	}
}

/*
 * La carrera de verdad: otra reserva entra entre la lectura de disponibilidad y
 * el INSERT. El hook simula lo que en PostgreSQL hace la restricción de
 * exclusión, que es lo único que protege este caso.
 */
func TestCreateAppointmentRejectsConcurrentBooking(t *testing.T) {
	svc, repo, loc := newTestService(t)
	start := monday(loc, 9, 0)

	repo.BeforeCreate = func() {
		// Esta reserva "llega a la vez": ya pasó su propia comprobación de
		// disponibilidad y se está insertando.
		repo.byBusiness[yin] = append(repo.byBusiness[yin], Appointment{
			ID: "apt-carrera", BusinessID: yin, ServiceID: "corte",
			StartsAt: start, EndsAt: start.Add(30 * time.Minute),
			Status: StatusConfirmed,
		})
	}

	_, err := svc.CreateAppointment(context.Background(), NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      start,
	})
	if !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("la reserva concurrente debería perder con ErrSlotTaken, dio: %v", err)
	}
}

// --- 8. cancelar libera disponibilidad --------------------------------------

func TestCancelAppointmentFreesSlot(t *testing.T) {
	svc, _, loc := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateAppointment(ctx, NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0),
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	slots, _ := svc.GetAvailableSlots(ctx, yin, "corte", monday(loc, 0, 0))
	if contains(slotStarts(slots), "09:00") {
		t.Fatal("con la cita viva, las 09:00 no deberían ofrecerse")
	}

	if err := svc.CancelAppointment(ctx, yin, created.ID); err != nil {
		t.Fatalf("la cancelación debería funcionar: %v", err)
	}

	slots, _ = svc.GetAvailableSlots(ctx, yin, "corte", monday(loc, 0, 0))
	if !contains(slotStarts(slots), "09:00") {
		t.Error("tras cancelar, las 09:00 deberían volver a estar libres")
	}

	// La cita sigue existiendo: cancelar no borra.
	stored, err := svc.GetAppointment(ctx, yin, created.ID)
	if err != nil {
		t.Fatalf("la cita cancelada debería seguir existiendo: %v", err)
	}
	if stored.Status != StatusCancelled {
		t.Errorf("el estado debería ser cancelled, es %q", stored.Status)
	}

	// Y el hueco se puede volver a reservar.
	if _, err := svc.CreateAppointment(ctx, NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Beto",
		CustomerPhone: "5215500000002",
		StartsAt:      monday(loc, 9, 0),
	}); err != nil {
		t.Errorf("el hueco liberado debería aceptar otra cita: %v", err)
	}
}

// Cancelar dos veces no es un error: el estado final es el mismo.
func TestCancelAppointmentIsIdempotent(t *testing.T) {
	svc, repo, loc := newTestService(t)
	a := seed(t, repo, yin, monday(loc, 9, 0), 30, StatusConfirmed)

	for i := 0; i < 2; i++ {
		if err := svc.CancelAppointment(context.Background(), yin, a.ID); err != nil {
			t.Fatalf("cancelación %d fallida: %v", i+1, err)
		}
	}
}

// --- 9. servicio de otro negocio --------------------------------------------

func TestServiceFromAnotherBusinessRejected(t *testing.T) {
	svc, _, loc := newTestService(t)
	ctx := context.Background()

	// "peinado" existe, pero en salon-maria.
	if _, err := svc.GetAvailableSlots(ctx, yin, "peinado", monday(loc, 0, 0)); !errors.Is(err, ErrUnknownService) {
		t.Errorf("un servicio ajeno debería dar ErrUnknownService, dio: %v", err)
	}

	_, err := svc.CreateAppointment(ctx, NewAppointment{
		BusinessID:    yin,
		ServiceID:     "peinado",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0),
	})
	if !errors.Is(err, ErrUnknownService) {
		t.Errorf("no se debería poder reservar un servicio ajeno: %v", err)
	}
}

// --- 10. aislamiento multi-tenant -------------------------------------------

func TestMultiTenantIsolation(t *testing.T) {
	svc, _, loc := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateAppointment(ctx, NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Ana",
		CustomerPhone: "5215500000001",
		StartsAt:      monday(loc, 9, 0),
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	// Con el id correcto pero el negocio equivocado, la cita no existe.
	if _, err := svc.GetAppointment(ctx, maria, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("otro negocio no debería poder leer la cita: %v", err)
	}
	if err := svc.CancelAppointment(ctx, maria, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("otro negocio no debería poder cancelar la cita: %v", err)
	}

	// Y la cita sigue confirmada tras el intento.
	stored, err := svc.GetAppointment(ctx, yin, created.ID)
	if err != nil {
		t.Fatalf("la cita debería seguir ahí: %v", err)
	}
	if stored.Status != StatusConfirmed {
		t.Errorf("un negocio ajeno alteró el estado: %q", stored.Status)
	}

	// La ocupación de un negocio no afecta a la disponibilidad del otro, que
	// además tiene su propio horario (09:00-13:00 = 8 huecos de 30 min).
	slots, err := svc.GetAvailableSlots(ctx, maria, "peinado", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(slots) != 8 {
		t.Fatalf("salon-maria debería tener 8 huecos propios, tiene %d: %v", len(slots), slotStarts(slots))
	}
	if !contains(slotStarts(slots), "09:00") {
		t.Error("la cita de yin-barber no debería ocupar las 09:00 de salon-maria")
	}
}

func TestEmptyBusinessIDRejected(t *testing.T) {
	svc, _, loc := newTestService(t)
	ctx := context.Background()

	if _, err := svc.GetAvailableSlots(ctx, "", "corte", monday(loc, 0, 0)); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se calcula disponibilidad: %v", err)
	}
	if err := svc.CancelAppointment(ctx, "", "apt-1"); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se cancela: %v", err)
	}
	if _, err := svc.GetAppointment(ctx, "", "apt-1"); !errors.Is(err, ErrEmptyBusinessID) {
		t.Errorf("sin negocio no se lee: %v", err)
	}
}

// --- casos de borde detectados durante la implementación --------------------

// Un hueco que ya empezó no se ofrece, aunque el negocio siga abierto.
func TestGetAvailableSlotsSkipsPastSlots(t *testing.T) {
	svc, _, loc := newTestService(t)
	svc.now = func() time.Time { return monday(loc, 12, 10) }

	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", monday(loc, 0, 0))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	starts := slotStarts(slots)
	if contains(starts, "12:00") {
		t.Errorf("las 12:00 ya pasaron y no deberían ofrecerse: %v", starts)
	}
	if !contains(starts, "12:30") {
		t.Errorf("las 12:30 siguen siendo futuras y deberían ofrecerse: %v", starts)
	}
}

func TestCreateAppointmentValidations(t *testing.T) {
	_, _, loc := newTestService(t)

	cases := []struct {
		name string
		req  NewAppointment
		want error
	}{
		{
			name: "sin nombre ni teléfono",
			req:  NewAppointment{BusinessID: yin, ServiceID: "corte", StartsAt: monday(loc, 9, 0)},
			want: ErrMissingCustomer,
		},
		{
			name: "sin hora de inicio",
			req:  NewAppointment{BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555"},
			want: ErrInvalidStart,
		},
		{
			name: "en el pasado",
			req: NewAppointment{BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: time.Date(2026, 2, 23, 9, 0, 0, 0, loc)},
			want: ErrInvalidStart,
		},
		{
			name: "antes de abrir",
			req: NewAppointment{BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 7, 30)},
			want: ErrOutsideBusinessHours,
		},
		{
			name: "terminaría después del cierre",
			req: NewAppointment{BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 16, 45)},
			want: ErrOutsideBusinessHours,
		},
		{
			name: "día cerrado",
			req: NewAppointment{BusinessID: yin, ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: sunday(loc, 10, 0)},
			want: ErrBusinessClosed,
		},
		{
			name: "servicio sin duración configurada",
			req: NewAppointment{BusinessID: yin, ServiceID: "sin-duracion", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 9, 0)},
			want: ErrServiceWithoutDuration,
		},
		{
			name: "negocio sin zona horaria",
			req: NewAppointment{BusinessID: "sin-zona", ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 9, 0)},
			want: ErrNoTimezone,
		},
		{
			name: "negocio inexistente",
			req: NewAppointment{BusinessID: "no-existe", ServiceID: "corte", CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 9, 0)},
			want: business.ErrNotFound,
		},
		{
			name: "sin servicio",
			req: NewAppointment{BusinessID: yin, CustomerName: "Ana", CustomerPhone: "555",
				StartsAt: monday(loc, 9, 0)},
			want: ErrUnknownService,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Un servicio nuevo por caso: ninguna validación debe depender del
			// estado que dejó el anterior.
			svc, _, _ := newTestService(t)
			if _, err := svc.CreateAppointment(context.Background(), tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("se esperaba %v, se obtuvo %v", tc.want, err)
			}
		})
	}
}

// Una cita pegada a otra, sin solaparse, sí entra: el rango es [inicio, fin).
func TestCreateAppointmentAdjacentIsAllowed(t *testing.T) {
	svc, repo, loc := newTestService(t)
	seed(t, repo, yin, monday(loc, 9, 0), 30, StatusConfirmed)

	if _, err := svc.CreateAppointment(context.Background(), NewAppointment{
		BusinessID:    yin,
		ServiceID:     "corte",
		CustomerName:  "Beto",
		CustomerPhone: "5215500000002",
		StartsAt:      monday(loc, 9, 30),
	}); err != nil {
		t.Fatalf("una cita contigua no se solapa y debería entrar: %v", err)
	}
}

// El servicio sin duración tampoco puede ofrecer huecos.
func TestGetAvailableSlotsServiceWithoutDuration(t *testing.T) {
	svc, _, loc := newTestService(t)

	if _, err := svc.GetAvailableSlots(context.Background(), yin, "sin-duracion", monday(loc, 0, 0)); !errors.Is(err, ErrServiceWithoutDuration) {
		t.Fatalf("se esperaba ErrServiceWithoutDuration, se obtuvo: %v", err)
	}
}

/*
 * La fecha se lee en la zona del negocio, no en la del que pregunta.
 *
 * Las 03:00 UTC del martes son todavía las 21:00 del lunes en Ciudad de México:
 * quien pregunte con ese instante debe recibir los huecos del lunes.
 */
func TestGetAvailableSlotsUsesBusinessTimezone(t *testing.T) {
	svc, _, loc := newTestService(t)

	utcInstant := time.Date(2026, 3, 3, 3, 0, 0, 0, time.UTC)
	slots, err := svc.GetAvailableSlots(context.Background(), yin, "corte", utcInstant)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(slots) == 0 {
		t.Fatal("debería haber huecos: en la zona del negocio sigue siendo lunes")
	}
	if got := slots[0].StartsAt.In(loc).Format("2006-01-02 15:04"); got != "2026-03-02 08:00" {
		t.Errorf("los huecos deberían ser los del lunes en hora local, el primero es %s", got)
	}
}
