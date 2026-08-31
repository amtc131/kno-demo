package gallery

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/amtc131/kno-demo/services/api/internal/business"
	"github.com/amtc131/kno-demo/services/api/internal/httpx"
)

// Handler expone la galería pública de un negocio.
type Handler struct {
	repo       Repository
	businesses business.Repository
	// imageBaseURL antepone el host de las imágenes. Vacío deja las URLs
	// relativas. Se aplica al responder, así que cambiar de entorno no obliga a
	// tocar ninguna fila.
	imageBaseURL string
	logger       *slog.Logger
}

func NewHandler(
	repo Repository,
	businesses business.Repository,
	imageBaseURL string,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		repo:         repo,
		businesses:   businesses,
		imageBaseURL: imageBaseURL,
		logger:       logger,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/businesses/{slug}/gallery", h.listPublished)
}

// ItemResponse es cada elemento de la galería pública.
type ItemResponse struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	AltText      string `json:"altText"`
	ImageURL     string `json:"imageUrl"`
	ThumbnailURL string `json:"thumbnailUrl"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Position     int    `json:"position"`
}

// ListResponse es el contrato de GET /api/v1/businesses/{slug}/gallery.
type ListResponse struct {
	Items []ItemResponse `json:"items"`
}

func (h *Handler) listPublished(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "falta el slug del negocio")
		return
	}

	// El slug se resuelve primero: la galería siempre se pide de un negocio
	// concreto, y si no existe la respuesta es la misma que en el resto de la API.
	b, err := h.businesses.BySlug(r.Context(), slug)
	if errors.Is(err, business.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "no existe un negocio con ese slug")
		return
	}
	if err != nil {
		h.logger.Error("fallo al resolver el negocio",
			slog.String("slug", slug),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo resolver el negocio")
		return
	}

	items, err := h.repo.ListPublishedByBusiness(r.Context(), b.ID)
	if err != nil {
		h.logger.Error("fallo al listar la galería",
			slog.String("business_id", b.ID),
			slog.String("error", err.Error()),
		)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "no se pudo cargar la galería")
		return
	}

	httpx.JSON(w, http.StatusOK, ListResponse{Items: h.toResponse(items)})
}

func (h *Handler) toResponse(items []Item) []ItemResponse {
	out := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, ItemResponse{
			ID:           item.GalleryItemID,
			Title:        item.Title,
			AltText:      item.AltText,
			ImageURL:     imageURL(h.imageBaseURL, item.ImagePath),
			ThumbnailURL: imageURL(h.imageBaseURL, item.ThumbnailPath),
			Width:        item.Width,
			Height:       item.Height,
			Position:     item.Position,
		})
	}
	return out
}

// imageURL compone la dirección pública a partir de la ruta guardada. Está
// aquí, y no en el modelo, porque el prefijo depende del entorno y solo se
// conoce al responder. Lo comparten la vista pública y la administrativa.
func imageURL(base, path string) string {
	if path == "" {
		return ""
	}
	return base + "/api/v1/images/" + path
}
