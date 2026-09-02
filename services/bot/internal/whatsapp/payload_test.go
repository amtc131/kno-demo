package whatsapp

import "testing"

func TestNormalizeRecipient(t *testing.T) {
	cases := []struct {
		name  string
		phone string
		want  string
	}{
		// El caso que motivó la función: Graph API rechaza el 521 con 131030.
		{"México con el 1 heredado", "5215512345678", "525512345678"},
		{"México ya en formato correcto", "525512345678", "525512345678"},
		{"otro país no se toca", "5491112345678", "5491112345678"},
		{"prefijo 521 pero demasiado corto", "521551234567", "521551234567"},
		{"prefijo 521 pero demasiado largo", "52155123456789", "52155123456789"},
		{"espacios exteriores", "  5215512345678  ", "525512345678"},
		{"con signo más no se toca", "+5215512345678", "+5215512345678"},
		{"con caracteres no numéricos", "521551234567a", "521551234567a"},
		{"cadena vacía", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeRecipient(tc.phone); got != tc.want {
				t.Fatalf("NormalizeRecipient(%q) = %q, se esperaba %q", tc.phone, got, tc.want)
			}
		})
	}
}

func TestNormalizeRecipientNoAlteraElRemitenteOriginal(t *testing.T) {
	// El payload recibido no se toca: la normalización es solo de salida.
	const from = "5215512345678"

	if got := NormalizeRecipient(from); got == from {
		t.Fatalf("se esperaba un valor normalizado distinto del original")
	}
	if from != "5215512345678" {
		t.Fatalf("el valor original cambió: %q", from)
	}
}
