/*
 * Package imageclient habla con el servicio de imágenes desde la API.
 *
 * Existe para que el navegador nunca llame al servicio de imágenes: sube al
 * endpoint administrativo de la API, que autoriza y reenvía. El servicio de
 * imágenes sigue siendo el único responsable de validar el formato y procesar
 * los píxeles; aquí solo se transporta el archivo y se traduce la respuesta.
 *
 * Es una costura, como events.Publisher: cambiar el transporte —o mover el
 * procesamiento a otro sitio— se hace implementando Client, sin tocar el
 * handler.
 */
package imageclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Errores de transporte. El handler los traduce a códigos HTTP distintos: un
// timeout no es lo mismo que una respuesta que no se entiende.
var (
	// ErrUnavailable: no se pudo hablar con el servicio (DNS, conexión, TLS).
	ErrUnavailable = errors.New("imageclient: el servicio de imágenes no responde")
	// ErrTimeout: se agotó el tiempo de la petición.
	ErrTimeout = errors.New("imageclient: el servicio de imágenes tardó demasiado")
	// ErrBadResponse: respondió, pero lo que devolvió no es utilizable.
	ErrBadResponse = errors.New("imageclient: respuesta inválida del servicio de imágenes")
)

/*
 * RemoteError es un no-2xx del servicio de imágenes.
 *
 * Guarda el estado y el cuerpo de error estándar (`error`, `message`) para que
 * el handler decida qué se le cuenta al cliente: un 415 es de quien sube y se
 * propaga; un 500 es un problema nuestro y se convierte en 502.
 */
type RemoteError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *RemoteError) Error() string {
	return fmt.Sprintf("imageclient: el servicio de imágenes respondió %d (%s)", e.StatusCode, e.Code)
}

// File es el archivo que se reenvía. Content se lee en streaming: la API no
// llega a tener la imagen entera en memoria.
type File struct {
	Name        string
	ContentType string
	Content     io.Reader
}

// Result es lo que interesa de una subida completada.
type Result struct {
	ImageID   string
	Width     int
	Height    int
	SizeBytes int
}

// Client es la costura. Los tests del handler usan una implementación falsa.
type Client interface {
	Upload(ctx context.Context, businessID string, file File) (Result, error)
}

// HTTPClient es la implementación real: multipart contra POST /api/v1/images.
type HTTPClient struct {
	baseURL string
	client  *http.Client
}

var _ Client = (*HTTPClient)(nil)

// ErrInvalidBaseURL detiene el arranque si la URL configurada no sirve: es
// preferible fallar al construir el cliente que en la primera subida.
var ErrInvalidBaseURL = errors.New("imageclient: URL del servicio de imágenes inválida")

/*
 * NewHTTPClient valida la URL base y fija el timeout total de la subida.
 *
 * El timeout acota toda la petición —incluido el procesamiento del WebP, que es
 * síncrono al otro lado— y el contexto de la petición entrante la cancela si el
 * navegador se va antes.
 */
func NewHTTPClient(baseURL string, timeout time.Duration) (*HTTPClient, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBaseURL, err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: se esperaba http(s)://host, es %q", ErrInvalidBaseURL, baseURL)
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("%w: el timeout debe ser mayor que cero", ErrInvalidBaseURL)
	}

	return &HTTPClient{
		baseURL: parsed.String(),
		client:  &http.Client{Timeout: timeout},
	}, nil
}

// maxResponseBody acota lo que se lee de la respuesta: viene de otro proceso y
// no hay motivo para leer más que un cuerpo JSON normal.
const maxResponseBody = 8 << 10

// maxRemoteMessage recorta el mensaje ajeno antes de reenviarlo.
const maxRemoteMessage = 300

// uploadResponse es el contrato de POST /api/v1/images del servicio de imágenes.
type uploadResponse struct {
	ID         string `json:"id"`
	BusinessID string `json:"businessId"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	SizeBytes  int    `json:"sizeBytes"`
}

// errorResponse es el cuerpo de error estándar de los servicios.
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func (c *HTTPClient) Upload(ctx context.Context, businessID string, file File) (Result, error) {
	if businessID == "" {
		return Result{}, errors.New("imageclient: businessID es obligatorio")
	}
	if file.Content == nil {
		return Result{}, errors.New("imageclient: el archivo no tiene contenido")
	}

	/*
	 * El multipart se escribe en una goroutine contra un io.Pipe: el cuerpo se
	 * genera mientras se envía, así que una imagen de varios MB no se duplica
	 * en memoria. Si algo falla al escribir, CloseWithError propaga el error al
	 * lector y la petición aborta en vez de colgarse.
	 */
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	go func() {
		pw.CloseWithError(writeMultipart(writer, businessID, file))
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/images", pr)
	if err != nil {
		_ = pr.CloseWithError(err)
		return Result{}, fmt.Errorf("imageclient: no se pudo construir la petición: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.client.Do(req)
	if err != nil {
		// Cerrar el lector evita que la goroutine que escribe quede colgada.
		_ = pr.CloseWithError(err)
		return Result{}, transportError(err)
	}
	defer func() {
		// Drenar lo poco que quede permite reutilizar la conexión.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBody))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Result{}, remoteError(resp)
	}

	var decoded uploadResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBody)).Decode(&decoded); err != nil {
		return Result{}, fmt.Errorf("%w: el cuerpo no es JSON válido", ErrBadResponse)
	}

	/*
	 * No se confía en la respuesta: sin id no hay nada que guardar, y un
	 * businessId distinto al pedido significa que la imagen no acabó donde
	 * creemos. En ambos casos es preferible fallar a crear un gallery_item que
	 * apunte a cualquier cosa.
	 */
	if strings.TrimSpace(decoded.ID) == "" {
		return Result{}, fmt.Errorf("%w: no devolvió el id de la imagen", ErrBadResponse)
	}
	if decoded.BusinessID != businessID {
		return Result{}, fmt.Errorf("%w: devolvió otro negocio", ErrBadResponse)
	}

	return Result{
		ImageID:   decoded.ID,
		Width:     decoded.Width,
		Height:    decoded.Height,
		SizeBytes: decoded.SizeBytes,
	}, nil
}

// writeMultipart arma el cuerpo con los campos que espera el servicio de
// imágenes: businessId e image.
func writeMultipart(writer *multipart.Writer, businessID string, file File) error {
	if err := writer.WriteField("businessId", businessID); err != nil {
		return err
	}

	part, err := writer.CreatePart(filePartHeader(file))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file.Content); err != nil {
		return err
	}
	return writer.Close()
}

// filePartHeader compone la cabecera de la parte del archivo. El nombre y el
// tipo los pone quien sube, así que se sanean antes de meterlos en una cabecera.
func filePartHeader(file File) textproto.MIMEHeader {
	header := make(textproto.MIMEHeader, 2)
	header.Set("Content-Disposition",
		`form-data; name="image"; filename="`+safeFilename(file.Name)+`"`)

	// El servicio de imágenes deduce el tipo del contenido real; esto es solo
	// informativo, y por eso se descarta si trae algo raro.
	if contentType := safeContentType(file.ContentType); contentType != "" {
		header.Set("Content-Type", contentType)
	}
	return header
}

// safeFilename deja un nombre corto, sin rutas, comillas ni caracteres de
// control: lo que iría dentro de una cabecera no puede poder cerrarla.
func safeFilename(name string) string {
	name = strings.TrimSpace(name)
	if i := strings.LastIndexAny(name, "/\\"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '"' || r == '\\' {
			return -1
		}
		return r
	}, name)
	if name == "" || !utf8.ValidString(name) {
		return "upload"
	}
	if len(name) > 100 {
		name = strings.ToValidUTF8(name[:100], "")
	}
	return name
}

// safeContentType acepta solo un tipo MIME simple, sin parámetros.
func safeContentType(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 100 {
		return ""
	}
	for _, r := range raw {
		valid := r == '/' || r == '-' || r == '+' || r == '.' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !valid {
			return ""
		}
	}
	return raw
}

// transportError distingue el timeout del resto: uno es "tarda demasiado" y el
// otro "no está".
func transportError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	var timeout interface{ Timeout() bool }
	if errors.As(err, &timeout) && timeout.Timeout() {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}

// remoteError construye el error a partir de un no-2xx. El cuerpo puede no ser
// JSON: en ese caso queda el estado, que ya basta para decidir.
func remoteError(resp *http.Response) error {
	remote := &RemoteError{StatusCode: resp.StatusCode}

	var body errorResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBody)).Decode(&body); err == nil {
		remote.Code = truncate(body.Error, 60)
		remote.Message = truncate(body.Message, maxRemoteMessage)
	}
	if remote.Code == "" {
		remote.Code = "image_service_error"
	}
	return remote
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
