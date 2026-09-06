package conversation

import (
	"context"
	"strings"
)

/*
 * Último recurso cuando los resolvers deterministas no entienden nada.
 *
 * Los resolvers de resolve.go leen la forma del mensaje: un número, un nombre de
 * servicio, un día con nombre, una hora escrita como tal. Con eso cubren la
 * conversación normal, pero no el lenguaje coloquial: "tienes chance para un
 * corte moderno hoy" muere en el paso del servicio sin que nadie llegue al
 * "hoy", y el cliente recibe un "no entendí" por algo que dijo perfectamente.
 *
 * Aquí entra el intérprete, y entra con la correa muy corta:
 *
 *  - solo cuando el camino determinista no obtuvo ninguna señal (hintable);
 *  - solo puede devolver **pistas de texto**, nunca un servicio, un día, una
 *    hora ni una respuesta al cliente;
 *  - esas pistas vuelven a pasar por fill, que es el mismo camino que valida el
 *    primer mensaje de la conversación: catálogo del negocio, días que abre de
 *    verdad y huecos que devuelve el motor;
 *  - lo que no valide se ignora y la conversación sigue exactamente como sin IA.
 *
 * Por eso Hinter no devuelve error: un fallo del proveedor, un timeout o una
 * respuesta fuera de contrato son, desde aquí, "no hay pistas". La conversación
 * no puede romperse por una caída del modelo porque ni siquiera se entera de
 * que la hubo.
 */

// Hints son las pistas estructuradas que puede aportar un intérprete. Texto
// suelto que nombra un servicio y un día, nada más: ni identificadores, ni
// fechas, ni horas.
type Hints struct {
	Service string
	Day     string
}

/*
 * HintResult dice cómo terminó la consulta al intérprete.
 *
 * Es una etiqueta para el log, no un error: la conversación no cambia de camino
 * según el motivo —cualquier valor que no sea HintAccepted acaba en el retry de
 * siempre—, pero quien opera el bot necesita distinguir "el modelo no estaba
 * seguro" de "el modelo tardó demasiado" de "el catálogo rechazó lo que
 * propuso". Las tres cosas se veían igual: nada.
 *
 * El vocabulario se reparte entre las dos capas, cada una dueña de lo que sabe:
 *
 *  - el adaptador decide si hubo pistas y por qué no: HintRejectedIntent,
 *    HintLowConfidence, HintInvalid, y los fallos del proveedor, que llegan con
 *    el vocabulario que ya usa el handler (timeout, rate_limited,
 *    invalid_response, provider_429, provider_503, provider_error);
 *  - este paquete decide si sirvieron: HintAccepted o HintNotValidated.
 *
 * HintDelivered no llega nunca a un log: es el paso intermedio entre las dos.
 */
type HintResult string

const (
	// HintNotAttempted es el cero: no se consultó al intérprete.
	HintNotAttempted HintResult = ""

	// HintDelivered: hubo pistas. Falta revalidarlas contra el negocio.
	HintDelivered HintResult = "delivered"

	// HintSkipped: el adaptador no llegó a llamar al proveedor.
	HintSkipped HintResult = "skipped"

	// HintAccepted: una pista validó y el turno avanzó.
	HintAccepted HintResult = "accepted"
	// HintNotValidated: el modelo respondió, pero nada encajó con el catálogo,
	// los días abiertos o los huecos reales.
	HintNotValidated HintResult = "not_validated"

	// HintRejectedIntent: la intención no habla de la reserva.
	HintRejectedIntent HintResult = "rejected_intent"
	// HintLowConfidence: por debajo de AI_MIN_CONFIDENCE.
	HintLowConfidence HintResult = "low_confidence"
	// HintInvalid: no vino ninguna pista utilizable.
	HintInvalid HintResult = "invalid_hint"
)

/*
 * AITrace es lo que pasó con el intérprete en un turno.
 *
 * Viaja en el Outcome para que el handler pueda registrarlo sin que este
 * paquete sepa que existe un logger, igual que Step y GaveUp. No lleva texto
 * del cliente ni del modelo: solo si se intentó, si sirvió y por qué no.
 */
type AITrace struct {
	// Attempted: se llamó al intérprete en este turno.
	Attempted bool
	// Used: al menos una pista validó y movió el estado o la respuesta.
	Used bool
	// Result es el detalle. Vacío cuando no se intentó.
	Result HintResult
}

/*
 * Hinter es lo que la conversación necesita de un intérprete.
 *
 * Se declara aquí, del lado del consumidor, igual que Booker: este paquete no
 * importa internal/ai ni sabe que existe un LLM. Quien lo implementa —hoy, el
 * adaptador de whatsapp— es quien conoce el umbral de confianza, los intents y
 * el proveedor.
 *
 * No devuelve error a propósito: cualquier fallo llega como un HintResult que
 * no es HintDelivered, y la conversación sigue sin IA.
 */
type Hinter interface {
	Hints(ctx context.Context, text string) (Hints, HintResult)
}

/*
 * hintable decide si este turno merece una llamada al intérprete.
 *
 * La regla es una: la IA solo entra donde el camino determinista se quedó sin
 * nada. Todo lo que ya se entendió —una opción de la lista, un campo resuelto,
 * una ambigüedad que hay que aclarar, un día entendido que resulta cerrado, un
 * día que se quedó sin huecos— se responde como siempre, sin gastar cuota ni
 * latencia.
 *
 * El sí/no de la confirmación y la corrección no aparecen aquí porque no llegan:
 * onConfirm y onRepair resuelven antes y esta función solo se consulta desde
 * onFields.
 */
func hintable(text string, res fillResult) bool {
	switch {
	case strings.TrimSpace(text) == "":
		return false
	// Un número suelto es la respuesta a la lista que se acaba de enseñar. Si no
	// encajó, es que estaba fuera de rango: no hay nada que interpretar.
	case isBareOption(text):
		return false
	// Sin hueco que llenar no hay nada que preguntarle a nadie.
	case res.Need == "":
		return false
	// El mensaje sí aportó algo, o encajó con varias opciones: el camino
	// determinista tiene una respuesta mejor que cualquier pista.
	case res.Filled > 0, len(res.Candidates) > 0:
		return false
	// El día se entendió y el negocio no abre; o el día elegido se quedó sin
	// huecos. En los dos casos ya hay una explicación que dar.
	case res.ClosedDay != "", res.DayExhausted:
		return false
	}
	return true
}

/*
 * fromHints pide pistas y las revalida contra los datos reales.
 *
 * Las pistas no tocan el estado: se convierten en un texto y se meten por fill,
 * el mismo camino que recorre un mensaje del cliente. Si de ahí no sale ningún
 * campo resuelto, se descarta todo y la conversación sigue con su retry normal.
 *
 * pending es el estado que dejó el paso determinista, y de él se recupera una
 * sola cosa: qué mensaje del **cliente** merecía conservarse. El texto del
 * modelo nunca se guarda en el estado —viviría turnos y competiría con lo que
 * diga el cliente después—, así que Pending vuelve a ser el que ya se había
 * decidido.
 */
func (s *Service) fromHints(
	ctx context.Context,
	in Input,
	state State,
	text string,
	pending State,
	trace *AITrace,
) (State, fillResult, bool) {
	hints, result := s.hinter.Hints(ctx, text)

	// El adaptador ni llegó a preguntar: no cuenta como intento.
	if result == HintSkipped {
		return State{}, fillResult{}, false
	}

	trace.Attempted = true
	trace.Result = result

	if result != HintDelivered {
		return State{}, fillResult{}, false
	}

	hinted := hintText(hints)
	if hinted == "" {
		// Hubo respuesta, pero nada que un resolver pueda leer: una pista que
		// era solo un número, por ejemplo.
		trace.Result = HintInvalid
		return State{}, fillResult{}, false
	}

	/*
	 * Un error aquí es del motor de citas, no de la IA: la pista llegó a pedir
	 * disponibilidad y el motor falló. Se descarta la pista y el turno termina
	 * por el camino determinista, que es lo mismo que habría pasado sin ella.
	 */
	filled, res, err := s.fill(ctx, in, state, hinted)
	if err != nil || res.Filled == 0 {
		trace.Result = HintNotValidated
		return State{}, fillResult{}, false
	}

	trace.Result = HintAccepted
	trace.Used = true

	filled.Pending = pending.Pending
	return filled, res, true
}

/*
 * hintText junta las pistas en algo que fill sepa leer.
 *
 * El orden —servicio y luego día— es el que ya usan los clientes ("corte
 * moderno hoy") y el que serviceText y dayText saben separar.
 *
 * Una pista que sea solo un número se tira: sería el modelo eligiendo de una
 * lista que no ha visto, y fill la tomaría por la opción que el cliente tenía
 * delante. La IA propone texto; elegir de la lista es del cliente.
 */
func hintText(hints Hints) string {
	parts := make([]string, 0, 2)
	for _, part := range []string{hints.Service, hints.Day} {
		part = strings.TrimSpace(part)
		if part == "" || isBareOption(part) {
			continue
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " ")
}
