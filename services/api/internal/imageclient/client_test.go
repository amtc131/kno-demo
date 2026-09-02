package imageclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testTimeout = 2 * time.Second

func newTestClient(t *testing.T, handler http.Handler) (*HTTPClient, *httptest.Server) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewHTTPClient(server.URL, testTimeout)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	return client, server
}

func TestUploadEnviaMultipartConBusinessIdEImagen(t *testing.T) {
	var (
		gotBusinessID string
		gotFilename   string
		gotContent    string
		gotPath       string
	)

	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path

		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("el servicio recibió algo que no es multipart: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotBusinessID = r.FormValue("businessId")

		file, header, err := r.FormFile("image")
		if err != nil {
			t.Errorf("falta el campo image: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()
		gotFilename = header.Filename

		content, _ := io.ReadAll(file)
		gotContent = string(content)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"img-1","businessId":"yin-barber","width":800,`+
			`"height":600,"sizeBytes":4242}`)
	}))

	result, err := client.Upload(context.Background(), "yin-barber", File{
		Name:        "foto.jpg",
		ContentType: "image/jpeg",
		Content:     strings.NewReader("contenido"),
	})
	if err != nil {
		t.Fatalf("Upload devolvió error: %v", err)
	}

	if gotPath != "/api/v1/images" {
		t.Errorf("ruta = %q", gotPath)
	}
	if gotBusinessID != "yin-barber" {
		t.Errorf("businessId = %q", gotBusinessID)
	}
	if gotFilename != "foto.jpg" {
		t.Errorf("filename = %q", gotFilename)
	}
	if gotContent != "contenido" {
		t.Errorf("contenido = %q", gotContent)
	}
	if result.ImageID != "img-1" || result.Width != 800 || result.Height != 600 || result.SizeBytes != 4242 {
		t.Errorf("Result = %+v", result)
	}
}

func TestUploadSaneaElNombreDelArchivo(t *testing.T) {
	var gotFilename string

	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("multipart ilegible: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, header, err := r.FormFile("image")
		if err != nil {
			t.Errorf("falta el campo image: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotFilename = header.Filename

		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"img-1","businessId":"yin-barber"}`)
	}))

	// Nombre con ruta y comillas: no debe poder romper la cabecera de la parte.
	_, err := client.Upload(context.Background(), "yin-barber", File{
		Name:    `../../etc/"passwd".jpg`,
		Content: strings.NewReader("x"),
	})
	if err != nil {
		t.Fatalf("Upload devolvió error: %v", err)
	}
	if gotFilename != "passwd.jpg" {
		t.Errorf("filename = %q, se esperaba passwd.jpg", gotFilename)
	}
}

func TestUploadTraduceLosNo2xx(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		code   string
	}{
		{"formato no soportado", http.StatusUnsupportedMediaType,
			`{"error":"unsupported_type","message":"formato no soportado"}`, "unsupported_type"},
		{"demasiado grande", http.StatusRequestEntityTooLarge,
			`{"error":"too_large","message":"la imagen supera el tamaño"}`, "too_large"},
		{"error interno", http.StatusInternalServerError,
			`{"error":"processing_failed","message":"no se pudo procesar"}`, "processing_failed"},
		// Un cuerpo que no es JSON no debe impedir clasificar el fallo.
		{"cuerpo no JSON", http.StatusBadGateway, "<html>error</html>", "image_service_error"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))

			_, err := client.Upload(context.Background(), "yin-barber", File{
				Content: strings.NewReader("x"),
			})

			var remote *RemoteError
			if !errors.As(err, &remote) {
				t.Fatalf("error = %v, se esperaba *RemoteError", err)
			}
			if remote.StatusCode != tc.status {
				t.Errorf("StatusCode = %d, se esperaba %d", remote.StatusCode, tc.status)
			}
			if remote.Code != tc.code {
				t.Errorf("Code = %q, se esperaba %q", remote.Code, tc.code)
			}
		})
	}
}

func TestUploadRechazaRespuestasMalformadas(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"no es JSON", "no soy json"},
		{"sin id", `{"businessId":"yin-barber"}`},
		// Si dice haber guardado en otro negocio, algo está mal encaminado y no
		// se puede registrar como propio.
		{"otro negocio", `{"id":"img-1","businessId":"salon-maria"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, tc.body)
			}))

			_, err := client.Upload(context.Background(), "yin-barber", File{
				Content: strings.NewReader("x"),
			})
			if !errors.Is(err, ErrBadResponse) {
				t.Fatalf("error = %v, se esperaba ErrBadResponse", err)
			}
		})
	}
}

func TestUploadRespetaElTimeout(t *testing.T) {
	// release suelta al handler al terminar el test: no se confía en que el
	// servidor detecte por su cuenta que el cliente se fue, o Close() esperaría
	// para siempre.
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

	client, err := NewHTTPClient(server.URL, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}

	_, err = client.Upload(context.Background(), "yin-barber", File{
		Content: strings.NewReader("x"),
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("error = %v, se esperaba ErrTimeout", err)
	}
}

func TestUploadConServicioCaido(t *testing.T) {
	// Servidor cerrado de inmediato: el puerto ya no acepta conexiones.
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := server.URL
	server.Close()

	client, err := NewHTTPClient(url, testTimeout)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}

	_, err = client.Upload(context.Background(), "yin-barber", File{
		Content: strings.NewReader("x"),
	})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, se esperaba ErrUnavailable", err)
	}
}

func TestNewHTTPClientValidaLaURL(t *testing.T) {
	cases := []struct {
		name    string
		baseURL string
		timeout time.Duration
	}{
		{"vacía", "", testTimeout},
		{"sin esquema", "image:8083", testTimeout},
		{"esquema raro", "ftp://image:8083", testTimeout},
		{"sin timeout", "http://image:8083", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewHTTPClient(tc.baseURL, tc.timeout); !errors.Is(err, ErrInvalidBaseURL) {
				t.Fatalf("error = %v, se esperaba ErrInvalidBaseURL", err)
			}
		})
	}
}

func TestNewHTTPClientQuitaLaBarraFinal(t *testing.T) {
	client, err := NewHTTPClient("http://image:8083/", testTimeout)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	if client.baseURL != "http://image:8083" {
		t.Errorf("baseURL = %q", client.baseURL)
	}
}
