package whatsapp

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/conversation"
)

/*
 * Adaptador entre el intérprete y la conversación de reserva.
 *
 * internal/conversation no importa internal/ai: declara la costura que necesita
 * (conversation.Hinter) y este archivo la cumple. Todo lo que sabe de modelos
 * —el umbral de confianza, qué intenciones cuentan, el presupuesto de tiempo,
 * que un 503 se reintenta— se queda de este lado.
 *
 * De la Interpretation solo cruzan las dos pistas de texto ya acotadas. Ni el
 * intent, ni la confianza, ni nada que el modelo redacte llega a la
 * conversación, y mucho menos al cliente: lo que sale de aquí lo revalida fill
 * contra el catálogo y el horario reales del negocio.
 */

/*
 * bookingHintIntents son las intenciones cuyas pistas valen dentro de una
 * reserva en curso.
 *
 * Quien está eligiendo servicio, día u hora habla de eso: pide cita, pregunta
 * si hay hueco, nombra un servicio o pregunta su precio. Un saludo, una
 * pregunta de ubicación o un unknown no aportan nada al campo que falta, y sus
 * pistas serían ruido que compite con lo que el cliente ya dijo.
 */
var bookingHintIntents = map[ai.Intent]bool{
	ai.IntentBooking:  true,
	ai.IntentOpenNow:  true,
	ai.IntentHours:    true,
	ai.IntentServices: true,
	ai.IntentPrice:    true,
}

/*
 * maxHintRunes acota una pista igual que ai.ParseInterpretation.
 *
 * Ahí ya se valida, y aquí se vuelve a validar a propósito: este es el punto
 * por el que el texto de un modelo entra en la conversación, y la frontera no
 * puede depender de que el proveedor de turno haya pasado por el parser.
 */
const maxHintRunes = 64

// interpreterHinter envuelve un ai.Interpreter como conversation.Hinter.
type interpreterHinter struct {
	interpreter   ai.Interpreter
	timeout       time.Duration
	minConfidence float64
	logger        *slog.Logger
}

var _ conversation.Hinter = (*interpreterHinter)(nil)

/*
 * NewHinter construye el adaptador. Con interpreter nil devuelve nil, que es lo
 * que la conversación entiende como "sin IA": así AI_ENABLED=false no necesita
 * ningún otro interruptor.
 *
 * cfg aporta AI_TIMEOUT y AI_MIN_CONFIDENCE, los mismos valores que usa el
 * handler; no se inventan aquí ni se estiran para la conversación.
 */
func NewHinter(interpreter ai.Interpreter, cfg Config, logger *slog.Logger) conversation.Hinter {
	if interpreter == nil {
		return nil
	}
	if logger == nil {
		logger = slog.Default()
	}

	cfg = cfg.withAIDefaults()
	return &interpreterHinter{
		interpreter:   interpreter,
		timeout:       cfg.AITimeout,
		minConfidence: cfg.AIMinConfidence,
		logger:        logger,
	}
}

/*
 * Hints clasifica el mensaje y devuelve solo lo estructurado.
 *
 * Cualquier cosa que no sea HintDelivered significa "sigue sin IA", y cubre
 * todo: timeout, cuota agotada, 429/503 tras los reintentos que ya hace el
 * propio intérprete, JSON inválido, confianza baja, intención ajena a la
 * reserva o pistas vacías. El motivo se devuelve para que quede en el log del
 * turno; la conversación no decide nada con él.
 *
 * Los fallos del proveedor se etiquetan con errorCategory, el mismo vocabulario
 * que usa el handler: un 503 se llama igual aquí y allí.
 *
 * Se registra una sola línea por llamada. El texto del cliente, el prompt y la
 * respuesta cruda del modelo no se registran nunca: solo qué se decidió, con
 * qué confianza y cuánto costó.
 */
func (h *interpreterHinter) Hints(ctx context.Context, text string) (conversation.Hints, conversation.HintResult) {
	if h == nil || h.interpreter == nil || strings.TrimSpace(text) == "" {
		// Ni se pregunta: para el turno no cuenta como intento.
		return conversation.Hints{}, conversation.HintSkipped
	}

	// El presupuesto es el mismo de siempre: cubre el primer intento, la espera
	// del reintento y el segundo. No se amplía por estar dentro de una reserva.
	interpretCtx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	started := time.Now()
	interpretation, err := h.interpreter.Interpret(interpretCtx, text)

	log := h.logger.With(
		slog.String("path", "booking_conversation_hint"),
		slog.String("interpreter", h.interpreter.Name()),
		slog.String("model", ai.ModelOf(h.interpreter)),
		slog.Int64("latency_ms", time.Since(started).Milliseconds()),
	)

	if err != nil {
		/*
		 * Un timeout o un 503 son fallos esperables de un servicio externo: se
		 * registran con su categoría y sin traza, que aquí no diría nada y
		 * llenaría el log del piloto de ruido.
		 */
		result := conversation.HintResult(errorCategory(err))
		failed := log.With(slog.String("ai_result", string(result)))
		if attempts := ai.AttemptsOf(err); attempts > 0 {
			failed = failed.With(slog.Int("attempts", attempts))
		}
		if status := providerStatus(err); status > 0 {
			failed = failed.With(slog.Int("provider_status", status))
		}
		failed.Warn("las pistas fallaron: la conversación sigue sin ellas")
		return conversation.Hints{}, result
	}

	log = log.With(
		slog.Int("attempts", interpretation.Attempts),
		slog.String("intent", string(interpretation.Intent)),
		slog.Float64("confidence", interpretation.Confidence),
	)

	if interpretation.Confidence < h.minConfidence {
		log.Info("pistas descartadas",
			slog.String("ai_result", string(conversation.HintLowConfidence)))
		return conversation.Hints{}, conversation.HintLowConfidence
	}
	if !bookingHintIntents[interpretation.Intent] {
		log.Info("pistas descartadas: la intención no habla de la reserva",
			slog.String("ai_result", string(conversation.HintRejectedIntent)))
		return conversation.Hints{}, conversation.HintRejectedIntent
	}

	hints := conversation.Hints{
		Service: safeHint(interpretation.ServiceHint),
		Day:     safeHint(interpretation.DayHint),
	}
	if hints.Service == "" && hints.Day == "" {
		log.Info("el intérprete no devolvió ninguna pista utilizable",
			slog.String("ai_result", string(conversation.HintInvalid)))
		return conversation.Hints{}, conversation.HintInvalid
	}

	/*
	 * Entregadas, no aceptadas: quien decide si sirven es la conversación, al
	 * revalidarlas contra el catálogo y el horario. El resultado final del
	 * turno —accepted o not_validated— sale en la línea de la respuesta.
	 *
	 * Qué campos trae la pista, nunca su contenido: es texto de un modelo sobre
	 * el mensaje de un cliente.
	 */
	log.Info("pistas entregadas: se revalidan contra el negocio",
		slog.String("ai_result", string(conversation.HintDelivered)),
		slog.Bool("service_hint", hints.Service != ""),
		slog.Bool("day_hint", hints.Day != ""),
	)
	return hints, conversation.HintDelivered
}

/*
 * safeHint deja pasar una pista o la anula.
 *
 * Una pista es una palabra o dos ("corte moderno", "sabado"). Lo que llegue con
 * saltos de línea o pasado de largo no es una pista: es el modelo saliéndose del
 * contrato, y se tira entera en vez de recortarla, porque un recorte cambiaría
 * lo que el modelo quiso decir sin que nadie lo revise.
 */
func safeHint(raw string) string {
	hint := strings.TrimSpace(raw)
	switch {
	case hint == "":
		return ""
	case utf8.RuneCountInString(hint) > maxHintRunes:
		return ""
	case strings.ContainsAny(hint, "\n\r"):
		return ""
	}
	return hint
}
