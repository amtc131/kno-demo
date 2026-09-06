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
	"sync/atomic"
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
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amtc131/kno-demo/services/bot/internal/booking"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
	"github.com/amtc131/kno-demo/services/bot/internal/config"
	"github.com/amtc131/kno-demo/services/bot/internal/conversation"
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
	 * /ready se monta siempre.
	 *
	 * Antes solo existía con WhatsApp activo, y era justo al revés de lo que
	 * hace falta: si alguien apaga el interruptor para diagnosticar, el endpoint
	 * que dice si el servicio puede atender desaparecía en el peor momento. Sin
	 * base configurada responde 200 diciendo que no la necesita.
	 */
	var readiness atomic.Pointer[pgxpool.Pool]
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		pool := readiness.Load()
		if pool == nil {
			httpx.JSON(w, http.StatusOK, map[string]string{
				"status":   "ready",
				"service":  cfg.ServiceName,
				"database": "no configurada",
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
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

		repo := business.NewPostgresRepository(pool)
		// A partir de aquí /ready comprueba de verdad la base.
		readiness.Store(pool)

		// La misma configuración de IA la usan el webhook y las pistas de la
		// conversación: un solo presupuesto y un solo umbral.
		webhookCfg := whatsapp.Config{
			VerifyToken:     cfg.WhatsApp.VerifyToken,
			AppSecret:       cfg.WhatsApp.AppSecret,
			AITimeout:       cfg.AI.Timeout,
			AIMinConfidence: cfg.AI.MinConfidence,
		}

		/*
		 * Conversación de reserva, opcional.
		 *
		 * Con BOOKING_CONVERSATION_ENABLED=false —lo de por defecto— se pasa nil
		 * y la intención de reservar sigue contestando el enlace externo del
		 * negocio, sin ninguna otra diferencia. El estado vive en memoria y por
		 * instancia, igual que el deduplicador: cubre una conversación real de
		 * unos minutos, no un reinicio.
		 */
		var conversations *conversation.Service
		if cfg.WhatsApp.BookingConversation {
			bookings := booking.NewService(repo, booking.NewPostgresRepository(pool))
			/*
			 * El intérprete entra en la conversación como pistas y nada más:
			 * solo cuando los resolvers deterministas no entienden el mensaje,
			 * y lo que devuelva se revalida contra el catálogo y el horario del
			 * negocio. Con AI_ENABLED=false, NewHinter devuelve nil y la
			 * conversación es exactamente la de antes.
			 */
			conversations = conversation.NewService(
				bookings,
				conversation.NewMemoryStore(cfg.WhatsApp.BookingConversationTTL),
				whatsapp.NewHinter(interpreter, webhookCfg, logger),
			)
		}

		/*
		 * Deduplicación en PostgreSQL: sobrevive a un reinicio.
		 *
		 * Con la de memoria, reiniciar el bot hacía que un reenvío de Meta se
		 * atendiera como nuevo y el cliente recibiera dos veces lo mismo. Ver
		 * whatsapp.PostgresDeduplicator y la migración 000006.
		 */
		webhook, err := whatsapp.NewHandler(
			webhookCfg,
			client,
			whatsapp.NewPostgresDeduplicator(pool, whatsapp.DefaultDedupTTL),
			repo,
			conversations,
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
			slog.Bool("booking_conversation", cfg.WhatsApp.BookingConversation),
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
	case "openai":
		/*
		 * El proveedor se elige aquí y solo aquí: los decoradores de abajo, el
		 * handler y la conversación hablan con la interfaz Interpreter y no
		 * saben cuál hay detrás.
		 *
		 * AI_THINKING_LEVEL vale para los dos: en OpenAI es el esfuerzo de
		 * razonamiento y significa lo mismo, incluido "none" para no mandarlo.
		 */
		interpreter, err = ai.NewOpenAIInterpreter(ai.OpenAIConfig{
			APIKey:          cfg.APIKey,
			Model:           cfg.Model,
			Timeout:         cfg.Timeout,
			ReasoningEffort: cfg.ThinkingLevel,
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
