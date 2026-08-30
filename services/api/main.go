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

	"github.com/amtc131/kno-demo/services/api/internal/business"
	"github.com/amtc131/kno-demo/services/api/internal/config"
	"github.com/amtc131/kno-demo/services/api/internal/db"
	"github.com/amtc131/kno-demo/services/api/internal/gallery"
	"github.com/amtc131/kno-demo/services/api/internal/httpx"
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

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(cfg.ServiceName, map[string]httpx.CheckFunc{
		// Estado real, no una bandera de configuración: si la base cae con el
		// servicio ya en marcha, /health pasa a 503.
		"database": repo.Ping,
	}))
	business.NewHandler(repo, logger).Register(mux)
	gallery.NewHandler(gallery.NewPostgresRepository(pool), repo, cfg.ImageBaseURL, logger).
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
