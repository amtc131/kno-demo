package whatsapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// SignatureHeader es donde Meta manda la firma del payload.
const SignatureHeader = "X-Hub-Signature-256"

const signaturePrefix = "sha256="

/*
 * VerifySignature comprueba que el cuerpo viene de Meta.
 *
 * Meta firma cada notificación con HMAC-SHA256 usando el App Secret y la manda
 * en X-Hub-Signature-256 con el prefijo "sha256=". Es la única prueba de que el
 * webhook —que está abierto a internet— no lo está llamando cualquiera.
 *
 * Dos detalles que hacen que esto sirva de algo:
 *
 *   - El HMAC se calcula sobre los BYTES CRUDOS del cuerpo, antes de parsear
 *     nada. Serializar de nuevo el JSON daría otros bytes y otra firma.
 *   - La comparación es en tiempo constante. Comparar con == filtraría, por
 *     tiempo, cuántos caracteres iniciales acertó quien lo intenta.
 */
func VerifySignature(appSecret string, body []byte, header string) bool {
	if appSecret == "" || header == "" {
		return false
	}

	// El prefijo no distingue mayúsculas en la práctica; el dígito hexadecimal
	// tampoco, así que se normaliza antes de comparar.
	header = strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(header), signaturePrefix) {
		return false
	}
	sent, err := hex.DecodeString(strings.ToLower(header[len(signaturePrefix):]))
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)

	return hmac.Equal(sent, mac.Sum(nil))
}

// Sign devuelve la cabecera que Meta enviaría para ese cuerpo. Existe para los
// tests: es la única forma de simular una petición legítima sin llamar a Meta.
func Sign(appSecret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}
