package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Client envía mensajes a WhatsApp. Es la costura: los tests del webhook usan
// una implementación falsa y nunca llaman a Meta.
type Client interface {
	SendText(ctx context.Context, phoneNumberID, to, text string) error
}

// DefaultGraphBaseURL es el host de Graph API. Se puede sustituir en los tests.
const DefaultGraphBaseURL = "https://graph.facebook.com"

// DefaultGraphAPIVersion es la versión estable con la que se probó. Va en
// configuración porque Meta la va moviendo y no debe estar escrita en el
// handler.
const DefaultGraphAPIVersion = "v21.0"

// ErrInvalidConfig detiene el arranque: es preferible fallar al construir el
// cliente que descubrirlo con el primer mensaje real de un cliente.
var ErrInvalidConfig = errors.New("whatsapp: configuración del cliente inválida")

// versionPattern acota la versión a la forma que usa Meta (vNN.N): además de
// detectar erratas, evita que un valor con "/" se cuele en la ruta.
var versionPattern = regexp.MustCompile(`^v\d+\.\d+$`)

// ClientConfig es lo que necesita el cliente HTTP.
type ClientConfig struct {
	AccessToken string
	APIVersion  string
	Timeout     time.Duration
	// BaseURL vacío usa Graph API. Los tests apuntan a un httptest.Server.
	BaseURL string
}

// HTTPClient habla con Graph API.
type HTTPClient struct {
	baseURL    string
	apiVersion string
	// token nunca se registra en el log ni se incluye en ningún error.
	token  string
	client *http.Client
}

var _ Client = (*HTTPClient)(nil)

func NewHTTPClient(cfg ClientConfig) (*HTTPClient, error) {
	token := strings.TrimSpace(cfg.AccessToken)
	if token == "" {
		return nil, fmt.Errorf("%w: falta el access token", ErrInvalidConfig)
	}

	version := strings.TrimSpace(cfg.APIVersion)
	if version == "" {
		version = DefaultGraphAPIVersion
	}
	if !versionPattern.MatchString(version) {
		return nil, fmt.Errorf("%w: versión de Graph API inválida (%q), se esperaba vNN.N",
			ErrInvalidConfig, version)
	}

	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = DefaultGraphBaseURL
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: URL base inválida (%q)", ErrInvalidConfig, cfg.BaseURL)
	}

	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("%w: el timeout debe ser mayor que cero", ErrInvalidConfig)
	}

	return &HTTPClient{
		baseURL:    base,
		apiVersion: version,
		token:      token,
		client:     &http.Client{Timeout: cfg.Timeout},
	}, nil
}

/*
 * APIError es un no-2xx de Graph API.
 *
 * Guarda el estado y lo que Meta cuenta del error, nunca el token ni el cuerpo
 * completo: el error acaba en el log y ahí no puede haber credenciales.
 */
type APIError struct {
	StatusCode int
	Code       int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("whatsapp: Graph API respondió %d (code=%d): %s",
		e.StatusCode, e.Code, e.Message)
}

// textRequest es el cuerpo de POST /{phone_number_id}/messages para texto.
type textRequest struct {
	MessagingProduct string      `json:"messaging_product"`
	RecipientType    string      `json:"recipient_type"`
	To               string      `json:"to"`
	Type             string      `json:"type"`
	Text             textContent `json:"text"`
}

type textContent struct {
	// PreviewURL en falso: no se generan previsualizaciones de enlaces.
	PreviewURL bool   `json:"preview_url"`
	Body       string `json:"body"`
}

// graphError es la forma de error de Graph API.
type graphError struct {
	Error struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
}

// maxErrorBody acota lo que se lee de la respuesta: viene de fuera y un cuerpo
// de error no necesita más.
const maxErrorBody = 4 << 10

// maxErrorMessage recorta el mensaje ajeno antes de registrarlo.
const maxErrorMessage = 300

func (c *HTTPClient) SendText(ctx context.Context, phoneNumberID, to, text string) error {
	if phoneNumberID == "" {
		return fmt.Errorf("%w: falta el phoneNumberID", ErrInvalidConfig)
	}
	if to == "" {
		return fmt.Errorf("%w: falta el destinatario", ErrInvalidConfig)
	}

	body, err := json.Marshal(textRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "text",
		Text:             textContent{PreviewURL: false, Body: text},
	})
	if err != nil {
		return fmt.Errorf("whatsapp: no se pudo serializar el mensaje: %w", err)
	}

	endpoint := c.baseURL + "/" + c.apiVersion + "/" + url.PathEscape(phoneNumberID) + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("whatsapp: no se pudo construir la petición: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.client.Do(req)
	if err != nil {
		// El error de transporte puede contener la URL, nunca la cabecera: el
		// token no se filtra por aquí.
		return fmt.Errorf("whatsapp: no se pudo enviar el mensaje: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError(resp)
	}
	return nil
}

// apiError construye el error a partir de un no-2xx. El cuerpo puede no ser el
// JSON esperado: en ese caso queda el estado, que ya basta para decidir.
func apiError(resp *http.Response) error {
	failure := &APIError{StatusCode: resp.StatusCode}

	var decoded graphError
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(&decoded); err == nil {
		failure.Code = decoded.Error.Code
		failure.Message = truncate(decoded.Error.Message, maxErrorMessage)
	}
	if failure.Message == "" {
		failure.Message = "sin detalle"
	}
	return failure
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
