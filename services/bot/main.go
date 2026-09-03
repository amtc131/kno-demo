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
	"time"

	/*
	 * Base de zonas horarias embebida en el binario.
	 *
	 * La imagen final es alpine sin el paquete tzdata, así que sin esto
	 * time.LoadLocation("America/Mexico_City") fallaría en producción y el bot
	 * no podría decir si un negocio está abierto ahora. Es stdlib: no añade
	 * dependencias, solo peso al binario.
	 */
	_ "time/tzdata"

	"github.com/amtc131/kno-demo/packages/events"
	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
	"github.com/amtc131/kno-demo/services/bot/internal/config"
	"github.com/amtc131/kno-demo/services/bot/internal/db"
	"github.com/amtc131/kno-demo/services/bot/internal/httpx"
	"github.com/amtc131/kno-demo/services/bot/internal/messaging"
	"github.com/amtc131/kno-demo/services/bot/internal/whatsapp"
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

	// readinessTimeout acota el ping de /ready: es una comprobación, no una espera.
	const readinessTimeout = 2 * time.Second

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

	/*
	 * WhatsApp Cloud API. Solo se monta si está configurada; si lo está y le
	 * falta un secreto, config.Load ya devolvió error y no se llega aquí.
	 *
	 * El cliente y el handler se construyen al arrancar para que una versión de
	 * Graph API mal escrita o un token vacío se vean ahora, y no con el primer
	 * mensaje real de un cliente.
	 */
	if cfg.WhatsApp.Enabled {
		client, err := whatsapp.NewHTTPClient(whatsapp.ClientConfig{
			AccessToken: cfg.WhatsApp.AccessToken,
			APIVersion:  cfg.WhatsApp.GraphAPIVersion,
			Timeout:     cfg.WhatsApp.HTTPTimeout,
		})
		if err != nil {
			return err
		}

		/*
		 * PostgreSQL solo se abre con WhatsApp activo: es lo único que hoy
		 * necesita base. El bot lee su propio pool en vez de llamar a la API:
		 * son dos procesos independientes y no debe caerse uno con el otro.
		 */
		pool, err := db.Connect(context.Background(), cfg.DatabaseURL, cfg.DBConnectTimeout)
		if err != nil {
			return err
		}
		defer pool.Close()

		/*
		 * Intérprete opcional.
		 *
		 * Con AI_ENABLED=false se pasa nil y el bot responde exactamente como
		 * antes de que existiera esta capa: el matcher determinístico y nada
		 * más. El modelo nunca escribe la respuesta al cliente; solo clasifica
		 * lo que el matcher no entiende.
		 */
		var interpreter ai.Interpreter
		if cfg.AI.Enabled {
			interpreter, err = newInterpreter(cfg.AI)
			if err != nil {
				return err
			}
		}

		/*
		 * Readiness: /health dice que el proceso vive, /ready que puede
		 * atender un mensaje real.
		 *
		 * Sin PostgreSQL el bot no puede resolver el negocio de un
		 * phone_number_id, así que aceptaría el webhook y no respondería a
		 * nadie. Solo se monta con WhatsApp activo, que es cuando hay base.
		 */
		repo := business.NewPostgresRepository(pool)
		mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
			defer cancel()

			if err := repo.Ping(ctx); err != nil {
				logger.Warn("readiness: PostgreSQL no responde",
					slog.String("error_category", "database"))
				httpx.Error(w, http.StatusServiceUnavailable, "not_ready",
					"la base de datos no responde")
				return
			}

			httpx.JSON(w, http.StatusOK, map[string]string{
				"status":   "ready",
				"service":  cfg.ServiceName,
				"database": "ok",
			})
		})

		// Deduplicación en memoria y por instancia: cubre el reenvío de Meta,
		// no un reinicio. Ver whatsapp.MemoryDeduplicator.
		webhook, err := whatsapp.NewHandler(
			whatsapp.Config{
				VerifyToken:     cfg.WhatsApp.VerifyToken,
				AppSecret:       cfg.WhatsApp.AppSecret,
				AITimeout:       cfg.AI.Timeout,
				AIMinConfidence: cfg.AI.MinConfidence,
			},
			client,
			whatsapp.NewMemoryDeduplicator(whatsapp.DefaultDedupTTL),
			repo,
			interpreter,
			logger,
		)
		if err != nil {
			return err
		}
		webhook.Register(mux)

		logger.Info("webhook de WhatsApp activo",
			slog.String("path", whatsapp.WebhookPath),
			slog.String("graph_api_version", cfg.WhatsApp.GraphAPIVersion),
			slog.Bool("ai_enabled", cfg.AI.Enabled),
			slog.String("ai_interpreter", cfg.AI.Provider),
			slog.String("ai_model", cfg.AI.Model),
		)
	}

	server := httpx.NewServer(cfg.Addr, httpx.WithLogging(logger, mux))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		logger.Info("servicio escuchando",
			slog.String("service", cfg.ServiceName),
			slog.String("addr", cfg.Addr),
			slog.String("ai_provider", provider.Name()),
			slog.Bool("whatsapp_enabled", cfg.WhatsApp.Enabled),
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

/*
 * newInterpreter elige la implementación del clasificador y le pone el techo
 * de llamadas por minuto. Añadir otro proveedor es un caso más aquí.
 */
func newInterpreter(cfg config.AIConfig) (ai.Interpreter, error) {
	var (
		interpreter ai.Interpreter
		err         error
	)

	switch cfg.Provider {
	case "mock":
		interpreter = ai.NewMockInterpreter()
	case "gemini":
		interpreter, err = ai.NewGeminiInterpreter(ai.GeminiConfig{
			APIKey:        cfg.APIKey,
			Model:         cfg.Model,
			Timeout:       cfg.Timeout,
			ThinkingLevel: cfg.ThinkingLevel,
		})
	default:
		return nil, errors.New("AI_INTERPRETER desconocido: " + cfg.Provider)
	}
	if err != nil {
		return nil, err
	}

	/*
	 * El orden importa: el límite va FUERA del reintento.
	 *
	 * Así una interpretación del cliente consume una unidad de cuota, y el
	 * segundo intento del mismo mensaje no consume otra. Al revés, un pico de
	 * 503 gastaría la cuota al doble de velocidad.
	 */
	return ai.NewRateLimited(
		ai.NewRetrying(interpreter, ai.DefaultRetryBackoff),
		cfg.MaxRequestsPerMinute,
		time.Minute,
	), nil
}
