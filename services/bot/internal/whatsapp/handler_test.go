package whatsapp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

const (
	testVerifyToken = "token-de-verificacion-de-prueba"
	testAppSecret   = "app-secret-de-prueba"
	testPhoneID     = "123456789"
	testFrom        = "5215500000000"
	testBusinessID  = "yin-barber"
	// Lo que Graph API debe recibir: sin el 1 heredado de México.
	testFromEnviado = "525500000000"
)

// fakeClient sustituye a Graph API: ningún test unitario llama a Meta.
type fakeClient struct {
	calls []sentMessage
	err   error
}

type sentMessage struct {
	phoneNumberID string
	to            string
	text          string
}

func (c *fakeClient) SendText(_ context.Context, phoneNumberID, to, text string) error {
	c.calls = append(c.calls, sentMessage{phoneNumberID, to, text})
	return c.err
}

// testBusinesses asocia el número de prueba con un negocio, igual que hace la
// base en producción.
func testBusinesses() *business.MemoryRepository {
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
				{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, Duration: "30 min"},
			},
		},
		map[string][]business.DayHours{
			testBusinessID: {
				{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020},
				{Weekday: time.Sunday, Closed: true},
			},
		},
	)
}

func newTestHandler(t *testing.T) (*http.ServeMux, *fakeClient) {
	t.Helper()
	return newTestHandlerWith(t, testBusinesses())
}

func newTestHandlerWith(t *testing.T, businesses business.Repository) (*http.ServeMux, *fakeClient) {
	t.Helper()
	mux, client, _ := newTestHandlerAI(t, businesses, nil)
	return mux, client
}

// newTestHandlerAI monta el handler con un intérprete concreto. Devuelve
// también el intérprete para poder comprobar si llegó a llamarse.
func newTestHandlerAI(
	t *testing.T,
	businesses business.Repository,
	interpreter ai.Interpreter,
) (*http.ServeMux, *fakeClient, ai.Interpreter) {
	t.Helper()

	client := &fakeClient{}
	handler, err := NewHandler(
		Config{VerifyToken: testVerifyToken, AppSecret: testAppSecret},
		client,
		NewMemoryDeduplicator(DefaultDedupTTL),
		businesses,
		nil,
		interpreter,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	mux := http.NewServeMux()
	handler.Register(mux)
	return mux, client, interpreter
}

// textPayload es un webhook real de Meta, recortado a lo que se usa.
func textPayload(messageID, text string) string {
	return `{
	  "object": "whatsapp_business_account",
	  "entry": [{
	    "id": "0",
	    "changes": [{
	      "field": "messages",
	      "value": {
	        "messaging_product": "whatsapp",
	        "metadata": {"display_phone_number": "15550000000", "phone_number_id": "` + testPhoneID + `"},
	        "contacts": [{"profile": {"name": "Cliente"}, "wa_id": "` + testFrom + `"}],
	        "messages": [{
	          "from": "` + testFrom + `",
	          "id": "` + messageID + `",
	          "timestamp": "1767225600",
	          "type": "text",
	          "text": {"body": "` + text + `"}
	        }]
	      }
	    }]
	  }]
	}`
}

// post lanza el webhook firmando el cuerpo como lo haría Meta. `signature`
// vacío = sin cabecera; un valor distinto de "auto" se manda tal cual.
func post(mux *http.ServeMux, body, signature string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, WebhookPath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	switch signature {
	case "":
		// sin firma
	case "auto":
		req.Header.Set(SignatureHeader, Sign(testAppSecret, []byte(body)))
	default:
		req.Header.Set(SignatureHeader, signature)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func get(mux *http.ServeMux, params url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, WebhookPath+"?"+params.Encode(), nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestNewHandlerExigeSecretos(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	dedup := NewMemoryDeduplicator(0)

	cases := []struct{ name, verify, secret string }{
		{"sin verify token", "", testAppSecret},
		{"sin app secret", testVerifyToken, ""},
		{"sin nada", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewHandler(
				Config{VerifyToken: tc.verify, AppSecret: tc.secret},
				&fakeClient{}, dedup, testBusinesses(), nil, nil, logger,
			)
			if err == nil {
				t.Fatal("se esperaba error: un webhook sin secretos no debe montarse")
			}
		})
	}
}

func TestVerificacionDevuelveElChallenge(t *testing.T) {
	mux, _ := newTestHandler(t)

	rec := get(mux, url.Values{
		"hub.mode":         {"subscribe"},
		"hub.verify_token": {testVerifyToken},
		"hub.challenge":    {"1158201444"},
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}
	// Tal cual, sin JSON ni comillas: Meta compara el cuerpo exacto.
	if rec.Body.String() != "1158201444" {
		t.Errorf("cuerpo = %q, se esperaba el challenge sin envolver", rec.Body.String())
	}
}

func TestVerificacionRechazaTokenIncorrecto(t *testing.T) {
	mux, _ := newTestHandler(t)

	rec := get(mux, url.Values{
		"hub.mode":         {"subscribe"},
		"hub.verify_token": {"otro-token"},
		"hub.challenge":    {"1158201444"},
	})

	if rec.Code != http.StatusForbidden {
		t.Fatalf("código = %d, se esperaba 403", rec.Code)
	}
	if strings.Contains(rec.Body.String(), testVerifyToken) {
		t.Error("la respuesta filtra el verify token configurado")
	}
}

func TestVerificacionConParametrosIncompletos(t *testing.T) {
	mux, _ := newTestHandler(t)

	cases := []struct {
		name   string
		params url.Values
	}{
		{"sin mode", url.Values{"hub.verify_token": {testVerifyToken}, "hub.challenge": {"1"}}},
		{"mode inesperado", url.Values{
			"hub.mode": {"unsubscribe"}, "hub.verify_token": {testVerifyToken}, "hub.challenge": {"1"},
		}},
		{"sin challenge", url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {testVerifyToken}}},
		{"vacío", url.Values{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rec := get(mux, tc.params); rec.Code != http.StatusBadRequest {
				t.Fatalf("código = %d, se esperaba 400", rec.Code)
			}
		})
	}
}

func TestWebhookRespondeAlMensajeDeTexto(t *testing.T) {
	mux, client := newTestHandler(t)

	rec := post(mux, textPayload("wamid.uno", "hola"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}
	if len(client.calls) != 1 {
		t.Fatalf("mensajes enviados = %d, se esperaba 1", len(client.calls))
	}

	sent := client.calls[0]
	if sent.phoneNumberID != testPhoneID {
		t.Errorf("phoneNumberID = %q", sent.phoneNumberID)
	}
	if sent.to != testFromEnviado {
		t.Errorf("destinatario = %q", sent.to)
	}
	if sent.text != defaultReply {
		t.Errorf("texto = %q, se esperaba la respuesta por defecto", sent.text)
	}
}

func TestWebhookRespondePongAPing(t *testing.T) {
	mux, client := newTestHandler(t)

	if rec := post(mux, textPayload("wamid.ping", "  PING "), "auto"); rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if len(client.calls) != 1 || client.calls[0].text != pongReply {
		t.Fatalf("respuesta = %+v, se esperaba pong", client.calls)
	}
}

func TestWebhookRechazaFirmaInvalida(t *testing.T) {
	cases := []struct {
		name      string
		signature string
		expected  int
	}{
		{"sin firma", "", http.StatusUnauthorized},
		{"firma de otro secreto", Sign("otro-secreto", []byte(textPayload("wamid.x", "hola"))), http.StatusForbidden},
		{"firma con basura", "sha256=no-es-hexadecimal", http.StatusForbidden},
		{"firma sin prefijo", "deadbeef", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, client := newTestHandler(t)

			rec := post(mux, textPayload("wamid.x", "hola"), tc.signature)

			if rec.Code != tc.expected {
				t.Fatalf("código = %d, se esperaba %d", rec.Code, tc.expected)
			}
			if len(client.calls) != 0 {
				t.Error("se respondió a un webhook que no venía firmado por Meta")
			}
		})
	}
}

func TestWebhookConJSONInvalidoDevuelve400(t *testing.T) {
	mux, client := newTestHandler(t)

	rec := post(mux, `{"object": esto no es json`, "auto")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, se esperaba 400", rec.Code)
	}
	if len(client.calls) != 0 {
		t.Error("no debería haberse enviado nada")
	}
}

/*
 * Todo lo que Meta manda y todavía no se atiende se acepta con 200: devolver
 * error haría que Meta reintentara —y acabara desactivando la suscripción— por
 * eventos que nunca vamos a poder procesar.
 */
func TestWebhookIgnoraLoQueNoEsTexto(t *testing.T) {
	cases := []struct{ name, body string }{
		{"estado de entrega", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"metadata":{"phone_number_id":"` + testPhoneID + `"},
			"statuses":[{"id":"wamid.s","status":"delivered","recipient_id":"` + testFrom + `"}]}}]}]}`},
		{"imagen", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"metadata":{"phone_number_id":"` + testPhoneID + `"},
			"messages":[{"from":"` + testFrom + `","id":"wamid.img","type":"image",
			"image":{"id":"1","mime_type":"image/jpeg"}}]}}]}]}`},
		{"audio", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"messages":[{"from":"` + testFrom + `","id":"wamid.a","type":"audio"}]}}]}]}`},
		{"reacción", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"messages":[{"from":"` + testFrom + `","id":"wamid.r","type":"reaction"}]}}]}]}`},
		{"tipo desconocido", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"algo_nuevo",
			"value":{"lo_que_sea":true}}]}]}`},
		{"listas vacías", `{"object":"whatsapp_business_account","entry":[{"changes":[]}]}`},
		{"entry vacío", `{"object":"whatsapp_business_account","entry":[]}`},
		{"messages vacío", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"messages":[]}}]}]}`},
		{"objeto vacío", `{}`},
		{"texto sin cuerpo", `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
			"value":{"metadata":{"phone_number_id":"` + testPhoneID + `"},
			"messages":[{"from":"` + testFrom + `","id":"wamid.t","type":"text"}]}}]}]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, client := newTestHandler(t)

			rec := post(mux, tc.body, "auto")

			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
			}
			if len(client.calls) != 0 {
				t.Errorf("se respondió a un evento no soportado: %+v", client.calls)
			}
		})
	}
}

func TestWebhookNoRespondeDosVecesAlMismoMensaje(t *testing.T) {
	mux, client := newTestHandler(t)
	body := textPayload("wamid.duplicado", "hola")

	for i := 0; i < 3; i++ {
		if rec := post(mux, body, "auto"); rec.Code != http.StatusOK {
			t.Fatalf("reenvío %d: código = %d, se esperaba 200", i, rec.Code)
		}
	}

	if len(client.calls) != 1 {
		t.Fatalf("mensajes enviados = %d, se esperaba 1: Meta reenvía y no debe duplicarse",
			len(client.calls))
	}
}

/*
 * Si el envío falla se responde 200 igualmente: un 5xx haría que Meta
 * reintentara el mismo webhook una y otra vez sin arreglar nada. El error queda
 * en el log. Ver el comentario de receive.
 */
func TestWebhookDevuelve200AunqueFalleElEnvio(t *testing.T) {
	mux, client := newTestHandler(t)
	client.err = &APIError{StatusCode: 500, Message: "vaya"}

	rec := post(mux, textPayload("wamid.falla", "hola"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if len(client.calls) != 1 {
		t.Errorf("intentos de envío = %d, se esperaba 1", len(client.calls))
	}
}

func TestWebhookSinPhoneNumberIDNoResponde(t *testing.T) {
	mux, client := newTestHandler(t)

	// Sin metadata no hay número del negocio desde el que contestar.
	body := `{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages",
		"value":{"messages":[{"from":"` + testFrom + `","id":"wamid.sinmeta","type":"text",
		"text":{"body":"hola"}}]}}]}]}`

	if rec := post(mux, body, "auto"); rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if len(client.calls) != 0 {
		t.Error("no hay a dónde responder: no debería haberse intentado")
	}
}

func TestMaskPhoneDejaSoloLosUltimosDigitos(t *testing.T) {
	masked := MaskPhone(testFrom)

	if !strings.HasSuffix(masked, "0000") {
		t.Errorf("MaskPhone(%q) = %q", testFrom, masked)
	}
	if strings.Contains(masked, "5215") {
		t.Errorf("MaskPhone dejó ver el prefijo: %q", masked)
	}
	if MaskPhone("123") != "****" {
		t.Errorf("MaskPhone de un número corto = %q", MaskPhone("123"))
	}
}

// El negocio se resuelve por el phone_number_id que trae Meta: con uno
// conocido, el circuito sigue igual que antes.
func TestWebhookRespondeConNegocioConocido(t *testing.T) {
	mux, client := newTestHandlerWith(t, testBusinesses())

	rec := post(mux, textPayload("wamid.negocio", "ping"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}
	if len(client.calls) != 1 {
		t.Fatalf("mensajes enviados = %d, se esperaba 1", len(client.calls))
	}
	if client.calls[0].text != pongReply {
		t.Errorf("texto = %q, se esperaba %q", client.calls[0].text, pongReply)
	}
}

/*
 * Un número que no pertenece a ningún negocio se descarta.
 *
 * A Meta se le sigue respondiendo 200 —un 4xx provocaría reintentos y acabaría
 * desactivando el webhook— pero no se envía nada: responder desde un negocio
 * que no es el suyo sería romper el aislamiento entre tenants.
 */
func TestWebhookConNegocioDesconocidoNoResponde(t *testing.T) {
	vacio := business.NewMemoryRepository(
		map[string]business.Business{},
		map[string][]business.Service{},
		nil,
	)
	mux, client := newTestHandlerWith(t, vacio)

	rec := post(mux, textPayload("wamid.sin-negocio", "ping"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}
	if len(client.calls) != 0 {
		t.Fatalf("no debía enviarse nada, se enviaron %d mensajes", len(client.calls))
	}
}

// Un negocio distinto del que recibió el mensaje no debe poder contestar por él.
func TestWebhookNoRespondeDesdeOtroNegocio(t *testing.T) {
	otro := business.NewMemoryRepository(
		map[string]business.Business{
			"999999999999999": {ID: "salon-maria", Slug: "salon-maria", Name: "Salón María"},
		},
		map[string][]business.Service{},
		nil,
	)
	mux, client := newTestHandlerWith(t, otro)

	rec := post(mux, textPayload("wamid.otro-negocio", "ping"), "auto")

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if len(client.calls) != 0 {
		t.Fatalf("se respondió en nombre de otro negocio: %+v", client.calls)
	}
}

func TestNewHandlerExigeRepositorioDeNegocios(t *testing.T) {
	_, err := NewHandler(
		Config{VerifyToken: testVerifyToken, AppSecret: testAppSecret},
		&fakeClient{},
		NewMemoryDeduplicator(DefaultDedupTTL),
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err == nil {
		t.Fatal("se esperaba error: sin repositorio no se puede aislar por negocio")
	}
}
