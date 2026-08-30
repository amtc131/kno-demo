// Package messaging expone el bot por HTTP.
package messaging

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/httpx"
)

// maxBodyBytes acota el cuerpo de la petición: sin límite, cualquier cliente
// puede agotar la memoria del servicio.
const maxBodyBytes = 32 << 10

// Handler atiende los mensajes entrantes. Todavía no hay ningún canal real
// conectado (WhatsApp llega después); la ruta de prueba ejercita el flujo
// completo: HTTP → proveedor de IA → evento publicado.
type Handler struct {
	provider  ai.Provider
	publisher events.Publisher
	logger    *slog.Logger
}

func NewHandler(provider ai.Provider, publisher events.Publisher, logger *slog.Logger) *Handler {
	return &Handler{provider: provider, publisher: publisher, logger: logger}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/messages/test", h.testMessage)
}

type testRequest struct {
	BusinessID string `json:"businessId"`
	From       string `json:"from"`
	Text       string `json:"text"`
}

type testResponse struct {
	BusinessID string      `json:"businessId"`
	Reply      ai.Response `json:"reply"`
	EventID    string      `json:"eventId"`
}

func (h *Handler) testMessage(w http.ResponseWriter, r *http.Request) {
	var req testRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "el cuerpo debe ser JSON válido")
		return
	}

	// El businessId es la frontera del tenant: sin él no se procesa nada.
	if req.BusinessID == "" {
		httpx.Error(w, http.StatusBadRequest, "missing_business_id", "businessId es obligatorio")
		return
	}

	reply, err := h.provider.Reply(r.Context(), ai.Request{
		BusinessID: req.BusinessID,
		From:       req.From,
		Text:       req.Text,
	})
	if errors.Is(err, ai.ErrMissingBusinessID) {
		httpx.Error(w, http.StatusBadRequest, "missing_business_id", "businessId es obligatorio")
		return
	}
	if err != nil {
		h.logger.Error("el proveedor de IA falló",
			slog.String("business_id", req.BusinessID),
			slog.String("provider", h.provider.Name()),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusBadGateway, "provider_error", "no se pudo generar la respuesta")
		return
	}

	event, err := events.New(events.TypeMessageReceived, req.BusinessID, map[string]string{
		"from":     req.From,
		"text":     req.Text,
		"provider": h.provider.Name(),
	})
	if err != nil {
		h.logger.Error("no se pudo construir el evento", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo registrar el mensaje")
		return
	}

	// Publicar es best-effort: que el bus falle no debe tumbar la respuesta al
	// cliente. Cuando exista Kafka, aquí entra el reintento o la outbox.
	if err := h.publisher.Publish(r.Context(), event); err != nil {
		h.logger.Warn("no se pudo publicar el evento",
			slog.String("event_id", event.ID),
			slog.String("error", err.Error()),
		)
	}

	httpx.JSON(w, http.StatusOK, testResponse{
		BusinessID: req.BusinessID,
		Reply:      reply,
		EventID:    event.ID,
	})
}
