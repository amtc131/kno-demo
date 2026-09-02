package whatsapp

import (
	"strings"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"object":"whatsapp_business_account","entry":[]}`)
	valid := Sign(testAppSecret, body)

	cases := []struct {
		name      string
		secret    string
		body      []byte
		signature string
		want      bool
	}{
		{"firma correcta", testAppSecret, body, valid, true},
		{"mayúsculas en el hexadecimal", testAppSecret, body, strings.ToUpper(valid), true},
		{"firma ausente", testAppSecret, body, "", false},
		{"otro secreto", testAppSecret, body, Sign("otro-secreto", body), false},
		// Un byte distinto en el cuerpo cambia la firma: esto es lo que impide
		// que alguien reenvíe un webhook legítimo con el texto cambiado.
		{"cuerpo alterado", testAppSecret, []byte(`{"object":"otro","entry":[]}`), valid, false},
		{"sin prefijo sha256=", testAppSecret, body, strings.TrimPrefix(valid, "sha256="), false},
		{"prefijo equivocado", testAppSecret, body, "sha1=" + strings.TrimPrefix(valid, "sha256="), false},
		{"hexadecimal inválido", testAppSecret, body, "sha256=zzzz", false},
		{"firma vacía tras el prefijo", testAppSecret, body, "sha256=", false},
		{"sin app secret configurado", "", body, valid, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := VerifySignature(tc.secret, tc.body, tc.signature); got != tc.want {
				t.Fatalf("VerifySignature = %v, se esperaba %v", got, tc.want)
			}
		})
	}
}

func TestSignEsEstableYLlevaPrefijo(t *testing.T) {
	body := []byte("hola")

	first := Sign(testAppSecret, body)
	if first != Sign(testAppSecret, body) {
		t.Error("la firma debería ser determinista")
	}
	if !strings.HasPrefix(first, "sha256=") {
		t.Errorf("firma = %q, debería empezar por sha256=", first)
	}
	// SHA-256 en hexadecimal: 64 caracteres más el prefijo.
	if len(first) != len("sha256=")+64 {
		t.Errorf("firma de longitud inesperada: %d", len(first))
	}
}
