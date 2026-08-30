// Package httpx reúne el andamiaje HTTP del servicio: respuestas JSON, health
// check, logging y un servidor con timeouts sensatos.
//
// Cada servicio tiene su copia a propósito. Son ~80 líneas y evolucionan por
// separado; extraerlas a un paquete compartido acoplaría los tres servicios
// antes de saber si realmente necesitan la misma forma.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// JSON escribe una respuesta JSON con el estado indicado.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// La cabecera ya salió: solo queda dejar rastro.
		slog.Error("no se pudo escribir la respuesta", slog.String("error", err.Error()))
	}
}

// ErrorBody es la forma única de los errores de la API.
type ErrorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Error responde con el cuerpo de error estándar.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{Error: code, Message: message})
}

// HealthResponse es lo que devuelve GET /health.
type HealthResponse struct {
	Status  string            `json:"status"`
	Service string            `json:"service"`
	Time    time.Time         `json:"time"`
	Details map[string]string `json:"details,omitempty"`
}

// Health devuelve el handler de /health. `details` permite exponer el estado de
// las dependencias sin que este paquete sepa cuáles son.
func Health(service string, details func() map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := HealthResponse{
			Status:  "ok",
			Service: service,
			Time:    time.Now().UTC(),
		}
		if details != nil {
			res.Details = details()
		}
		JSON(w, http.StatusOK, res)
	}
}

// statusRecorder captura el código de estado para poder registrarlo.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// WithLogging registra cada petición con su estado y duración.
func WithLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		logger.LogAttrs(r.Context(), slog.LevelInfo, "http",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
		)
	})
}

// NewServer arma el servidor con timeouts explícitos: un servidor HTTP sin
// timeouts es una fuga de conexiones esperando a ocurrir.
func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
