package httpx

import (
	"net/http"
	"strings"
)

// WithCORS permite que el frontend (otro origen) llame a la API.
//
// La lista de orígenes viene de configuración y se compara exacta: nada de
// comodines. Un `*` permanente convertiría cualquier página en cliente de la
// API, y eso deja de ser aceptable en cuanto haya datos de un negocio real
// detrás.
func WithCORS(allowedOrigins []string, next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if o := strings.TrimSpace(origin); o != "" {
			allowed[o] = true
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			// El origen depende de la petición: sin esto, una caché podría
			// servir la cabecera de un origen a otro distinto.
			w.Header().Add("Vary", "Origin")
			// Deben estar TODOS los métodos que la API expone: el navegador
			// bloquea en el preflight cualquiera que no aparezca aquí, aunque el
			// endpoint exista y responda.
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			// X-CSRF-Token debe estar permitido o el preflight rechazará las
			// escrituras autenticadas.
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
			// La sesión viaja en cookie, así que el navegador necesita permiso
			// explícito para enviarla. Solo es válido con un origen concreto,
			// nunca con comodín: por eso la lista es de orígenes exactos.
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "600")
		}

		// El preflight se responde aquí y no llega a los handlers. Si el origen
		// no está permitido, sale sin cabeceras CORS y el navegador lo bloquea.
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
