package gallery

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amtc131/kno-demo/services/api/internal/auth"
	"github.com/amtc131/kno-demo/services/api/internal/imageclient"
)

// testMaxUpload es holgado para los tests; el límite de verdad se prueba aparte.
const testMaxUpload = 1 << 20

// fakeImageClient sustituye al servicio de imágenes: registra con qué se le
// llamó y devuelve lo que el test decida. Ningún test del handler necesita
// levantar HTTP ni procesar un WebP de verdad.
type fakeImageClient struct {
	result imageclient.Result
	err    error

	calls      int
	businessID string
	filename   string
	content    []byte
}

func (c *fakeImageClient) Upload(
	_ context.Context,
	businessID string,
	file imageclient.File,
) (imageclient.Result, error) {
	c.calls++
	c.businessID = businessID
	c.filename = file.Name

	content, err := io.ReadAll(file.Content)
	if err != nil {
		return imageclient.Result{}, err
	}
	c.content = content

	if c.err != nil {
		return imageclient.Result{}, c.err
	}
	return c.result, nil
}

// okClient devuelve la imagen que el repositorio en memoria reconoce como del
// negocio de la sesión: así el elemento llega a crearse.
func okClient() *fakeImageClient {
	return &fakeImageClient{
		result: imageclient.Result{ImageID: yinImageID, Width: 800, Height: 600, SizeBytes: 1234},
	}
}

func newUploadFixture(t *testing.T, client imageclient.Client, maxBytes int64) adminFixture {
	t.Helper()

	f := newAdminFixture(t)
	f.admin.WithUploads(client, maxBytes)
	return f
}

func uploadPath(businessID string) string {
	return adminPath(businessID) + "/upload"
}

// multipartBody arma un cuerpo multipart. fileField vacío = sin archivo.
func multipartBody(t *testing.T, fields map[string]string, fileField string, content []byte) (string, []byte) {
	t.Helper()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatalf("WriteField(%s): %v", name, err)
		}
	}
	if fileField != "" {
		part, err := writer.CreateFormFile(fileField, "foto.jpg")
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("escribir la parte: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("cerrar el multipart: %v", err)
	}

	return writer.FormDataContentType(), buf.Bytes()
}

// upload lanza la petición de subida. `s` nil = sin sesión; withCSRF false =
// sin la cabecera.
func (f adminFixture) upload(
	t *testing.T,
	businessID, contentType string,
	body []byte,
	s *session,
	withCSRF bool,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, uploadPath(businessID), bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if s != nil {
		req.AddCookie(s.cookie)
		if withCSRF {
			req.Header.Set(auth.CSRFHeaderName, s.csrf)
		}
	}

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

// uploadOK es el caso normal: sesión del dueño, CSRF y un archivo.
func (f adminFixture) uploadOK(
	t *testing.T,
	businessID string,
	s session,
	fields map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	contentType, body := multipartBody(t, fields, "file", []byte("bytes-de-la-imagen"))
	return f.upload(t, businessID, contentType, body, &s, true)
}

func TestUploadSinSesionDevuelve401(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)

	contentType, body := multipartBody(t, nil, "file", []byte("bytes"))
	rec := f.upload(t, yinBusinessID, contentType, body, nil, false)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("código = %d, se esperaba 401: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se llamó al servicio de imágenes sin sesión")
	}
}

func TestUploadSinCSRFDevuelve403(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	contentType, body := multipartBody(t, nil, "file", []byte("bytes"))
	rec := f.upload(t, yinBusinessID, contentType, body, &s, false)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("código = %d, se esperaba 403: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se llamó al servicio de imágenes sin CSRF")
	}
}

func TestUploadANegocioAjenoDevuelve403(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	rec := f.uploadOK(t, "salon-maria", s, nil)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("código = %d, se esperaba 403: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se subió una imagen para un negocio ajeno")
	}
}

func TestUploadMultipartInvalidoDevuelve400(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	rec := f.upload(t, yinBusinessID,
		"multipart/form-data; boundary=xyz", []byte("esto no es un multipart"), &s, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, se esperaba 400: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se llamó al servicio de imágenes con un multipart inválido")
	}
}

func TestUploadSinArchivoDevuelve400(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	contentType, body := multipartBody(t, map[string]string{"title": "Sin foto"}, "", nil)
	rec := f.upload(t, yinBusinessID, contentType, body, &s, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, se esperaba 400: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se llamó al servicio de imágenes sin archivo")
	}
}

func TestUploadDemasiadoGrandeDevuelve413(t *testing.T) {
	client := okClient()
	// Límite minúsculo: cualquier cuerpo real lo supera.
	f := newUploadFixture(t, client, 32)
	s := f.login(t, ownerEmail)

	contentType, body := multipartBody(t, nil, "file", bytes.Repeat([]byte("x"), 2048))
	rec := f.upload(t, yinBusinessID, contentType, body, &s, true)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("código = %d, se esperaba 413: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 0 {
		t.Errorf("se llamó al servicio de imágenes con una petición demasiado grande")
	}
}

func TestUploadSinClienteConfiguradoDevuelve503(t *testing.T) {
	// Fixture sin WithUploads: la ruta existe, pero no hay a dónde subir.
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	rec := f.uploadOK(t, yinBusinessID, s, nil)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("código = %d, se esperaba 503: %s", rec.Code, rec.Body.String())
	}
}

func TestUploadCorrectoCreaBorrador(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	rec := f.uploadOK(t, yinBusinessID, s, map[string]string{
		"title":   "Corte reciente",
		"altText": "Un corte degradado",
	})

	if rec.Code != http.StatusCreated {
		t.Fatalf("código = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}

	// El servicio de imágenes recibió el negocio autorizado y el archivo tal cual.
	if client.calls != 1 {
		t.Fatalf("llamadas al servicio de imágenes = %d, se esperaba 1", client.calls)
	}
	if client.businessID != yinBusinessID {
		t.Errorf("businessID = %q, se esperaba %q", client.businessID, yinBusinessID)
	}
	if string(client.content) != "bytes-de-la-imagen" {
		t.Errorf("contenido reenviado = %q", client.content)
	}
	if client.filename != "foto.jpg" {
		t.Errorf("filename = %q, se esperaba foto.jpg", client.filename)
	}

	item := decodeAdminItem(t, rec)
	if item.Published {
		t.Error("el elemento se creó publicado; una subida siempre es borrador")
	}
	if item.ImageID != yinImageID {
		t.Errorf("imageId = %q, se esperaba %q", item.ImageID, yinImageID)
	}
	if item.Title != "Corte reciente" || item.AltText != "Un corte degradado" {
		t.Errorf("title/altText = %q / %q", item.Title, item.AltText)
	}
	if item.Position != 0 {
		t.Errorf("position = %d, se esperaba 0 en la galería vacía", item.Position)
	}

	// Y no aparece en la galería pública mientras siga sin publicar.
	public := f.request(t, http.MethodGet, "/api/v1/businesses/yin-barber/gallery", "", nil, false)
	if public.Code != http.StatusOK {
		t.Fatalf("galería pública devolvió %d", public.Code)
	}
	published := decode(t, public)
	if len(published.Items) != 0 {
		t.Errorf("la galería pública muestra %d elementos, se esperaba 0", len(published.Items))
	}
}

func TestUploadIgnoraElBusinessIdDelMultipart(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	// Un businessId ajeno dentro del formulario no debe llegar a ninguna parte:
	// el que manda es el de la URL, ya comprobado con CanManage.
	rec := f.uploadOK(t, yinBusinessID, s, map[string]string{"businessId": "salon-maria"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("código = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}
	if client.businessID != yinBusinessID {
		t.Fatalf("businessID = %q, se esperaba %q", client.businessID, yinBusinessID)
	}

	// Y el elemento quedó en el negocio de la sesión, no en el otro.
	items, err := f.repo.ListByBusiness(context.Background(), "salon-maria")
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("se creó un elemento en el negocio ajeno: %d", len(items))
	}
}

func TestUploadIgnoraPublishedDelMultipart(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	rec := f.uploadOK(t, yinBusinessID, s, map[string]string{"published": "true"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("código = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}
	if decodeAdminItem(t, rec).Published {
		t.Error("published = true; una subida siempre entra como borrador")
	}
}

func TestUploadColocaLaImagenAlFinal(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	s := f.login(t, ownerEmail)

	// createItem crea con position=1.
	f.createItem(t, s, true)

	rec := f.uploadOK(t, yinBusinessID, s, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("código = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}
	if got := decodeAdminItem(t, rec).Position; got != 2 {
		t.Errorf("position = %d, se esperaba 2 (al final)", got)
	}
}

func TestUploadTraduceLosErroresDelServicioDeImagenes(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		expected int
	}{
		{"imagen inválida", &imageclient.RemoteError{
			StatusCode: http.StatusBadRequest, Code: "invalid_image",
			Message: "el archivo no es una imagen válida",
		}, http.StatusBadRequest},
		{"demasiado grande", &imageclient.RemoteError{
			StatusCode: http.StatusRequestEntityTooLarge, Code: "too_large",
		}, http.StatusRequestEntityTooLarge},
		{"formato no soportado", &imageclient.RemoteError{
			StatusCode: http.StatusUnsupportedMediaType, Code: "unsupported_type",
		}, http.StatusUnsupportedMediaType},
		// Lo que no es culpa de quien sube se convierte en 502: desde fuera es
		// un fallo de la API.
		{"error interno", &imageclient.RemoteError{
			StatusCode: http.StatusInternalServerError, Code: "processing_failed",
		}, http.StatusBadGateway},
		{"ruta inesperada", &imageclient.RemoteError{
			StatusCode: http.StatusNotFound, Code: "not_found",
		}, http.StatusBadGateway},
		{"timeout", imageclient.ErrTimeout, http.StatusGatewayTimeout},
		{"servicio caído", imageclient.ErrUnavailable, http.StatusBadGateway},
		{"respuesta ininteligible", imageclient.ErrBadResponse, http.StatusBadGateway},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := okClient()
			client.err = tc.err
			f := newUploadFixture(t, client, testMaxUpload)
			s := f.login(t, ownerEmail)

			rec := f.uploadOK(t, yinBusinessID, s, nil)
			if rec.Code != tc.expected {
				t.Fatalf("código = %d, se esperaba %d: %s", rec.Code, tc.expected, rec.Body.String())
			}

			// Falle como falle la subida, no queda nada en la galería.
			items, err := f.repo.ListByBusiness(context.Background(), yinBusinessID)
			if err != nil {
				t.Fatalf("ListByBusiness: %v", err)
			}
			if len(items) != 0 {
				t.Errorf("se creó el elemento pese a fallar la subida: %d", len(items))
			}
		})
	}
}

func TestUploadFallaAlRegistrarElElemento(t *testing.T) {
	client := okClient()
	f := newUploadFixture(t, client, testMaxUpload)
	// La imagen se guarda al otro lado, pero la base no acepta la fila.
	f.repo.FailCreate = errors.New("la base no responde")
	s := f.login(t, ownerEmail)

	rec := f.uploadOK(t, yinBusinessID, s, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("código = %d, se esperaba 500: %s", rec.Code, rec.Body.String())
	}
	if client.calls != 1 {
		t.Errorf("llamadas al servicio de imágenes = %d, se esperaba 1", client.calls)
	}

	// La imagen queda huérfana al otro lado —está documentado—, pero la galería
	// no muestra nada a medias.
	f.repo.FailCreate = nil
	items, err := f.repo.ListByBusiness(context.Background(), yinBusinessID)
	if err != nil {
		t.Fatalf("ListByBusiness: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("la galería tiene %d elementos, se esperaba 0", len(items))
	}
}
