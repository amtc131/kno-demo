package imaging

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chai2010/webp"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/image/internal/metadata"
	"github.com/amtc131/kno-demo/services/image/internal/storage"
)

type recordingPublisher struct{ published []events.Event }

func (p *recordingPublisher) Publish(_ context.Context, e events.Event) error {
	p.published = append(p.published, e)
	return nil
}

func (p *recordingPublisher) Close() error { return nil }

const maxBytes = 2 << 20

type testDeps struct {
	mux   *http.ServeMux
	store *storage.LocalStorage
	repo  *metadata.MemoryRepository
	pub   *recordingPublisher
	root  string
}

func newTestHandler(t *testing.T) testDeps {
	t.Helper()
	return newTestHandlerWithLimit(t, maxBytes)
}

func newTestHandlerWithLimit(t *testing.T, limit int64) testDeps {
	t.Helper()

	root := t.TempDir()
	deps := testDeps{
		mux:   http.NewServeMux(),
		store: storage.NewLocalStorage(root, ""),
		root:  root,
		repo:  metadata.NewMemoryRepository(),
		pub:   &recordingPublisher{},
	}
	processor := NewWebPProcessor(Options{MaxWidth: 800, MaxHeight: 800, ThumbMax: 200, Quality: 80})

	NewHandler(processor, deps.store, deps.repo, deps.pub,
		slog.New(slog.NewTextHandler(io.Discard, nil)), limit).Register(deps.mux)

	return deps
}

// sample genera una imagen con degradado: comprime de forma realista, a
// diferencia de un lienzo de color plano.
func sample(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), uint8((x + y) % 256), 255})
		}
	}
	return img
}

func encodeJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, sample(w, h), &jpeg.Options{Quality: 92}); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}
	return buf.Bytes()
}

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, sample(w, h)); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

// upload arma la petición multipart. `filename` vacío omite el campo image.
func upload(t *testing.T, mux *http.ServeMux, businessID, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	if businessID != "" {
		if err := writer.WriteField("businessId", businessID); err != nil {
			t.Fatalf("WriteField: %v", err)
		}
	}
	if filename != "" {
		part, err := writer.CreateFormFile("image", filename)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("part.Write: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/images", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeUpload(t *testing.T, rec *httptest.ResponseRecorder) UploadResponse {
	t.Helper()
	var res UploadResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return res
}

func TestSubidaJPEG(t *testing.T) {
	d := newTestHandler(t)
	mux, store, pub := d.mux, d.store, d.pub

	rec := upload(t, mux, "yin-barber", "corte.jpg", encodeJPEG(t, 1200, 900))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}

	res := decodeUpload(t, rec)
	if res.Status != "ready" || res.BusinessID != "yin-barber" || res.ID == "" {
		t.Fatalf("respuesta inesperada: %+v", res)
	}
	// 1200x900 no cabe en la caja de 800: debió reducirse conservando proporción.
	if res.Width != 800 || res.Height != 600 {
		t.Errorf("dimensiones = %dx%d, se esperaba 800x600", res.Width, res.Height)
	}
	if res.SizeBytes <= 0 {
		t.Error("sizeBytes vino vacío")
	}

	// Los tres archivos quedaron guardados.
	for _, name := range []string{"source.jpg", optimizedName, thumbnailName} {
		ref := storage.ObjectRef{BusinessID: "yin-barber", ImageID: res.ID, Name: name}
		reader, err := store.Open(context.Background(), ref)
		if err != nil {
			t.Fatalf("no se guardó %s: %v", name, err)
		}
		reader.Close()
	}

	if len(pub.published) != 1 || pub.published[0].BusinessID != "yin-barber" {
		t.Errorf("evento inesperado: %+v", pub.published)
	}
}

func TestSubidaPNG(t *testing.T) {
	mux := newTestHandler(t).mux

	rec := upload(t, mux, "yin-barber", "corte.png", encodePNG(t, 400, 400))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}

	res := decodeUpload(t, rec)
	// 400x400 ya cabe en 800: no debe ampliarse.
	if res.Width != 400 || res.Height != 400 {
		t.Errorf("dimensiones = %dx%d, se esperaba 400x400", res.Width, res.Height)
	}
}

func TestGeneraWebPYThumbnail(t *testing.T) {
	d := newTestHandler(t)
	mux, store := d.mux, d.store

	rec := upload(t, mux, "yin-barber", "corte.jpg", encodeJPEG(t, 1200, 900))
	res := decodeUpload(t, rec)

	read := func(name string) []byte {
		t.Helper()
		reader, err := store.Open(context.Background(),
			storage.ObjectRef{BusinessID: "yin-barber", ImageID: res.ID, Name: name})
		if err != nil {
			t.Fatalf("Open(%s): %v", name, err)
		}
		defer reader.Close()
		data, _ := io.ReadAll(reader)
		return data
	}

	optimized := read(optimizedName)
	thumb := read(thumbnailName)

	// "RIFF....WEBP" es la firma del formato.
	for name, data := range map[string][]byte{optimizedName: optimized, thumbnailName: thumb} {
		if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
			t.Errorf("%s no es un WebP válido (%d bytes)", name, len(data))
		}
	}

	if len(thumb) >= len(optimized) {
		t.Errorf("el thumbnail (%d B) no es más ligero que la imagen (%d B)", len(thumb), len(optimized))
	}

	cfg, err := webp.DecodeConfig(bytes.NewReader(thumb))
	if err != nil {
		t.Fatalf("el thumbnail no se pudo decodificar: %v", err)
	}
	if cfg.Width > 200 || cfg.Height > 200 {
		t.Errorf("el thumbnail mide %dx%d, debía caber en 200x200", cfg.Width, cfg.Height)
	}
}

func TestTipoNoPermitido(t *testing.T) {
	d := newTestHandler(t)
	mux, pub := d.mux, d.pub

	// Un GIF real: firma válida, formato no aceptado.
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\xff\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x00;")
	rec := upload(t, mux, "yin-barber", "animado.gif", gif)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, se esperaba 415", rec.Code)
	}
	if len(pub.published) != 0 {
		t.Error("no debe publicarse nada si el formato se rechaza")
	}
}

func TestExtensionMentirosaNoEnganaAlServicio(t *testing.T) {
	mux := newTestHandler(t).mux

	// Se declara .jpg pero el contenido es texto: manda el contenido.
	rec := upload(t, mux, "yin-barber", "trampa.jpg", []byte("esto no es una imagen"))
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, se esperaba 415", rec.Code)
	}
}

func TestArchivoDemasiadoGrande(t *testing.T) {
	// Límite pequeño a propósito: lo que se prueba es la respuesta 413, no
	// cuánto llega a pesar un JPEG concreto.
	const limit = 4096
	d := newTestHandlerWithLimit(t, limit)
	mux, pub := d.mux, d.pub

	big := encodeJPEG(t, 800, 800)
	if len(big) <= limit {
		t.Fatalf("la imagen de prueba (%d B) no supera el límite de %d B", len(big), limit)
	}

	rec := upload(t, mux, "yin-barber", "enorme.jpg", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, se esperaba 413", rec.Code)
	}
	if len(pub.published) != 0 {
		t.Error("no debe publicarse nada si la imagen se rechaza por tamaño")
	}
}

func TestBusinessIDFaltante(t *testing.T) {
	d := newTestHandler(t)
	mux, pub := d.mux, d.pub

	rec := upload(t, mux, "", "corte.jpg", encodeJPEG(t, 100, 100))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
	if len(pub.published) != 0 {
		t.Error("no debe publicarse nada sin businessId")
	}
}

func TestArchivoFaltante(t *testing.T) {
	mux := newTestHandler(t).mux

	rec := upload(t, mux, "yin-barber", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}

func TestBusinessIDConPathTraversalRechazado(t *testing.T) {
	mux := newTestHandler(t).mux

	for _, id := range []string{"../otro", "/etc", "yin/../salon", "Yin Barber", ".."} {
		rec := upload(t, mux, id, "corte.jpg", encodeJPEG(t, 100, 100))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("businessId %q devolvió %d, se esperaba 400", id, rec.Code)
		}
	}
}

func TestAislamientoEntreNegocios(t *testing.T) {
	d := newTestHandler(t)
	mux, store := d.mux, d.store

	yin := decodeUpload(t, upload(t, mux, "yin-barber", "a.jpg", encodeJPEG(t, 200, 200)))
	maria := decodeUpload(t, upload(t, mux, "salon-maria", "b.jpg", encodeJPEG(t, 200, 200)))

	if yin.ID == maria.ID {
		t.Fatal("dos subidas distintas recibieron el mismo id")
	}

	// La imagen de un negocio no es alcanzable desde el espacio del otro.
	cruzada := storage.ObjectRef{BusinessID: "salon-maria", ImageID: yin.ID, Name: optimizedName}
	if _, err := store.Open(context.Background(), cruzada); err == nil {
		t.Fatal("un negocio pudo abrir la imagen de otro")
	}
}

func TestServirImagen(t *testing.T) {
	mux := newTestHandler(t).mux
	res := decodeUpload(t, upload(t, mux, "yin-barber", "corte.jpg", encodeJPEG(t, 300, 300)))

	req := httptest.NewRequest(http.MethodGet, res.ImageURL, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/webp" {
		t.Errorf("Content-Type = %q", got)
	}
	if rec.Body.Len() == 0 {
		t.Error("el cuerpo vino vacío")
	}
}

func TestServirImagenInexistente(t *testing.T) {
	mux := newTestHandler(t).mux

	req := httptest.NewRequest(http.MethodGet, "/api/v1/images/yin-barber/noexiste/image.webp", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}
}

func TestSubidaPersisteMetadata(t *testing.T) {
	d := newTestHandler(t)

	res := decodeUpload(t, upload(t, d.mux, "yin-barber", "corte.jpg", encodeJPEG(t, 1200, 900)))

	stored, err := d.repo.ByID(context.Background(), "yin-barber", res.ID)
	if err != nil {
		t.Fatalf("la metadata no se persistió: %v", err)
	}

	if stored.Width != res.Width || stored.Height != res.Height {
		t.Errorf("dimensiones guardadas = %dx%d, respuesta = %dx%d",
			stored.Width, stored.Height, res.Width, res.Height)
	}
	if stored.ImageURL != res.ImageURL || stored.ThumbnailURL != res.ThumbnailURL {
		t.Errorf("URLs guardadas distintas de las devueltas: %+v", stored)
	}
	if stored.ContentType != "image/jpeg" {
		t.Errorf("contentType = %q", stored.ContentType)
	}
	if stored.OriginalSizeBytes <= stored.OutputSizeBytes {
		t.Errorf("el WebP (%d B) no quedó por debajo del original (%d B)",
			stored.OutputSizeBytes, stored.OriginalSizeBytes)
	}
	if stored.ThumbnailSizeBytes <= 0 {
		t.Error("thumbnailSizeBytes vino vacío")
	}
}

func TestFalloDeMetadataNoDevuelveExito(t *testing.T) {
	d := newTestHandler(t)
	d.repo.FailCreate = errors.New("la base de datos no responde")

	rec := upload(t, d.mux, "yin-barber", "corte.jpg", encodeJPEG(t, 400, 400))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, se esperaba 500", rec.Code)
	}
	if len(d.pub.published) != 0 {
		t.Error("no debe publicarse nada si la metadata falló")
	}

	// Compensación: los archivos recién escritos se retiraron.
	entries, err := os.ReadDir(filepath.Join(d.root, "yin-barber"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("quedaron archivos huérfanos: %v", entries)
	}
}

func TestNegocioDesconocidoDevuelve400(t *testing.T) {
	d := newTestHandler(t)
	d.repo.KnownBusinesses = map[string]bool{"yin-barber": true}

	rec := upload(t, d.mux, "negocio-fantasma", "corte.jpg", encodeJPEG(t, 400, 400))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}

func TestListadoDevuelveLasImagenesDelNegocio(t *testing.T) {
	d := newTestHandler(t)

	primera := decodeUpload(t, upload(t, d.mux, "yin-barber", "a.jpg", encodeJPEG(t, 300, 300)))
	time.Sleep(2 * time.Millisecond)
	segunda := decodeUpload(t, upload(t, d.mux, "yin-barber", "b.jpg", encodeJPEG(t, 300, 300)))
	// De otro negocio: no debe aparecer.
	decodeUpload(t, upload(t, d.mux, "salon-maria", "c.jpg", encodeJPEG(t, 300, 300)))

	list := listImages(t, d.mux, "yin-barber")
	if len(list.Items) != 2 {
		t.Fatalf("len = %d, se esperaban 2: %+v", len(list.Items), list.Items)
	}

	// Más recientes primero.
	if list.Items[0].ID != segunda.ID || list.Items[1].ID != primera.ID {
		t.Errorf("orden inesperado: %s, %s", list.Items[0].ID, list.Items[1].ID)
	}
	for _, item := range list.Items {
		if item.BusinessID != "yin-barber" {
			t.Errorf("se coló una imagen de %q", item.BusinessID)
		}
		if item.ImageURL == "" || item.ThumbnailURL == "" || item.SizeBytes <= 0 {
			t.Errorf("elemento incompleto: %+v", item)
		}
		if item.CreatedAt.IsZero() {
			t.Errorf("createdAt vacío en %s", item.ID)
		}
	}
}

func TestListadoVacio(t *testing.T) {
	d := newTestHandler(t)

	list := listImages(t, d.mux, "taller-juan")
	if list.Items == nil {
		t.Fatal("items no debe ser null")
	}
	if len(list.Items) != 0 {
		t.Errorf("len = %d, se esperaba 0", len(list.Items))
	}
}

func TestListadoRechazaBusinessIDInvalido(t *testing.T) {
	mux := newTestHandler(t).mux

	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/Yin%20Barber/images", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}

func listImages(t *testing.T, mux *http.ServeMux, businessID string) ListResponse {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/"+businessID+"/images", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}

	var list ListResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return list
}
