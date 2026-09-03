/*
 * Error tipado del proveedor.
 *
 * Transporta lo justo para diagnosticar —el código HTTP y un mensaje corto—
 * sin arrastrar el cuerpo entero de la respuesta, que puede traer datos de la
 * cuenta o fragmentos de la credencial. El bot solo mira que sea un error; la
 * utilidad de diagnóstico sí imprime el detalle sanitizado.
 */
package ai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// maxProviderMessageLen acota el mensaje del proveedor. Lo que importa es la
// primera frase ("model not found", "invalid argument"), no el volcado entero.
const maxProviderMessageLen = 200

// APIError es una respuesta no-2xx del proveedor.
type APIError struct {
	StatusCode int
	// Message es el texto del proveedor ya recortado y sin credenciales.
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("ai: la API respondió %d", e.StatusCode)
	}
	return fmt.Sprintf("ai: la API respondió %d: %s", e.StatusCode, e.Message)
}

/*
 * secretLike reconoce lo que parece una credencial: tiradas largas de
 * caracteres de clave, con o sin el prefijo de Google.
 *
 * Es deliberadamente amplio. Perder una palabra del mensaje de error es barato;
 * imprimir una clave, no.
 */
var secretLike = regexp.MustCompile(`(AIza[0-9A-Za-z_\-]{10,}|[0-9A-Za-z_\-]{32,})`)

// sanitizeProviderMessage extrae error.message del cuerpo, lo recorta y le
// quita cualquier cosa con pinta de credencial.
func sanitizeProviderMessage(payload []byte) string {
	var decoded struct {
		Error struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}

	message := ""
	if err := json.Unmarshal(payload, &decoded); err == nil {
		message = strings.TrimSpace(decoded.Error.Message)
		if message == "" {
			message = strings.TrimSpace(decoded.Error.Status)
		}
	}
	if message == "" {
		// Cuerpo que no es el JSON de error esperado: no se copia nada de él.
		return ""
	}

	message = strings.Join(strings.Fields(message), " ")
	message = secretLike.ReplaceAllString(message, "[oculto]")

	if len(message) > maxProviderMessageLen {
		message = message[:maxProviderMessageLen] + "…"
	}
	return message
}
