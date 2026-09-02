package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "EAA-token-de-prueba"

func newTestClient(t *testing.T, handler http.Handler) *HTTPClient {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewHTTPClient(ClientConfig{
		AccessToken: testToken,
		APIVersion:  "v21.0",
		Timeout:     2 * time.Second,
		BaseURL:     server.URL,
	})
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	return client
}

func TestSendTextComponeLaPeticionDeGraphAPI(t *testing.T) {
	var (
		gotPath        string
		gotMethod      string
		gotAuth        string
		gotContentType string
		gotBody        map[string]any
	)

	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")

		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)

		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"messages":[{"id":"wamid.respuesta"}]}`)
	}))

	err := client.SendText(context.Background(), testPhoneID, testFrom, "hola")
	if err != nil {
		t.Fatalf("SendText devolvió error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("método = %q", gotMethod)
	}
	// La versión no está escrita en el handler: viene de configuración.
	if gotPath != "/v21.0/"+testPhoneID+"/messages" {
		t.Errorf("ruta = %q", gotPath)
	}
	if gotAuth != "Bearer "+testToken {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q", gotContentType)
	}

	if gotBody["messaging_product"] != "whatsapp" || gotBody["to"] != testFrom || gotBody["type"] != "text" {
		t.Fatalf("cuerpo = %+v", gotBody)
	}
	text, ok := gotBody["text"].(map[string]any)
	if !ok || text["body"] != "hola" {
		t.Errorf("text = %+v", gotBody["text"])
	}
}

func TestSendTextConRespuestaNo2xx(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"Invalid OAuth access token","code":190}}`)
	}))

	err := client.SendText(context.Background(), testPhoneID, testFrom, "hola")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, se esperaba *APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != 190 {
		t.Errorf("APIError = %+v", apiErr)
	}
	// El token nunca puede acabar en un mensaje de error, que va al log.
	if strings.Contains(err.Error(), testToken) {
		t.Error("el error filtra el access token")
	}
}

func TestSendTextConCuerpoDeErrorEnorme(t *testing.T) {
	// Un cuerpo de 1 MB no debe leerse entero ni acabar en el log.
	huge := `{"error":{"message":"` + strings.Repeat("a", 1<<20) + `","code":1}}`

	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, huge)
	}))

	err := client.SendText(context.Background(), testPhoneID, testFrom, "hola")
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if len(err.Error()) > 1000 {
		t.Errorf("el error mide %d caracteres: debería estar acotado", len(err.Error()))
	}
}

func TestSendTextConRespuestaQueNoEsJSON(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "<html>502 Bad Gateway</html>")
	}))

	err := client.SendText(context.Background(), testPhoneID, testFrom, "hola")

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("error = %v, se esperaba *APIError 502", err)
	}
}

func TestSendTextRespetaElTimeout(t *testing.T) {
	// release suelta al handler al terminar el test, para que Close() no espere.
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer func() {
		close(release)
		server.Close()
	}()

	client, err := NewHTTPClient(ClientConfig{
		AccessToken: testToken,
		APIVersion:  "v21.0",
		Timeout:     50 * time.Millisecond,
		BaseURL:     server.URL,
	})
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}

	if err := client.SendText(context.Background(), testPhoneID, testFrom, "hola"); err == nil {
		t.Fatal("se esperaba error por timeout")
	}
}

func TestSendTextRespetaLaCancelacionDelContexto(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer func() {
		close(release)
		server.Close()
	}()

	client, err := NewHTTPClient(ClientConfig{
		AccessToken: testToken,
		APIVersion:  "v21.0",
		Timeout:     5 * time.Second,
		BaseURL:     server.URL,
	})
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	err = client.SendText(ctx, testPhoneID, testFrom, "hola")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, se esperaba context.Canceled", err)
	}
}

func TestNewHTTPClientValidaLaConfiguracion(t *testing.T) {
	cases := []struct {
		name string
		cfg  ClientConfig
	}{
		{"sin token", ClientConfig{APIVersion: "v21.0", Timeout: time.Second}},
		{"versión inválida", ClientConfig{
			AccessToken: testToken, APIVersion: "21", Timeout: time.Second,
		}},
		{"versión con ruta", ClientConfig{
			AccessToken: testToken, APIVersion: "v21.0/../evil", Timeout: time.Second,
		}},
		{"sin timeout", ClientConfig{AccessToken: testToken, APIVersion: "v21.0"}},
		{"URL base inválida", ClientConfig{
			AccessToken: testToken, APIVersion: "v21.0", Timeout: time.Second, BaseURL: "graph.facebook.com",
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewHTTPClient(tc.cfg); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("error = %v, se esperaba ErrInvalidConfig", err)
			}
		})
	}
}

func TestNewHTTPClientUsaGraphAPIPorDefecto(t *testing.T) {
	client, err := NewHTTPClient(ClientConfig{AccessToken: testToken, Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	if client.baseURL != DefaultGraphBaseURL {
		t.Errorf("baseURL = %q", client.baseURL)
	}
	if client.apiVersion != DefaultGraphAPIVersion {
		t.Errorf("apiVersion = %q", client.apiVersion)
	}
}

func TestSendTextExigeDestinatarioYNumero(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("no debería haberse llamado a Graph API")
		w.WriteHeader(http.StatusOK)
	}))

	if err := client.SendText(context.Background(), "", testFrom, "hola"); err == nil {
		t.Error("se esperaba error sin phoneNumberID")
	}
	if err := client.SendText(context.Background(), testPhoneID, "", "hola"); err == nil {
		t.Error("se esperaba error sin destinatario")
	}
}
