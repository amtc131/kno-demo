package gallery

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/amtc131/kno-demo/services/api/internal/httpx"
	"github.com/amtc131/kno-demo/services/api/internal/imageclient"
)

/*
 * Subida de imágenes desde el panel del dueño.
 *
 * El navegador nunca habla con el servicio de imágenes: sube aquí, la API
 * autoriza (sesión + CSRF + CanManage) y reenvía. El businessId es SIEMPRE el
 * de la URL ya autorizada; si el multipart trae uno, se ignora. Así no existe
 * ninguna combinación de campos que permita subir al negocio de otro.
 *
 * La imagen llega como borrador: published=false. Publicar es un PATCH aparte y
 * explícito, para que nada aparezca en la web pública por el simple hecho de
 * haberse subido.
 */

// uploadMemoryLimit es lo que multipart mantiene en RAM; el resto va a disco
// temporal. El tamaño total ya está acotado por MaxBytesReader.
const uploadMemoryLimit = 4 << 20

// WithUploads habilita POST .../gallery/upload. Sin cliente configurado la ruta
// existe pero responde 503: es más claro que un 404 cuando falta la variable de
// entorno.
//
// maxUploadBytes acota la petición entrante y debe ser menor o igual que el
// MAX_UPLOAD_BYTES del servicio de imágenes; si no, una imagen aceptada aquí
// podría rebotar allí por unos bytes de sobrecarga del multipart.
func (h *AdminHandler) WithUploads(client imageclient.Client, maxUploadBytes int64) *AdminHandler {
	h.images = client
	h.maxUploadBytes = maxUploadBytes
	return h
}

func (h *AdminHandler) upload(w http.ResponseWriter, r *http.Request) {
	businessID, ok := h.authorize(w, r)
	if !ok {
		return
	}

	if h.images == nil || h.maxUploadBytes <= 0 {
		h.logger.Error("subida pedida sin cliente de imágenes configurado")
		httpx.Error(w, http.StatusServiceUnavailable, "uploads_disabled",
			"las subidas no están disponibles en este momento")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	if err := r.ParseMultipartForm(uploadMemoryLimit); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large",
				"la imagen supera el tamaño máximo permitido")
			return
		}
		httpx.Error(w, http.StatusBadRequest, "invalid_body",
			"se esperaba multipart/form-data con el campo file")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "missing_file", "el campo file es obligatorio")
		return
	}
	defer file.Close()

	// title es opcional al subir: el borrador puede titularse al publicarlo.
	// altText igual. Solo se comprueba la longitud, como en el resto del panel.
	title := strings.TrimSpace(r.FormValue("title"))
	altText := strings.TrimSpace(r.FormValue("altText"))
	if msg, ok := validateUploadTitle(title); !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if msg, ok := validateAltText(altText); !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	/*
	 * La posición se calcula ANTES de subir, a propósito: es la única consulta
	 * a la base que hace falta antes del envío, y hacerla aquí evita subir una
	 * imagen que después no se podría registrar porque la base no responde.
	 * Va al final de la galería; reordenar es otra historia y no toca aún.
	 */
	position, err := h.nextPosition(r, businessID)
	if err != nil {
		h.logger.Error("no se pudo calcular la posición",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo subir la imagen")
		return
	}

	id, err := newGalleryItemID()
	if err != nil {
		h.logger.Error("no se pudo generar el id", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo subir la imagen")
		return
	}

	result, err := h.images.Upload(r.Context(), businessID, imageclient.File{
		Name:        header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		Content:     file,
	})
	if err != nil {
		h.writeUploadError(w, businessID, err)
		return
	}

	item := Item{
		BusinessID:    businessID,
		GalleryItemID: id,
		ImageID:       result.ImageID,
		Title:         title,
		AltText:       altText,
		Position:      position,
		// Siempre borrador. No hay campo del formulario que cambie esto.
		Published: false,
	}

	if err := h.repo.Create(r.Context(), item); err != nil {
		/*
		 * Fallo parcial: la imagen ya está guardada y procesada, pero su
		 * elemento de galería no.
		 *
		 * No se compensa borrando: el servicio de imágenes no expone borrado, y
		 * añadir un endpoint interno de escritura solo para esto sería más
		 * superficie de la que el problema justifica. Queda una imagen huérfana
		 * —una fila en `images` y sus archivos— que no se muestra en ninguna
		 * parte, porque la galería pública y la administrativa se leen desde
		 * `gallery_items`.
		 *
		 * Se registra image_id y business_id para poder limpiarla o recuperarla:
		 * el dueño puede recuperarla con el POST .../gallery ya existente
		 * pasando ese imageId, sin volver a subir el archivo.
		 */
		h.logger.Error("imagen huérfana: se subió pero no se pudo crear el elemento de galería",
			slog.String("business_id", businessID),
			slog.String("image_id", result.ImageID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"la imagen se subió pero no se pudo añadir a la galería")
		return
	}

	created, err := h.repo.ByID(r.Context(), businessID, id)
	if err != nil {
		h.logger.Error("no se pudo releer el elemento creado",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo subir la imagen")
		return
	}

	h.logger.Info("imagen subida a la galería",
		slog.String("business_id", businessID),
		slog.String("image_id", result.ImageID),
		slog.String("gallery_item_id", id),
		slog.Int("size_bytes", result.SizeBytes),
	)

	httpx.JSON(w, http.StatusCreated, h.toAdminResponse(created))
}

// validateUploadTitle solo limita la longitud: al subir, el título es
// opcional. A diferencia de crear el elemento a mano, aquí lo que importa es
// que el archivo quede guardado; titularlo puede esperar a publicarlo.
func validateUploadTitle(title string) (string, bool) {
	if utf8.RuneCountInString(title) > maxTitleLength {
		return fmt.Sprintf("title no puede pasar de %d caracteres", maxTitleLength), false
	}
	return "", true
}

// nextPosition deja la imagen al final: una más que la mayor existente. Sin
// reordenar y sin huecos raros; determinista con lo que ya hay.
func (h *AdminHandler) nextPosition(r *http.Request, businessID string) (int, error) {
	items, err := h.repo.ListByBusiness(r.Context(), businessID)
	if err != nil {
		return 0, err
	}

	next := 0
	for _, item := range items {
		if item.Position >= next {
			next = item.Position + 1
		}
	}
	if next > maxPosition {
		next = maxPosition
	}
	return next, nil
}

/*
 * writeUploadError traduce lo que devolvió el servicio de imágenes.
 *
 * Lo que es culpa de quien sube (formato, tamaño, archivo corrupto) se propaga
 * con su estado y su mensaje: son errores accionables. Lo demás —5xx, timeout,
 * respuesta ininteligible— se convierte en 502/504, porque desde fuera es un
 * fallo de la API, no del cliente, y los detalles se quedan en el log.
 */
func (h *AdminHandler) writeUploadError(w http.ResponseWriter, businessID string, err error) {
	log := h.logger.With(slog.String("business_id", businessID))

	var remote *imageclient.RemoteError
	if errors.As(err, &remote) {
		switch remote.StatusCode {
		case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
			log.Warn("el servicio de imágenes rechazó la subida",
				slog.Int("status", remote.StatusCode),
				slog.String("code", remote.Code),
			)
			httpx.Error(w, remote.StatusCode, remote.Code, remote.Message)
			return
		default:
			log.Error("el servicio de imágenes falló",
				slog.Int("status", remote.StatusCode),
				slog.String("code", remote.Code),
			)
			httpx.Error(w, http.StatusBadGateway, "image_service_error",
				"el servicio de imágenes no pudo procesar la subida")
			return
		}
	}

	if errors.Is(err, imageclient.ErrTimeout) {
		log.Error("el servicio de imágenes tardó demasiado", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusGatewayTimeout, "image_service_timeout",
			"el servicio de imágenes tardó demasiado en responder")
		return
	}

	// ErrUnavailable, ErrBadResponse y cualquier otro fallo interno del cliente.
	log.Error("no se pudo subir la imagen", slog.String("error", err.Error()))
	httpx.Error(w, http.StatusBadGateway, "image_service_unavailable",
		"el servicio de imágenes no está disponible")
}
