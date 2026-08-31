package auth

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

/*
 * bcrypt y no Argon2id.
 *
 * `golang.org/x/crypto` ya entraba como dependencia indirecta de pgx, así que
 * bcrypt no añade ningún módulo. Y, sobre todo, el paquete bcrypt de Go da el
 * ciclo completo —salt aleatorio, coste y comparación en tiempo constante—
 * dentro del propio hash; `argon2` solo expone la función de derivación, lo que
 * obligaría a inventar el formato de almacenamiento y la comparación a mano.
 * Para un piloto, menos código propio en la ruta de contraseñas gana.
 */

// DefaultCost es el coste de bcrypt en producción. Los tests usan uno mínimo.
const DefaultCost = bcrypt.DefaultCost

// MinPasswordLength es el mínimo que se acepta al crear una cuenta.
const MinPasswordLength = 12

var (
	ErrPasswordTooShort = errors.New("auth: la contraseña es demasiado corta")
	ErrPasswordTooLong  = errors.New("auth: la contraseña es demasiado larga")
)

// HashPassword deriva el hash que se guarda en `users.password_hash`.
func HashPassword(password string, cost int) (string, error) {
	if len(password) < MinPasswordLength {
		return "", fmt.Errorf("%w: mínimo %d caracteres", ErrPasswordTooShort, MinPasswordLength)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		// bcrypt ignora lo que pase de 72 bytes: mejor rechazarlo que aceptar
		// una contraseña que en realidad se está truncando.
		return "", ErrPasswordTooLong
	}
	if err != nil {
		return "", fmt.Errorf("auth: no se pudo derivar el hash: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword compara en tiempo constante. Devuelve nil si coincide.
func VerifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
