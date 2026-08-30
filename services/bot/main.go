// Servicio Bot de KNO: recibe mensajes, los responde con un proveedor de IA y
// publica el evento correspondiente.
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
	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/config"
	"github.com/amtc131/kno-demo/services/bot/internal/httpx"
	"github.com/amtc131/kno-demo/services/bot/internal/messaging"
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

	provider, err := newProvider(cfg.AIProvider)
	if err != nil {
		return err
	}

	// Sin broker todavía: los eventos quedan en el log. Ver packages/events.
	publisher := events.NewLogPublisher(logger)
	defer publisher.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health(cfg.ServiceName, func() map[string]string {
		return map[string]string{
			"ai_provider": provider.Name(),
			"publisher":   "log",
		}
	}))
	messaging.NewHandler(provider, publisher, logger).Register(mux)

	server := httpx.NewServer(cfg.Addr, httpx.WithLogging(logger, mux))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		logger.Info("servicio escuchando",
			slog.String("service", cfg.ServiceName),
			slog.String("addr", cfg.Addr),
			slog.String("ai_provider", provider.Name()),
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

// newProvider elige el proveedor por configuración. Al conectar OpenAI o Gemini
// se añade un caso aquí y nada más cambia.
func newProvider(name string) (ai.Provider, error) {
	switch name {
	case "mock":
		return ai.NewMockProvider(), nil
	default:
		return nil, errors.New("AI_PROVIDER desconocido: " + name)
	}
}
