package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func request(remoteAddr, forwarded string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remoteAddr
	if forwarded != "" {
		r.Header.Set("X-Forwarded-For", forwarded)
	}
	return r
}

// Sin proxies declarados, la cabecera se ignora aunque venga: si no, cualquiera
// podría inventarse una IP distinta en cada intento y saltarse el límite.
func TestClientIPIgnoraLaCabeceraSinProxies(t *testing.T) {
	got := ClientIP(request("203.0.113.7:54321", "1.2.3.4, 5.6.7.8"), 0)

	if got != "203.0.113.7" {
		t.Errorf("ClientIP = %q, se esperaba la dirección de la conexión", got)
	}
}

func TestClientIPConUnProxyDeConfianza(t *testing.T) {
	// El proxy añade la IP real del cliente como última entrada.
	got := ClientIP(request("10.0.0.1:54321", "198.51.100.9"), 1)

	if got != "198.51.100.9" {
		t.Errorf("ClientIP = %q", got)
	}
}

// Lo que el cliente añada por su cuenta queda a la izquierda y se descarta.
func TestClientIPDescartaEntradasFalsificadas(t *testing.T) {
	got := ClientIP(request("10.0.0.1:54321", "6.6.6.6, 198.51.100.9"), 1)

	if got != "198.51.100.9" {
		t.Errorf("ClientIP = %q, la entrada falsificada no se descartó", got)
	}
}

func TestClientIPConDosProxies(t *testing.T) {
	got := ClientIP(request("10.0.0.1:54321", "6.6.6.6, 198.51.100.9, 10.0.0.2"), 2)

	if got != "198.51.100.9" {
		t.Errorf("ClientIP = %q", got)
	}
}

// Si la cabecera tiene menos entradas de las esperadas, se cae a la conexión en
// vez de aceptar lo que haya escrito el cliente.
func TestClientIPCaeEnLaConexionSiLaCabeceraNoCuadra(t *testing.T) {
	got := ClientIP(request("10.0.0.1:54321", "6.6.6.6"), 3)

	if got != "10.0.0.1" {
		t.Errorf("ClientIP = %q", got)
	}
}

func TestClientIPSinCabecera(t *testing.T) {
	got := ClientIP(request("203.0.113.7:54321", ""), 1)

	if got != "203.0.113.7" {
		t.Errorf("ClientIP = %q", got)
	}
}

func TestClientIPConRemoteAddrSinPuerto(t *testing.T) {
	got := ClientIP(request("203.0.113.7", ""), 0)

	if got != "203.0.113.7" {
		t.Errorf("ClientIP = %q", got)
	}
}
