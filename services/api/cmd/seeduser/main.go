// seeduser crea una cuenta de desarrollo y la hace dueña de un negocio.
//
//	docker compose run --rm --entrypoint /usr/local/bin/seeduser api \
//	    -email=dueno@yin-barber.mx -business=yin-barber
//
// Si no se pasa contraseña, se genera una aleatoria y se imprime UNA vez: no se
// guarda en el repositorio ni en ningún archivo. Para fijarla, se pasa por la
// variable de entorno SEED_PASSWORD (nunca por argumento, que quedaría en el
// historial del shell y en la lista de procesos).
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/amtc131/kno-demo/services/api/internal/auth"
	"github.com/amtc131/kno-demo/services/api/internal/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "email de la cuenta")
	businessID := flag.String("business", "", "id del negocio que administrará")
	flag.Parse()

	if *email == "" || *businessID == "" {
		flag.Usage()
		return errors.New("faltan -email y/o -business")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL es obligatorio")
	}

	password := os.Getenv("SEED_PASSWORD")
	generated := password == ""
	if generated {
		var err error
		if password, err = randomPassword(); err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, databaseURL, 10*time.Second)
	if err != nil {
		return err
	}
	defer pool.Close()

	service := auth.NewService(auth.NewPostgresRepository(pool), time.Hour, auth.DefaultCost)

	user, err := service.Register(ctx, *email, password)
	if errors.Is(err, auth.ErrUserExists) {
		return fmt.Errorf("ya existe una cuenta con %s", *email)
	}
	if err != nil {
		return err
	}

	if err := service.GrantOwnership(ctx, *businessID, user.ID); err != nil {
		return fmt.Errorf("cuenta creada (%s) pero no se pudo asignar el negocio: %w", user.ID, err)
	}

	fmt.Printf("usuario:  %s (%s)\n", user.Email, user.ID)
	fmt.Printf("negocio:  %s (owner)\n", *businessID)
	if generated {
		fmt.Printf("password: %s\n", password)
		fmt.Println("\nGuárdala ahora: no vuelve a mostrarse ni queda escrita en ningún sitio.")
	}
	return nil
}

// randomPassword genera una contraseña de 24 caracteres base64url.
func randomPassword() (string, error) {
	var b [18]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("no se pudo generar la contraseña: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
