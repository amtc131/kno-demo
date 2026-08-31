package auth

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashYVerify(t *testing.T) {
	hash, err := HashPassword("una-contrasena-larga", bcrypt.MinCost)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	// El hash nunca es la contraseña en claro.
	if strings.Contains(hash, "una-contrasena-larga") {
		t.Fatal("el hash contiene la contraseña en claro")
	}
	if err := VerifyPassword(hash, "una-contrasena-larga"); err != nil {
		t.Errorf("la contraseña correcta no verificó: %v", err)
	}
	if err := VerifyPassword(hash, "otra-cosa-distinta"); err == nil {
		t.Error("una contraseña incorrecta verificó")
	}
}

// Dos hashes de la misma contraseña difieren: bcrypt genera salt propio.
func TestHashUsaSaltDistinto(t *testing.T) {
	a, _ := HashPassword("una-contrasena-larga", bcrypt.MinCost)
	b, _ := HashPassword("una-contrasena-larga", bcrypt.MinCost)

	if a == b {
		t.Fatal("dos hashes de la misma contraseña salieron idénticos")
	}
}

func TestHashRechazaContrasenaCorta(t *testing.T) {
	if _, err := HashPassword("corta", bcrypt.MinCost); !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("se esperaba ErrPasswordTooShort, se obtuvo %v", err)
	}
}

// bcrypt trunca en 72 bytes; aceptarlo en silencio sería peor que rechazarlo.
func TestHashRechazaContrasenaLarguisima(t *testing.T) {
	if _, err := HashPassword(strings.Repeat("a", 100), bcrypt.MinCost); !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("se esperaba ErrPasswordTooLong, se obtuvo %v", err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	casos := map[string]string{
		"  Dueno@Yin-Barber.MX ": "dueno@yin-barber.mx",
		"ya@normalizado.mx":      "ya@normalizado.mx",
	}
	for entrada, esperado := range casos {
		if got := NormalizeEmail(entrada); got != esperado {
			t.Errorf("NormalizeEmail(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}
