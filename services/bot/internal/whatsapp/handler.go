package whatsapp

import (
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
	"github.com/amtc131/kno-demo/services/bot/internal/httpx"
)

// WebhookPath es la ruta que se configura como callback URL en Meta.
const WebhookPath = "/webhooks/whatsapp"

// maxWebhookBytes acota el cuerpo del webhook. Los payloads de Meta son de unos
// pocos KB; sin límite, cualquiera podría agotar la memoria del servicio.
const maxWebhookBytes = 128 << 10

const (
	/*
	 * DefaultAITimeout es el presupuesto TOTAL de una interpretación: cubre el
	 * primer intento, la espera del reintento y el segundo.
	 *
	 * Cinco segundos porque una llamada real medida tardó ~3.3 s y hay que dejar
	 * sitio al reintento sin que el cliente se quede esperando en WhatsApp.
	 */
	DefaultAITimeout = 5 * time.Second

	// DefaultAIMinConfidence es conservador a propósito: ante la duda, el
	// comportamiento determinístico de siempre.
	DefaultAIMinConfidence = 0.75
)

// Handler atiende el webhook de WhatsApp Cloud API.
type Handler struct {
	verifyToken string
	appSecret   string
	client      Client
	dedup       MessageDeduplicator
	businesses  business.Repository

	// Opcionales: sin intérprete el bot funciona exactamente como sin IA.
	interpreter     ai.Interpreter
	aiTimeout       time.Duration
	aiMinConfidence float64

	logger *slog.Logger
}

// Config es lo que el handler necesita del entorno. Los secretos llegan por
// aquí; el handler no lee variables de entorno.
type Config struct {
	VerifyToken string
	AppSecret   string

	// AITimeout acota cada llamada al intérprete. AIMinConfidence es el umbral
	// por debajo del cual la interpretación se descarta. Solo se usan cuando se
	// pasa un Interpreter; con valores no válidos se aplican los de por defecto.
	AITimeout       time.Duration
	AIMinConfidence float64
}

// ErrMissingSecrets impide montar un webhook que no pueda autenticar a Meta.
var ErrMissingSecrets = errors.New("whatsapp: faltan el verify token o el app secret")

/*
 * NewHandler monta el webhook.
 *
 * interpreter es opcional: con nil, el bot se comporta exactamente como antes
 * de que existiera la IA. No hay ninguna otra diferencia de configuración.
 */
func NewHandler(
	cfg Config,
	client Client,
	dedup MessageDeduplicator,
	businesses business.Repository,
	interpreter ai.Interpreter,
	logger *slog.Logger,
) (*Handler, error) {
	if cfg.VerifyToken == "" || cfg.AppSecret == "" {
		return nil, ErrMissingSecrets
	}
	if client == nil || dedup == nil {
		return nil, errors.New("whatsapp: el handler necesita cliente y deduplicador")
	}
	// Sin repositorio no hay forma de saber de qué negocio es un mensaje, y
	// responder sin saberlo rompería el aislamiento entre tenants.
	if businesses == nil {
		return nil, errors.New("whatsapp: el handler necesita el repositorio de negocios")
	}

	if cfg.AITimeout <= 0 {
		cfg.AITimeout = DefaultAITimeout
	}
	if cfg.AIMinConfidence <= 0 || cfg.AIMinConfidence > 1 {
		cfg.AIMinConfidence = DefaultAIMinConfidence
	}

	return &Handler{
		verifyToken:     cfg.VerifyToken,
		appSecret:       cfg.AppSecret,
		client:          client,
		dedup:           dedup,
		businesses:      businesses,
		interpreter:     interpreter,
		aiTimeout:       cfg.AITimeout,
		aiMinConfidence: cfg.AIMinConfidence,
		logger:          logger,
	}, nil
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+WebhookPath, h.verify)
	mux.HandleFunc("POST "+WebhookPath, h.receive)
}

/*
 * verify responde al alta del webhook en el panel de Meta.
 *
 * Meta llama con hub.mode=subscribe, hub.verify_token y hub.challenge; hay que
 * devolver el challenge tal cual, sin comillas ni JSON, y solo si el token
 * coincide con el configurado.
 */
func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	mode := query.Get("hub.mode")
	token := query.Get("hub.verify_token")
	challenge := query.Get("hub.challenge")

	if mode != "subscribe" || challenge == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request",
			"se esperaban hub.mode=subscribe, hub.verify_token y hub.challenge")
		return
	}

	// En tiempo constante: el verify token es un secreto compartido.
	if subtle.ConstantTimeCompare([]byte(token), []byte(h.verifyToken)) != 1 {
		h.logger.Warn("verificación de webhook rechazada: el verify token no coincide")
		httpx.Error(w, http.StatusForbidden, "forbidden", "verify token inválido")
		return
	}

	h.logger.Info("webhook de WhatsApp verificado")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, challenge)
}

/*
 * receive procesa las notificaciones de Meta.
 *
 * Qué se responde y por qué:
 *
 *   400 — el cuerpo no es JSON. Está roto de verdad; reintentarlo no arregla nada.
 *   401 — no viene firmado. No hay prueba de que sea Meta.
 *   403 — la firma no cuadra. Tampoco la hay.
 *   200 — todo lo demás, incluidos los eventos que aún no se atienden, los
 *         duplicados y los fallos al responder.
 *
 * El último caso es deliberado: Meta reintenta ante cualquier respuesta que no
 * sea 2xx y, si el endpoint falla de forma sostenida, acaba desactivando la
 * suscripción. Devolver 500 porque *nuestro* envío de vuelta falló convertiría
 * un fallo puntual en una tormenta de reintentos con el mismo resultado. Se
 * registra el error y se sigue: en V0 se pierde esa respuesta, y esa es la
 * decisión —cuando haya cola de salida, el reintento vivirá ahí y no en Meta.
 */
func (h *Handler) receive(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBytes))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "no se pudo leer el cuerpo")
		return
	}

	signature := r.Header.Get(SignatureHeader)
	if signature == "" {
		h.logger.Warn("webhook sin firma", slog.String("header", SignatureHeader))
		httpx.Error(w, http.StatusUnauthorized, "missing_signature",
			"falta la cabecera "+SignatureHeader)
		return
	}
	// Sobre los bytes crudos, antes de parsear: volver a serializar el JSON
	// daría otros bytes y la firma no cuadraría nunca.
	if !VerifySignature(h.appSecret, body, signature) {
		h.logger.Warn("webhook con firma inválida")
		httpx.Error(w, http.StatusForbidden, "invalid_signature", "la firma no coincide")
		return
	}

	messages, err := ParseTextMessages(body)
	if err != nil {
		h.logger.Warn("webhook con JSON inválido", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "el cuerpo debe ser JSON válido")
		return
	}

	// Sin mensajes de texto: estado de entrega, imagen, audio, reacción o algo
	// que todavía no se atiende. Se acepta y no se hace nada.
	for _, msg := range messages {
		h.handleMessageSafely(r, msg)
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

/*
 * handleMessageSafely aísla el fallo de un mensaje del resto del webhook.
 *
 * Sin esto, un panic dejaría la petición sin respuesta: Meta la daría por
 * fallida y la reintentaría, y como el mensaje ya está marcado como visto el
 * reintento se descartaría por duplicado. El cliente se quedaría sin respuesta
 * y el webhook acumularía fallos hasta que Meta lo desactivara.
 *
 * Se registra con la traza para que el fallo sea ruidoso en el log, no
 * silencioso.
 */
func (h *Handler) handleMessageSafely(r *http.Request, msg TextMessage) {
	defer func() {
		if recovered := recover(); recovered != nil {
			h.logger.Error("pánico al procesar un mensaje",
				slog.String("message_id", msg.ID),
				slog.String("phone_number_id", msg.PhoneNumberID),
				slog.String("status", "panic"),
				slog.String("error_category", "panic"),
				slog.Any("panic", recovered),
				slog.String("stack", string(debug.Stack())),
			)
		}
	}()

	h.handleMessage(r, msg)
}

// handleMessage responde a un mensaje. Nunca devuelve error: lo que falle se
// registra, porque a Meta se le contesta 200 igualmente.
func (h *Handler) handleMessage(r *http.Request, msg TextMessage) {
	ctx := r.Context()
	log := h.logger.With(
		slog.String("message_id", msg.ID),
		slog.String("from", MaskPhone(msg.From)),
		slog.String("phone_number_id", msg.PhoneNumberID),
		slog.String("type", "text"),
	)

	/*
	 * El mensaje se marca como visto ANTES de responder.
	 *
	 * Si se marcara después, un reenvío de Meta llegado mientras se envía la
	 * respuesta produciría dos mensajes al cliente. Marcarlo antes cambia ese
	 * riesgo por otro: si el envío falla, el reintento de Meta se descarta por
	 * duplicado y esa respuesta se pierde. Para un cliente real, recibir dos
	 * veces lo mismo es peor que no recibirlo.
	 */
	seen, err := h.dedup.Seen(ctx, msg.ID)
	if err != nil {
		log.Error("no se pudo comprobar el duplicado", slog.String("error", err.Error()))
		return
	}
	if seen {
		log.Info("mensaje duplicado: ya se respondió")
		return
	}
	if err := h.dedup.Mark(ctx, msg.ID); err != nil {
		log.Error("no se pudo registrar el mensaje", slog.String("error", err.Error()))
		return
	}

	if msg.PhoneNumberID == "" {
		// Sin el número del negocio no hay a dónde responder.
		log.Warn("mensaje sin phone_number_id: no se puede responder")
		return
	}

	/*
	 * El negocio sale del número que recibió el mensaje: esa es la frontera
	 * tenant. Si el número no está asociado a ninguno, no se responde y no se
	 * cae nunca a otro negocio; a Meta ya se le contestó 200, así que no
	 * reintentará.
	 */
	biz, err := h.businesses.ByPhoneNumberID(ctx, msg.PhoneNumberID)
	if err != nil {
		if errors.Is(err, business.ErrNotFound) {
			log.Warn("phone_number_id sin negocio asociado: mensaje descartado")
			return
		}
		log.Error("no se pudo resolver el negocio", slog.String("error", err.Error()))
		return
	}
	log = log.With(slog.String("business_id", biz.ID))

	/*
	 * El catálogo se lee siempre acotado por business_id. Todavía no se usa
	 * para responder —Reply sigue siendo determinista—, pero deja el camino
	 * multi-tenant montado y verificable desde el log.
	 */
	services, err := h.businesses.ServicesByBusinessID(ctx, biz.ID)
	if err != nil {
		// No corta la respuesta: sin catálogo, Reply contesta que no lo tiene.
		log.Warn("no se pudieron leer los servicios del negocio",
			slog.String("error", err.Error()))
	}

	hours, err := h.businesses.HoursByBusinessID(ctx, biz.ID)
	if err != nil {
		// Igual que el catálogo: sin horario, Reply lo dice en vez de fallar.
		log.Warn("no se pudo leer el horario del negocio",
			slog.String("error", err.Error()))
	}

	// El texto recibido no se registra: es contenido de un cliente. Solo su
	// longitud, que sirve para diagnosticar sin guardar la conversación.
	log.Info("mensaje de WhatsApp recibido",
		slog.Int("text_length", len(msg.Text)),
		slog.Int("services", len(services)),
		slog.Int("hours", len(hours)),
	)

	// El contexto llega ya resuelto y acotado por business_id: ni el matcher ni
	// el intérprete consultan nada por su cuenta.
	rc := ReplyContext{
		Business: biz,
		Services: services,
		Hours:    hours,
		Now:      time.Now(),
		Text:     msg.Text,
	}

	answer := h.answerFor(ctx, rc, log)

	if err := h.client.SendText(ctx, msg.PhoneNumberID, NormalizeRecipient(msg.From), answer); err != nil {
		log.Error("no se pudo responder por WhatsApp",
			slog.String("status", "send_failed"),
			slog.String("error", err.Error()),
		)
		return
	}

	log.Info("respuesta enviada", slog.String("status", "sent"))
}

/*
 * answerFor decide qué contestar: primero el matcher, y solo si no entiende,
 * el modelo.
 *
 * La IA es opcional de principio a fin. Si no está configurada, si falla, si
 * tarda, si devuelve algo que no cumple el contrato o si no está segura, el
 * mensaje acaba en la misma respuesta que daría el bot sin ella. Nunca se
 * propaga un fallo del modelo al cliente ni a Meta.
 */
func (h *Handler) answerFor(ctx context.Context, rc ReplyContext, log *slog.Logger) string {
	if answer, ok := fastReply(rc); ok {
		log.Info("respuesta resuelta", slog.Bool("ai_used", false), slog.String("path", "matcher"))
		return answer
	}

	if h.interpreter == nil {
		log.Info("respuesta resuelta", slog.Bool("ai_used", false), slog.String("path", "fallback"))
		return defaultReply
	}

	// El contexto es el presupuesto TOTAL de la interpretación: cubre el primer
	// intento, la espera del reintento y el segundo.
	interpretCtx, cancel := context.WithTimeout(ctx, h.aiTimeout)
	defer cancel()

	started := time.Now()
	interpretation, err := h.interpreter.Interpret(interpretCtx, rc.Text)
	latency := time.Since(started)

	// El texto del cliente, el prompt y la respuesta cruda del modelo no se
	// registran nunca: solo qué se decidió y cuánto costó.
	log = log.With(
		slog.String("interpreter", h.interpreter.Name()),
		slog.String("model", ai.ModelOf(h.interpreter)),
		slog.Int64("latency_ms", latency.Milliseconds()),
	)

	if err != nil {
		failed := log.With(slog.String("error_category", errorCategory(err)))
		if attempts := ai.AttemptsOf(err); attempts > 0 {
			failed = failed.With(slog.Int("attempts", attempts))
		}
		if status := providerStatus(err); status > 0 {
			failed = failed.With(slog.Int("provider_status", status))
		}

		failed.Warn("la interpretación falló: se responde sin IA")
		return defaultReply
	}

	log = log.With(
		slog.Int("attempts", interpretation.Attempts),
		slog.String("intent", string(interpretation.Intent)),
		slog.Float64("confidence", interpretation.Confidence),
	)

	if interpretation.Confidence < h.aiMinConfidence {
		log.Info("respuesta resuelta",
			slog.Bool("ai_used", false),
			slog.String("path", "confianza_baja"),
			slog.String("error_category", "low_confidence"))
		return defaultReply
	}

	answer, ok := ReplyFor(rc, interpretation)
	if !ok {
		log.Info("respuesta resuelta",
			slog.Bool("ai_used", false),
			slog.String("path", "intencion_no_accionable"),
			slog.String("error_category", "invalid_response"))
		return defaultReply
	}

	log.Info("respuesta resuelta", slog.Bool("ai_used", true), slog.String("path", "ia"))
	return answer
}

/*
 * errorCategory agrupa el fallo sin sacar detalles del proveedor al log.
 *
 * Los transitorios se nombran aparte —429 y 503— porque son los que deciden si
 * hay que subir el límite, esperar al proveedor o mirar otra cosa.
 */
func errorCategory(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "timeout"
	case errors.Is(err, ai.ErrRateLimited):
		return "rate_limited"
	case errors.Is(err, ai.ErrInvalidInterpretation):
		return "invalid_response"
	}

	switch providerStatus(err) {
	case 0:
		return "provider_error"
	case 429:
		return "provider_429"
	case 503:
		return "provider_503"
	default:
		return "provider_error"
	}
}

// providerStatus devuelve el código HTTP del proveedor, o 0 si el fallo no vino
// de una respuesta suya.
func providerStatus(err error) int {
	var apiErr *ai.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}
