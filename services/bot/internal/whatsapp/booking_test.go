package whatsapp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/booking"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
	"github.com/amtc131/kno-demo/services/bot/internal/conversation"
)

/*
 * Tests del interruptor BOOKING_CONVERSATION_ENABLED.
 *
 * En el handler el interruptor es literal: con la función apagada se le pasa
 * nil y la intención de reservar contesta el enlace externo, exactamente como
 * antes. Lo que se comprueba aquí es que encenderlo y apagarlo no cambia nada
 * más, no cómo va la conversación por dentro (eso es internal/conversation).
 */

// stubBooker imita al motor de citas: media hora, de 09:00 a 12:00.
type stubBooker struct {
	created []booking.NewAppointment
}

func (b *stubBooker) GetAvailableSlots(_ context.Context, _, _ string, date time.Time) ([]booking.Slot, error) {
	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	var slots []booking.Slot
	for minutes := 9 * 60; minutes+30 <= 12*60; minutes += 30 {
		start := day.Add(time.Duration(minutes) * time.Minute)
		slots = append(slots, booking.Slot{StartsAt: start, EndsAt: start.Add(30 * time.Minute)})
	}
	return slots, nil
}

func (b *stubBooker) CreateAppointment(_ context.Context, req booking.NewAppointment) (booking.Appointment, error) {
	b.created = append(b.created, req)
	return booking.Appointment{
		ID: "apt-stub", BusinessID: req.BusinessID, ServiceID: req.ServiceID,
		CustomerName: req.CustomerName, CustomerPhone: req.CustomerPhone,
		StartsAt: req.StartsAt, EndsAt: req.StartsAt.Add(30 * time.Minute),
		Status: booking.StatusConfirmed,
	}, nil
}

// bookableBusinesses es testBusinesses pero con la duración configurada y la
// semana abierta: lo mínimo para que se pueda reservar.
func bookableBusinesses() *business.MemoryRepository {
	week := make([]business.DayHours, 0, 7)
	for d := time.Sunday; d <= time.Saturday; d++ {
		week = append(week, business.DayHours{Weekday: d, OpensMinutes: 540, ClosesMinutes: 720})
	}

	return business.NewMemoryRepository(
		map[string]business.Business{
			testPhoneID: {
				ID: testBusinessID, Slug: testBusinessID, Name: "Yin Barber",
				BookingURL: "https://ejemplo.test/reservas",
				MapsURL:    "https://ejemplo.test/mapa",
				Timezone:   "America/Mexico_City",
			},
		},
		map[string][]business.Service{
			testBusinessID: {
				{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000,
					Duration: "30 min", DurationMinutes: 30},
			},
		},
		map[string][]business.DayHours{testBusinessID: week},
	)
}

// newBookingHandler monta el webhook con la conversación encendida o apagada.
func newBookingHandler(
	t *testing.T,
	businesses business.Repository,
	enabled bool,
) (*http.ServeMux, *fakeClient, *stubBooker) {
	t.Helper()

	booker := &stubBooker{}
	var conversations *conversation.Service
	if enabled {
		conversations = conversation.NewService(booker, conversation.NewMemoryStore(conversation.DefaultTTL), nil)
	}

	client := &fakeClient{}
	handler, err := NewHandler(
		Config{VerifyToken: testVerifyToken, AppSecret: testAppSecret},
		client,
		NewMemoryDeduplicator(DefaultDedupTTL),
		businesses,
		conversations,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)
	return mux, client, booker
}

func lastReply(t *testing.T, client *fakeClient) string {
	t.Helper()
	if len(client.calls) == 0 {
		t.Fatal("no se envió ninguna respuesta")
	}
	return client.calls[len(client.calls)-1].text
}

// --- flag apagado -----------------------------------------------------------

/*
 * Con la conversación apagada, "quiero una cita" sigue contestando el enlace
 * externo. Es la garantía de que activar el motor de citas no cambió nada.
 */
func TestBookingDesactivadoRespondeElEnlace(t *testing.T) {
	mux, client, booker := newBookingHandler(t, bookableBusinesses(), false)

	post(mux, textPayload("wamid.off.1", "quiero una cita"), "auto")

	answer := lastReply(t, client)
	if !strings.Contains(answer, "https://ejemplo.test/reservas") {
		t.Fatalf("debería contestar con el enlace externo: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Errorf("con la función apagada no debería crearse nada: %+v", booker.created)
	}
}

// Y un "1" suelto no es de nadie: sigue el camino de siempre.
func TestBookingDesactivadoNoInterceptaNumeros(t *testing.T) {
	mux, client, _ := newBookingHandler(t, bookableBusinesses(), false)

	post(mux, textPayload("wamid.off.2", "1"), "auto")

	if answer := lastReply(t, client); strings.Contains(answer, "Responde con el número") {
		t.Fatalf("sin conversación, un número no debe abrir un menú: %q", answer)
	}
}

// --- flag encendido ---------------------------------------------------------

func TestBookingActivadoAbreLaConversacion(t *testing.T) {
	mux, client, _ := newBookingHandler(t, bookableBusinesses(), true)

	post(mux, textPayload("wamid.on.1", "quiero una cita"), "auto")

	answer := lastReply(t, client)
	if strings.Contains(answer, "https://ejemplo.test/reservas") {
		t.Fatalf("con la conversación activa no debería mandar el enlace: %q", answer)
	}
	// Un solo servicio reservable: se salta ese paso y pregunta el día.
	if !strings.Contains(answer, "día") || !strings.Contains(answer, "1. ") {
		t.Fatalf("debería preguntar el día con opciones numeradas: %q", answer)
	}
}

/*
 * El paso siguiente lo atiende la conversación y no el matcher.
 *
 * Es la razón por la que el enganche va antes de fastReply: un "1" no
 * significa nada para el matcher, y dejarlo pasar rompería el flujo.
 */
func TestBookingActivadoContinuaLaConversacion(t *testing.T) {
	mux, client, _ := newBookingHandler(t, bookableBusinesses(), true)

	post(mux, textPayload("wamid.on.2", "quiero una cita"), "auto")
	post(mux, textPayload("wamid.on.3", "1"), "auto")

	answer := lastReply(t, client)
	if !strings.Contains(answer, "09:00") {
		t.Fatalf("debería ofrecer los horarios del día elegido: %q", answer)
	}
}

// El nombre del perfil de WhatsApp evita preguntarlo: el payload de prueba
// trae contacts[0].profile.name = "Cliente".
func TestBookingUsaElNombreDelPerfil(t *testing.T) {
	mux, client, booker := newBookingHandler(t, bookableBusinesses(), true)

	post(mux, textPayload("wamid.on.4", "quiero agendar"), "auto")
	post(mux, textPayload("wamid.on.5", "1"), "auto")
	post(mux, textPayload("wamid.on.6", "1"), "auto")

	confirm := lastReply(t, client)
	if !strings.Contains(confirm, "Cliente") {
		t.Fatalf("debería usar el nombre del perfil sin preguntarlo: %q", confirm)
	}
	if strings.Contains(confirm, "A nombre de quién") {
		t.Fatalf("no debería preguntar el nombre: %q", confirm)
	}

	post(mux, textPayload("wamid.on.7", "sí"), "auto")
	if len(booker.created) != 1 {
		t.Fatalf("debería haberse creado una cita, se crearon %d", len(booker.created))
	}
	got := booker.created[0]
	if got.BusinessID != testBusinessID {
		t.Errorf("la cita debería ser del negocio del webhook, es de %q", got.BusinessID)
	}
	if got.CustomerName != "Cliente" {
		t.Errorf("nombre esperado \"Cliente\", es %q", got.CustomerName)
	}
	if got.CustomerPhone != NormalizeRecipient(testFrom) {
		t.Errorf("el teléfono debería ser el de quien escribe, es %q", got.CustomerPhone)
	}
}

func TestBookingActivadoPermiteCancelar(t *testing.T) {
	mux, client, booker := newBookingHandler(t, bookableBusinesses(), true)

	post(mux, textPayload("wamid.on.8", "quiero una cita"), "auto")
	post(mux, textPayload("wamid.on.9", "cancelar"), "auto")

	if answer := lastReply(t, client); !strings.Contains(answer, "cancelé") {
		t.Fatalf("debería confirmar la cancelación: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Errorf("cancelar no debe crear citas: %+v", booker.created)
	}

	// Y tras cancelar, el bot vuelve a responder como siempre.
	post(mux, textPayload("wamid.on.10", "donde estan"), "auto")
	if answer := lastReply(t, client); !strings.Contains(answer, "https://ejemplo.test/mapa") {
		t.Fatalf("tras cancelar debería responder normal: %q", answer)
	}
}

/*
 * Con la función encendida pero un negocio que no puede reservar —el catálogo
 * de testBusinesses no tiene duration_minutes— se cae al enlace externo.
 *
 * Es la misma política que la IA: si falta el dato, se degrada al camino que ya
 * funciona en vez de improvisar.
 */
func TestBookingActivadoCaeAlEnlaceSiElNegocioNoPuedeReservar(t *testing.T) {
	mux, client, booker := newBookingHandler(t, testBusinesses(), true)

	post(mux, textPayload("wamid.on.11", "quiero una cita"), "auto")

	answer := lastReply(t, client)
	if !strings.Contains(answer, "https://ejemplo.test/reservas") {
		t.Fatalf("debería caer al enlace externo: %q", answer)
	}
	if len(booker.created) != 0 {
		t.Errorf("no debería crearse nada: %+v", booker.created)
	}
}

// Con la conversación encendida, el resto de intenciones no cambia.
func TestBookingActivadoNoAfectaOtrasIntenciones(t *testing.T) {
	mux, client, _ := newBookingHandler(t, bookableBusinesses(), true)

	post(mux, textPayload("wamid.on.12", "donde estan"), "auto")
	if answer := lastReply(t, client); !strings.Contains(answer, "https://ejemplo.test/mapa") {
		t.Fatalf("ubicación debería responder igual: %q", answer)
	}

	post(mux, textPayload("wamid.on.13", "cuanto cuesta el corte"), "auto")
	if answer := lastReply(t, client); !strings.Contains(answer, "Corte") {
		t.Fatalf("precio debería responder igual: %q", answer)
	}
}
