package messaging

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/bot/internal/ai"
)

// recordingPublisher guarda lo publicado para poder afirmar sobre el tenant.
type recordingPublisher struct{ published []events.Event }

func (p *recordingPublisher) Publish(_ context.Context, e events.Event) error {
	p.published = append(p.published, e)
	return nil
}

func (p *recordingPublisher) Close() error { return nil }

func newTestHandler() (*http.ServeMux, *recordingPublisher) {
	pub := &recordingPublisher{}
	mux := http.NewServeMux()
	NewHandler(ai.NewMockProvider(), pub, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)
	return mux, pub
}

func post(mux *http.ServeMux, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/messages/test", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestTestMessageRespondeYPublicaEvento(t *testing.T) {
	mux, pub := newTestHandler()

	rec := post(mux, `{"businessId":"yin-barber","from":"5215500000000","text":"¿a qué hora abren?"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}

	var res testResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if res.BusinessID != "yin-barber" {
		t.Errorf("businessId = %q", res.BusinessID)
	}
	if res.Reply.Text == "" {
		t.Error("la respuesta del bot vino vacía")
	}
	if res.EventID == "" {
		t.Error("no se devolvió el id del evento")
	}

	if len(pub.published) != 1 {
		t.Fatalf("se publicaron %d eventos, se esperaba 1", len(pub.published))
	}
	if got := pub.published[0].BusinessID; got != "yin-barber" {
		t.Errorf("el evento se publicó con businessId %q", got)
	}
	if got := pub.published[0].Type; got != events.TypeMessageReceived {
		t.Errorf("tipo de evento = %q", got)
	}
}

func TestTestMessageExigeBusinessID(t *testing.T) {
	mux, pub := newTestHandler()

	rec := post(mux, `{"text":"hola"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
	if len(pub.published) != 0 {
		t.Error("no debe publicarse ningún evento sin businessId")
	}
}

func TestTestMessageRechazaCuerpoInvalido(t *testing.T) {
	mux, _ := newTestHandler()

	if rec := post(mux, `no soy json`); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}
