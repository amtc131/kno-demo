package gallery

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/amtc131/kno-demo/services/api/internal/auth"
	"github.com/amtc131/kno-demo/services/api/internal/httpx"
	"github.com/amtc131/kno-demo/services/api/internal/imageclient"
)

// Límites de validación. No hay framework: son cuatro comprobaciones a mano.
const (
	maxTitleLength   = 120
	maxAltTextLength = 300
	maxPosition      = 10_000
	maxAdminBody     = 8 << 10
)

// AdminHandler expone la galería al dueño del negocio: incluye borradores y
// permite crear, editar y quitar elementos.
//
// El handler público (`Handler`) queda intacto y sin autenticación.
type AdminHandler struct {
	repo    Repository
	authSvc *auth.Service
	// imageBaseURL compone las URLs al responder, igual que en la vista pública.
	imageBaseURL string
	logger       *slog.Logger

	// images y maxUploadBytes los pone WithUploads; ver upload.go. Sin ellos la
	// ruta de subida responde 503 y el resto del panel funciona igual.
	images         imageclient.Client
	maxUploadBytes int64
}

func NewAdminHandler(
	repo Repository,
	authSvc *auth.Service,
	imageBaseURL string,
	logger *slog.Logger,
) *AdminHandler {
	return &AdminHandler{repo: repo, authSvc: authSvc, imageBaseURL: imageBaseURL, logger: logger}
}

/*
 * Register monta las rutas administrativas.
 *
 * Todas exigen sesión. Las que modifican estado añaden CSRF; el GET no lo
 * necesita porque no cambia nada. Encima de eso, cada handler comprueba
 * CanManage: que la URL traiga un businessId no significa que quien pregunta
 * pueda tocarlo.
 */
func (h *AdminHandler) Register(mux *http.ServeMux) {
	const collection = "/api/v1/admin/businesses/{businessId}/gallery"
	const item = collection + "/{galleryItemId}"

	mux.Handle("GET "+collection, h.authenticated(h.list))
	mux.Handle("POST "+collection, h.writable(h.create))
	// Subir un archivo es una escritura más: misma cadena de autorización.
	mux.Handle("POST "+collection+"/upload", h.writable(h.upload))
	mux.Handle("PATCH "+item, h.writable(h.update))
	mux.Handle("DELETE "+item, h.writable(h.remove))
}

// authenticated exige sesión válida.
func (h *AdminHandler) authenticated(next http.HandlerFunc) http.Handler {
	return h.authSvc.RequireAuth(h.logger, next)
}

// writable exige además token CSRF: son las operaciones que cambian estado.
func (h *AdminHandler) writable(next http.HandlerFunc) http.Handler {
	return h.authSvc.RequireAuth(h.logger, auth.RequireCSRF(next))
}

/*
 * authorize resuelve el negocio de la URL y comprueba que el usuario de la
 * sesión pueda administrarlo.
 *
 * Devuelve el mismo 403 tanto si el negocio no existe como si existe pero no es
 * suyo: distinguirlos permitiría averiguar qué negocios hay dados de alta.
 */
func (h *AdminHandler) authorize(w http.ResponseWriter, r *http.Request) (string, bool) {
	businessID := r.PathValue("businessId")
	if businessID == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "falta el negocio")
		return "", false
	}

	user, ok := auth.UserFrom(r.Context())
	if !ok {
		// No debería ocurrir: RequireAuth ya lo garantiza.
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "necesitas iniciar sesión")
		return "", false
	}

	allowed, err := h.authSvc.CanManage(r.Context(), user.ID, businessID)
	if err != nil {
		h.logger.Error("no se pudo comprobar la autorización",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudo comprobar la autorización")
		return "", false
	}
	if !allowed {
		httpx.Error(w, http.StatusForbidden, "forbidden", "no administras ese negocio")
		return "", false
	}

	return businessID, true
}

// AdminItemResponse añade a la vista pública lo que solo el dueño necesita.
type AdminItemResponse struct {
	ItemResponse
	ImageID   string `json:"imageId"`
	Published bool   `json:"published"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type adminListResponse struct {
	Items []AdminItemResponse `json:"items"`
}

func (h *AdminHandler) list(w http.ResponseWriter, r *http.Request) {
	businessID, ok := h.authorize(w, r)
	if !ok {
		return
	}

	// ListByBusiness incluye borradores; el orden es el mismo que en público.
	items, err := h.repo.ListByBusiness(r.Context(), businessID)
	if err != nil {
		h.logger.Error("fallo al listar la galería",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudo cargar la galería")
		return
	}

	out := make([]AdminItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, h.toAdminResponse(item))
	}
	httpx.JSON(w, http.StatusOK, adminListResponse{Items: out})
}

type createRequest struct {
	ImageID   string `json:"imageId"`
	Title     string `json:"title"`
	AltText   string `json:"altText"`
	Position  int    `json:"position"`
	Published bool   `json:"published"`
}

func (h *AdminHandler) create(w http.ResponseWriter, r *http.Request) {
	businessID, ok := h.authorize(w, r)
	if !ok {
		return
	}

	var req createRequest
	if !decodeBody(w, r, &req) {
		return
	}

	req.ImageID = strings.TrimSpace(req.ImageID)
	req.Title = strings.TrimSpace(req.Title)
	req.AltText = strings.TrimSpace(req.AltText)

	if req.ImageID == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "imageId es obligatorio")
		return
	}
	if msg, ok := validateTitle(req.Title); !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if msg, ok := validateAltText(req.AltText); !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if msg, ok := validatePosition(req.Position); !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	id, err := newGalleryItemID()
	if err != nil {
		h.logger.Error("no se pudo generar el id", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo crear el elemento")
		return
	}

	item := Item{
		BusinessID:    businessID,
		GalleryItemID: id,
		ImageID:       req.ImageID,
		Title:         req.Title,
		AltText:       req.AltText,
		Position:      req.Position,
		Published:     req.Published,
	}

	/*
	 * Que la imagen sea de este negocio no se comprueba con una consulta
	 * previa: lo garantiza la clave foránea compuesta (business_id, image_id).
	 * Una imagen de otro negocio simplemente no tiene fila que case, y el
	 * repositorio traduce esa violación a ErrUnknownImage.
	 */
	if err := h.repo.Create(r.Context(), item); errors.Is(err, ErrUnknownImage) {
		httpx.Error(w, http.StatusBadRequest, "unknown_image",
			"esa imagen no existe para este negocio")
		return
	} else if err != nil {
		h.logger.Error("fallo al crear el elemento",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo crear el elemento")
		return
	}

	created, err := h.repo.ByID(r.Context(), businessID, id)
	if err != nil {
		h.logger.Error("no se pudo releer el elemento creado", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo crear el elemento")
		return
	}

	httpx.JSON(w, http.StatusCreated, h.toAdminResponse(created))
}

/*
 * updateRequest usa punteros para distinguir "no enviado" de un valor cero.
 * Con campos normales, published:false y position:0 serían indistinguibles de
 * omitirlos, y un PATCH parcial acabaría borrando datos.
 *
 * businessId, galleryItemId e imageId no aparecen: no son editables.
 */
type updateRequest struct {
	Title     *string `json:"title"`
	AltText   *string `json:"altText"`
	Position  *int    `json:"position"`
	Published *bool   `json:"published"`
}

func (h *AdminHandler) update(w http.ResponseWriter, r *http.Request) {
	businessID, ok := h.authorize(w, r)
	if !ok {
		return
	}

	var req updateRequest
	if !decodeBody(w, r, &req) {
		return
	}

	changes := Changes{Position: req.Position, Published: req.Published}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if msg, ok := validateTitle(title); !ok {
			httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
			return
		}
		changes.Title = &title
	}
	if req.AltText != nil {
		alt := strings.TrimSpace(*req.AltText)
		if msg, ok := validateAltText(alt); !ok {
			httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
			return
		}
		changes.AltText = &alt
	}
	if req.Position != nil {
		if msg, ok := validatePosition(*req.Position); !ok {
			httpx.Error(w, http.StatusBadRequest, "invalid_request", msg)
			return
		}
	}

	if changes.IsEmpty() {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "no se envió ningún campo editable")
		return
	}

	updated, err := h.repo.Update(r.Context(), businessID, r.PathValue("galleryItemId"), changes)
	if errors.Is(err, ErrNotFound) {
		// Un elemento de otro negocio cae aquí: la consulta lleva business_id,
		// así que para este usuario simplemente no existe.
		httpx.Error(w, http.StatusNotFound, "not_found", "ese elemento no existe")
		return
	}
	if err != nil {
		h.logger.Error("fallo al actualizar el elemento",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudo actualizar el elemento")
		return
	}

	httpx.JSON(w, http.StatusOK, h.toAdminResponse(updated))
}

func (h *AdminHandler) remove(w http.ResponseWriter, r *http.Request) {
	businessID, ok := h.authorize(w, r)
	if !ok {
		return
	}

	// Solo se retira de la galería: la imagen y su fila en `images` siguen ahí,
	// porque puede tener otros usos.
	err := h.repo.Delete(r.Context(), businessID, r.PathValue("galleryItemId"))
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "ese elemento no existe")
		return
	}
	if err != nil {
		h.logger.Error("fallo al eliminar el elemento",
			slog.String("business_id", businessID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudo eliminar el elemento")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) toAdminResponse(item Item) AdminItemResponse {
	return AdminItemResponse{
		ItemResponse: ItemResponse{
			ID:           item.GalleryItemID,
			Title:        item.Title,
			AltText:      item.AltText,
			ImageURL:     imageURL(h.imageBaseURL, item.ImagePath),
			ThumbnailURL: imageURL(h.imageBaseURL, item.ThumbnailPath),
			Width:        item.Width,
			Height:       item.Height,
			Position:     item.Position,
		},
		ImageID:   item.ImageID,
		Published: item.Published,
		CreatedAt: item.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: item.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAdminBody))
	// Un campo desconocido casi siempre es una errata del cliente; avisar es
	// más útil que ignorarlo en silencio.
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "el cuerpo debe ser JSON válido")
		return false
	}
	return true
}

func validateTitle(title string) (string, bool) {
	if title == "" {
		return "title es obligatorio", false
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return fmt.Sprintf("title no puede pasar de %d caracteres", maxTitleLength), false
	}
	return "", true
}

func validateAltText(alt string) (string, bool) {
	if utf8.RuneCountInString(alt) > maxAltTextLength {
		return fmt.Sprintf("altText no puede pasar de %d caracteres", maxAltTextLength), false
	}
	return "", true
}

func validatePosition(position int) (string, bool) {
	if position < 0 || position > maxPosition {
		return fmt.Sprintf("position debe estar entre 0 y %d", maxPosition), false
	}
	return "", true
}

func newGalleryItemID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("gallery: no se pudo generar el id: %w", err)
	}
	return "gal-" + hex.EncodeToString(b[:]), nil
}
