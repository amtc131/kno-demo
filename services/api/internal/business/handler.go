package business

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/amtc131/kno-demo/services/api/internal/httpx"
)

// Handler expone los negocios por HTTP.
type Handler struct {
	repo   Repository
	logger *slog.Logger
}

func NewHandler(repo Repository, logger *slog.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}

// Register engancha las rutas del recurso en el mux recibido.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/businesses/{slug}", h.getBySlug)
}

func (h *Handler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "falta el slug del negocio")
		return
	}

	b, err := h.repo.BySlug(r.Context(), slug)
	if errors.Is(err, ErrNotFound) {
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

	httpx.JSON(w, http.StatusOK, b)
}
