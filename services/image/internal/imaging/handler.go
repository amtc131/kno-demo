// Package imaging expone el servicio de imágenes por HTTP.
//
// El procesamiento es síncrono: se sube, se procesa y se responde. No hay cola
// ni trabajos en segundo plano, y con subidas puntuales de pocos MB no hacen
// falta todavía.
package imaging

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/image/internal/httpx"
	"github.com/amtc131/kno-demo/services/image/internal/metadata"
	"github.com/amtc131/kno-demo/services/image/internal/storage"
)

// Nombres fijos dentro del directorio de cada imagen.
const (
	optimizedName = "image.webp"
	thumbnailName = "thumbnail.webp"
	sourcePrefix  = "source"
)

// allowedTypes son los formatos que el servicio acepta procesar. Se comprueba
// contra el contenido real del archivo, no contra lo que declare el cliente.
var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// memoryLimit es lo que multipart mantiene en RAM; el resto va a disco
// temporal. El tamaño total ya está acotado por MaxBytesReader.
const memoryLimit = 4 << 20

type Handler struct {
	processor Processor
	store     storage.Storage
	repo      metadata.Repository
	publisher events.Publisher
	logger    *slog.Logger
	maxBytes  int64
}

func NewHandler(
	processor Processor,
	store storage.Storage,
	repo metadata.Repository,
	publisher events.Publisher,
	logger *slog.Logger,
	maxBytes int64,
) *Handler {
	return &Handler{
		processor: processor,
		store:     store,
		repo:      repo,
		publisher: publisher,
		logger:    logger,
		maxBytes:  maxBytes,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/images", h.upload)
	mux.HandleFunc("GET /api/v1/businesses/{businessId}/images", h.list)
	// Servir los archivos es de desarrollo: con almacenamiento en la nube, las
	// URLs apuntarán directamente al bucket o al CDN.
	mux.HandleFunc("GET /api/v1/images/{businessId}/{imageId}/{name}", h.serve)
}

// UploadResponse es el contrato de POST /api/v1/images.
type UploadResponse struct {
	ID           string `json:"id"`
	BusinessID   string `json:"businessId"`
	Status       string `json:"status"`
	ImageURL     string `json:"imageUrl"`
	ThumbnailURL string `json:"thumbnailUrl"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	SizeBytes    int    `json:"sizeBytes"`
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	r.Body = http.MaxBytesReader(w, r.Body, h.maxBytes)
	if err := r.ParseMultipartForm(memoryLimit); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large",
				"la imagen supera el tamaño máximo permitido")
			return
		}
		httpx.Error(w, http.StatusBadRequest, "invalid_body",
			"se esperaba multipart/form-data con los campos businessId e image")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	// El businessId es la frontera del tenant y además parte de la ruta en
	// disco: se valida antes de usarlo para nada.
	businessID := strings.TrimSpace(r.FormValue("businessId"))
	if businessID == "" {
		httpx.Error(w, http.StatusBadRequest, "missing_business_id", "businessId es obligatorio")
		return
	}
	if !storage.ValidSegment(businessID) {
		httpx.Error(w, http.StatusBadRequest, "invalid_business_id",
			"businessId solo admite minúsculas, dígitos, punto, guion y guion bajo")
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "missing_file", "el campo image es obligatorio")
		return
	}
	defer file.Close()

	source, err := io.ReadAll(file)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large",
				"la imagen supera el tamaño máximo permitido")
			return
		}
		httpx.Error(w, http.StatusBadRequest, "unreadable_file", "no se pudo leer el archivo")
		return
	}
	if len(source) == 0 {
		httpx.Error(w, http.StatusBadRequest, "empty_file", "el archivo llegó vacío")
		return
	}

	// El tipo se deduce del contenido: la cabecera del cliente puede mentir.
	contentType := http.DetectContentType(source)
	extension, ok := allowedTypes[contentType]
	if !ok {
		httpx.Error(w, http.StatusUnsupportedMediaType, "unsupported_type",
			"formato no soportado: se aceptan image/jpeg, image/png e image/webp")
		return
	}

	imageID := newImageID()
	log := h.logger.With(
		slog.String("image_id", imageID),
		slog.String("business_id", businessID),
		slog.Int("original_size", len(source)),
	)

	output, err := h.processor.Process(source)
	if err != nil {
		log.Error("no se pudo procesar la imagen",
			slog.String("error", err.Error()),
			slog.Duration("duration", time.Since(start)),
		)
		if errors.Is(err, ErrDecode) {
			httpx.Error(w, http.StatusBadRequest, "invalid_image", "el archivo no es una imagen válida")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "processing_failed",
			"no se pudo procesar la imagen")
		return
	}

	files := []struct {
		name string
		data []byte
	}{
		{sourcePrefix + extension, source},
		{optimizedName, output.Image},
		{thumbnailName, output.Thumbnail},
	}

	for _, f := range files {
		ref := storage.ObjectRef{BusinessID: businessID, ImageID: imageID, Name: f.name}
		if err := h.store.Save(r.Context(), ref, f.data); err != nil {
			log.Error("no se pudo guardar el archivo",
				slog.String("file", f.name),
				slog.String("error", err.Error()),
				slog.Duration("duration", time.Since(start)),
			)
			httpx.Error(w, http.StatusInternalServerError, "storage_failed",
				"no se pudo guardar la imagen")
			return
		}
	}

	imageRef := storage.ObjectRef{BusinessID: businessID, ImageID: imageID, Name: optimizedName}
	thumbnailRef := storage.ObjectRef{BusinessID: businessID, ImageID: imageID, Name: thumbnailName}

	imageURL := h.store.URL(imageRef)
	thumbnailURL := h.store.URL(thumbnailRef)

	/*
	 * Metadata al final, cuando los archivos ya están en su sitio.
	 *
	 * Si la inserción falla se borran los archivos recién escritos y se
	 * responde error: es preferible perder una subida a dejar una fila que
	 * apunte a nada, o archivos que nadie sabe que existen. No hay transacción
	 * distribuida; el borrado es la compensación, y si también falla queda
	 * registrado para poder limpiarlo.
	 */
	record := metadata.Image{
		BusinessID: businessID,
		ImageID:    imageID,
		// La ruta es lo estable; la URL queda como referencia del momento.
		ImagePath:          h.store.Key(imageRef),
		ThumbnailPath:      h.store.Key(thumbnailRef),
		ImageURL:           imageURL,
		ThumbnailURL:       thumbnailURL,
		Width:              output.Width,
		Height:             output.Height,
		OriginalSizeBytes:  int64(len(source)),
		OutputSizeBytes:    int64(len(output.Image)),
		ThumbnailSizeBytes: int64(len(output.Thumbnail)),
		ContentType:        contentType,
	}

	if err := h.repo.Create(r.Context(), record); err != nil {
		if rmErr := h.store.RemoveAll(r.Context(), businessID, imageID); rmErr != nil {
			log.Error("quedaron archivos huérfanos: falló la metadata y también su limpieza",
				slog.String("error", rmErr.Error()))
		}

		if errors.Is(err, metadata.ErrUnknownBusiness) {
			log.Warn("subida para un negocio inexistente", slog.String("error", err.Error()))
			httpx.Error(w, http.StatusBadRequest, "unknown_business",
				"el negocio indicado no existe")
			return
		}

		log.Error("no se pudo guardar la metadata",
			slog.String("error", err.Error()),
			slog.Duration("duration", time.Since(start)),
		)
		httpx.Error(w, http.StatusInternalServerError, "metadata_failed",
			"no se pudo registrar la imagen")
		return
	}

	event, err := events.New(events.TypeImageSubmitted, businessID, map[string]any{
		"imageId":   imageID,
		"width":     output.Width,
		"height":    output.Height,
		"sizeBytes": len(output.Image),
	})
	if err == nil {
		// Best-effort: que el bus falle no invalida una imagen ya guardada.
		if err := h.publisher.Publish(r.Context(), event); err != nil {
			log.Warn("no se pudo publicar el evento", slog.String("error", err.Error()))
		}
	}

	log.Info("imagen procesada",
		slog.Int("output_size", len(output.Image)),
		slog.Int("thumbnail_size", len(output.Thumbnail)),
		slog.Int("width", output.Width),
		slog.Int("height", output.Height),
		slog.Duration("duration", time.Since(start)),
	)

	httpx.JSON(w, http.StatusCreated, UploadResponse{
		ID:           imageID,
		BusinessID:   businessID,
		Status:       "ready",
		ImageURL:     imageURL,
		ThumbnailURL: thumbnailURL,
		Width:        output.Width,
		Height:       output.Height,
		SizeBytes:    len(output.Image),
	})
}

// ImageItem es cada elemento del listado.
type ImageItem struct {
	ID           string    `json:"id"`
	BusinessID   string    `json:"businessId"`
	ImageURL     string    `json:"imageUrl"`
	ThumbnailURL string    `json:"thumbnailUrl"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	SizeBytes    int64     `json:"sizeBytes"`
	CreatedAt    time.Time `json:"createdAt"`
}

// ListResponse es el contrato de GET /api/v1/businesses/{businessId}/images.
type ListResponse struct {
	Items []ImageItem `json:"items"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	businessID := r.PathValue("businessId")
	if !storage.ValidSegment(businessID) {
		httpx.Error(w, http.StatusBadRequest, "invalid_business_id",
			"businessId solo admite minúsculas, dígitos, punto, guion y guion bajo")
		return
	}

	// La consulta va siempre acotada por negocio; no existe forma de listar
	// imágenes sin decir de quién son.
	images, err := h.repo.ListByBusiness(r.Context(), businessID)
	if err != nil {
		h.logger.Error("no se pudieron listar las imágenes",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudieron listar las imágenes")
		return
	}

	items := make([]ImageItem, 0, len(images))
	for _, img := range images {
		items = append(items, ImageItem{
			ID:           img.ImageID,
			BusinessID:   img.BusinessID,
			ImageURL:     img.ImageURL,
			ThumbnailURL: img.ThumbnailURL,
			Width:        img.Width,
			Height:       img.Height,
			SizeBytes:    img.OutputSizeBytes,
			CreatedAt:    img.CreatedAt,
		})
	}

	httpx.JSON(w, http.StatusOK, ListResponse{Items: items})
}

func (h *Handler) serve(w http.ResponseWriter, r *http.Request) {
	ref := storage.ObjectRef{
		BusinessID: r.PathValue("businessId"),
		ImageID:    r.PathValue("imageId"),
		Name:       r.PathValue("name"),
	}

	reader, err := h.store.Open(r.Context(), ref)
	if errors.Is(err, storage.ErrInvalidRef) {
		httpx.Error(w, http.StatusBadRequest, "invalid_path", "la ruta solicitada no es válida")
		return
	}
	if errors.Is(err, storage.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "la imagen no existe")
		return
	}
	if err != nil {
		h.logger.Error("no se pudo abrir la imagen", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo servir la imagen")
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", contentTypeFor(ref.Name))
	// Cada imagen vive en su propio directorio con id aleatorio: el contenido
	// de una URL nunca cambia, así que se puede cachear sin miedo.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

	if _, err := io.Copy(w, reader); err != nil {
		h.logger.Warn("la respuesta se cortó", slog.String("error", err.Error()))
	}
}

func contentTypeFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".webp":
		return "image/webp"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}

// newImageID genera el identificador del directorio de la imagen.
func newImageID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "img" + time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}
