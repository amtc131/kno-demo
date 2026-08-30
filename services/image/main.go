// Servicio Image de KNO: recibe imágenes del negocio y las encola para
// procesar. Hoy solo valida y publica el evento.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/image/internal/config"
	"github.com/amtc131/kno-demo/services/image/internal/db"
	"github.com/amtc131/kno-demo/services/image/internal/httpx"
	"github.com/amtc131/kno-demo/services/image/internal/imaging"
	"github.com/amtc131/kno-demo/services/image/internal/metadata"
	"github.com/amtc131/kno-demo/services/image/internal/storage"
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

	publisher := events.NewLogPublisher(logger)
	defer publisher.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Ping incluido: si PostgreSQL no responde, el servicio no levanta.
	pool, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DBConnectTimeout)
	if err != nil {
		return err
	}
	defer pool.Close()

	logger.Info("conectado a PostgreSQL")

	repo := metadata.NewPostgresRepository(pool)

	// Almacenamiento local: se sustituye por S3/R2 implementando la misma
	// interfaz `storage.Storage`, sin tocar el handler.
	store := storage.NewLocalStorage(cfg.StorageDir, cfg.PublicBaseURL)

	processor := imaging.NewWebPProcessor(imaging.Options{
		MaxWidth:  cfg.MaxWidth,
		MaxHeight: cfg.MaxHeight,
		ThumbMax:  cfg.ThumbMax,
		Quality:   cfg.Quality,
	})

	mux := http.NewServeMux()
	// El servicio ya depende de PostgreSQL para completar una subida, así que
	// /health refleja su estado real: si la base cae, esto pasa a 503.
	mux.HandleFunc("GET /health", httpx.Health(cfg.ServiceName, map[string]httpx.CheckFunc{
		"database": pool.Ping,
	}))
	imaging.NewHandler(processor, store, repo, publisher, logger, cfg.MaxUploadBytes).Register(mux)

	server := httpx.NewServer(cfg.Addr, httpx.WithLogging(logger, mux))

	errc := make(chan error, 1)
	go func() {
		logger.Info("servicio escuchando",
			slog.String("service", cfg.ServiceName),
			slog.String("addr", cfg.Addr),
			slog.Int64("max_upload_bytes", cfg.MaxUploadBytes),
			slog.String("storage_dir", cfg.StorageDir),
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
	return server.Shutdown(shutdownCtx)
}
