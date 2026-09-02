// Servicio API de KNO: resuelve negocios (tenants) para el frontend y para el
// resto de servicios.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/amtc131/kno-demo/services/api/internal/auth"
	"github.com/amtc131/kno-demo/services/api/internal/business"
	"github.com/amtc131/kno-demo/services/api/internal/config"
	"github.com/amtc131/kno-demo/services/api/internal/db"
	"github.com/amtc131/kno-demo/services/api/internal/gallery"
	"github.com/amtc131/kno-demo/services/api/internal/httpx"
	"github.com/amtc131/kno-demo/services/api/internal/imageclient"
)

func main() {
	if err := run(); err != nil {
		slog.Error("el servicio terminó con error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Ping incluido: si PostgreSQL no responde, el servicio no levanta.
	pool, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DBConnectTimeout)
	if err != nil {
		return err
	}
	defer pool.Close()

	logger.Info("conectado a PostgreSQL")

	repo := business.NewPostgresRepository(pool)

	authService := auth.NewService(
		auth.NewPostgresRepository(pool),
		cfg.SessionTTL,
		cfg.BcryptCost,
	)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(cfg.ServiceName, map[string]httpx.CheckFunc{
		// Estado real, no una bandera de configuración: si la base cae con el
		// servicio ya en marcha, /health pasa a 503.
		"database": repo.Ping,
	}))
	// Endpoints públicos: no pasan por el middleware de autenticación.
	business.NewHandler(repo, logger).Register(mux)
	galleryRepo := gallery.NewPostgresRepository(pool)
	gallery.NewHandler(galleryRepo, repo, cfg.ImageBaseURL, logger).Register(mux)

	// Autenticación: solo el login queda abierto (es el que crea la sesión);
	// /me exige sesión y logout exige además token CSRF. Ver auth.Handler.Register.
	auth.NewHandler(
		authService,
		auth.CookieOptions{Secure: cfg.SessionCookieSecure, TTL: cfg.SessionTTL},
		auth.RateLimits{
			// En memoria y por instancia: ver el comentario de RateLimiter.
			ByIP:           auth.NewRateLimiter(cfg.LoginRateIPAttempts, cfg.LoginRateWindow, 0),
			ByEmail:        auth.NewRateLimiter(cfg.LoginRateEmailAttempts, cfg.LoginRateWindow, 0),
			TrustedProxies: cfg.TrustedProxies,
		},
		logger,
	).Register(mux)

	/*
	 * Cliente del servicio de imágenes: la API es el único que lo llama para
	 * subir. Se construye al arrancar para que una URL mal puesta se vea aquí y
	 * no en la primera subida del dueño.
	 */
	images, err := imageclient.NewHTTPClient(cfg.ImageServiceURL, cfg.ImageServiceTimeout)
	if err != nil {
		return err
	}

	// Galería administrativa: sesión + CanManage, y CSRF en lo que escribe.
	gallery.NewAdminHandler(galleryRepo, authService, cfg.ImageBaseURL, logger).
		WithUploads(images, cfg.MaxUploadBytes).
		Register(mux)

	handler := httpx.WithCORS(cfg.AllowedOrigins, httpx.WithLogging(logger, mux))
	server := httpx.NewServer(cfg.Addr, handler)

	errc := make(chan error, 1)
	go func() {
		logger.Info("servicio escuchando",
			slog.String("service", cfg.ServiceName),
			slog.String("addr", cfg.Addr),
			slog.Any("cors_allowed_origins", cfg.AllowedOrigins),
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		logger.Info("apagando el servicio")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	// El pool se cierra por el defer, después de que el servidor deje de
	// aceptar peticiones: así ninguna consulta en vuelo pierde su conexión.
	return server.Shutdown(shutdownCtx)
}
