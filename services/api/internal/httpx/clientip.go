package httpx

import (
	"net"
	"net/http"
	"strings"
)

/*
 * ClientIP: de quién viene la petición, sin fiarse de lo que diga el cliente.
 *
 * `X-Forwarded-For` lo puede escribir cualquiera. Si el servicio está expuesto
 * directamente, leer esa cabecera permitiría a un atacante inventarse una IP
 * distinta en cada intento y saltarse el límite de intentos. Por eso solo se
 * consulta cuando la configuración declara cuántos proxies de confianza hay
 * delante, y se toma exactamente la entrada que ese número señala: las que el
 * cliente pudiera haber añadido por su cuenta quedan a la izquierda y se ignoran.
 *
 * trustedProxies = 0 (por defecto) ignora la cabecera y usa la conexión real.
 */
func ClientIP(r *http.Request, trustedProxies int) string {
	if trustedProxies > 0 {
		forwarded := r.Header.Get("X-Forwarded-For")
		if forwarded != "" {
			parts := strings.Split(forwarded, ",")
			// El proxy más cercano añade la última entrada; con N proxies de
			// confianza, la IP real del cliente está N posiciones desde el final.
			if index := len(parts) - trustedProxies; index >= 0 && index < len(parts) {
				if ip := strings.TrimSpace(parts[index]); ip != "" {
					return ip
				}
			}
		}
	}

	// Sin proxies declarados (o cabecera inservible): la dirección del socket.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
