package conversation

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Rellenado de servicio, día y hora desde el mismo mensaje.
 *
 * Los tres campos se piden en orden, pero no hace falta que lleguen en mensajes
 * distintos: "quiero corte moderno el viernes a las 10:15" trae los tres. La
 * misma función atiende ese caso y el de siempre —una respuesta por pregunta—,
 * porque lo que decide qué resolver no es el paso en el que estaba la
 * conversación, sino qué campos siguen vacíos.
 *
 * Cada campo se valida contra las opciones reales:
 *
 *  - el servicio, contra el catálogo del negocio (o contra los candidatos que
 *    se le acaban de enseñar);
 *  - el día, contra los días que el negocio abre de verdad;
 *  - la hora, contra los huecos que devuelve el motor de citas.
 *
 * Nada se inventa: un día cerrado o una hora que no existe no rellenan nada, y
 * se vuelve a preguntar solo por eso.
 */

// fillResult cuenta qué pasó al mirar un mensaje.
type fillResult struct {
	// Need es el campo que falta. Vacío = servicio, día y hora resueltos.
	Need Step

	// Candidates son las opciones entre las que hay que elegir cuando lo que
	// dijo el cliente encaja con varias.
	Candidates []int

	// Approx: la hora elegida es la más cercana a lo pedido, no una exacta.
	Approx bool

	// Filled es cuántos campos rellenó este mensaje. Cero significa que no
	// aportó nada y cuenta como intento fallido.
	Filled int

	// DayExhausted: el día elegido se quedó sin huecos y hay que elegir otro.
	DayExhausted bool

	/*
	 * ClosedDay es cómo llamó el cliente a un día que se entendió pero que el
	 * negocio no abre ("el sábado", "pasado mañana").
	 *
	 * Separa "no te entendí" de "te entendí y ese día no abrimos", que hasta
	 * ahora se contestaban igual.
	 */
	ClosedDay string

	// Repaired: este mensaje corrigió una reserva ya encarrilada. Cambia el
	// tono de la respuesta, no lo que se valida.
	Repaired bool

	/*
	 * Asked es el paso en el que estaba la conversación.
	 *
	 * Distingue "te pregunté y no te entendí" de "todavía no te había
	 * preguntado": en el primer caso se repite la duda, en el segundo se enseña
	 * la lista por primera vez.
	 */
	Asked Step
}

/*
 * fill recorre los campos que faltan y los resuelve con lo que haya.
 *
 * Las fuentes son el mensaje de ahora y, detrás, el último mensaje informativo
 * que quedó a medias (state.Pending). Eso es lo que permite que "corte moderno
 * el sábado a las 10" —con el sábado cerrado— conserve el servicio y la hora, y
 * que al responder "lunes" la reserva quede completa sin volver a preguntar.
 */
func (s *Service) fill(ctx context.Context, in Input, state State, text string) (State, fillResult, error) {
	sources := []string{text}
	if state.Pending != "" && state.Pending != text {
		sources = append(sources, state.Pending)
	}

	// El paso en el que estaba la conversación es el único campo al que puede
	// responder un número suelto. Ver optionSources.
	asked := state.Step
	res := fillResult{Asked: asked}

	// El reloj, situado en la zona del negocio, hace falta en varios puntos:
	// para resolver el día y para saber si el mensaje trae uno.
	now := s.localNow(in)

	// --- servicio ---
	if state.ServiceID == "" {
		offered := s.serviceOptions(in, state)
		match := resolveFrom(optionSources(sources, asked == StepService), func(src string) resolution {
			return resolveService(serviceText(src), offered)
		})

		switch {
		case match.Ok:
			state.ServiceID = offered[match.Index].ID
			state.ServiceIDs = serviceIDs(offered)
			res.Filled++
		case match.Ambiguous():
			state.ServiceIDs = pickIDs(offered, match.Candidates)
			res.Need, res.Candidates = StepService, match.Candidates
			return carry(state, text, res, now), res, nil
		default:
			res.Need = StepService
			return carry(state, text, res, now), res, nil
		}
	}

	// --- día ---
	if state.Day.IsZero() {
		days := s.dayOptions(in, state)
		if len(days) == 0 {
			res.Need = StepDay
			return carry(state, text, res, now), res, nil
		}

		daySources := optionSources(sources, asked == StepDay)
		match := resolveFrom(daySources, func(src string) resolution {
			return resolveDay(dayText(src), days, now)
		})

		switch {
		case match.Ok:
			state.Day = days[match.Index]
			state.Days = days
			state.Slots = nil
			res.Filled++
		case match.Ambiguous():
			state.Days = pickDays(days, match.Candidates)
			res.Need, res.Candidates = StepDay, match.Candidates
			return carry(state, text, res, now), res, nil
		default:
			state.Days = days
			res.Need = StepDay
			/*
			 * Puede que el día se entendiera perfectamente y el negocio no
			 * abra ese día: resolveDay no lo distingue, y aquí sí se puede.
			 *
			 * Se mira en las mismas fuentes que acaba de mirar el resolver, no
			 * solo en el mensaje de ahora: el día pudo venir en el mensaje
			 * anterior, que es justo lo que Pending conserva.
			 */
			res.ClosedDay = closedDayFrom(daySources, in.Hours, now)
			return carry(state, text, res, now), res, nil
		}
	}

	// --- hora ---
	if state.SlotStart.IsZero() {
		slots, err := s.slotOptions(ctx, in, state)
		if err != nil {
			res.Need = StepSlot
			return state, res, err
		}
		if len(slots) == 0 {
			/*
			 * El día elegido se quedó sin huecos. Se suelta el día —no el
			 * servicio— y se vuelve a preguntar solo por la fecha.
			 */
			state.Day = time.Time{}
			state.Days = nil
			state.Slots = nil
			res.Need, res.DayExhausted = StepDay, true
			return carry(state, text, res, now), res, nil
		}

		match := resolveFrom(optionSources(sources, asked == StepSlot), func(src string) resolution {
			return resolveSlot(src, slots)
		})

		if !match.Ok {
			state.Slots = slots
			res.Need = StepSlot
			return carry(state, text, res, now), res, nil
		}

		state.SlotStart = slots[match.Index]
		state.Slots = slots
		res.Approx = match.Approx
		res.Filled++
	}

	// Los tres resueltos: no queda nada que minar del mensaje.
	state.Pending = ""
	return state, res, nil
}

/*
 * carry decide si el mensaje merece guardarse para el siguiente turno.
 *
 * Se guarda el que aportó algo y dejó campos sin cubrir: un "no sé" no puede
 * desplazar al mensaje que traía la hora buena.
 *
 * Una ambigüedad cuenta como aportar: "quiero corte el martes" no eligió
 * servicio, pero sí dijo el día, y ese dato tiene que sobrevivir a la
 * aclaración.
 *
 * Y cuenta también traer el dato de un campo **posterior** al que se está
 * pidiendo. fill va en orden y se para en el primer hueco, así que un mensaje
 * como "hoy tienes chance" muere en el paso del servicio sin que nadie llegue a
 * mirar el "hoy": sin esto, el cliente tiene que repetir un dato que ya había
 * dado. Lo que se conserva no es el mensaje entero por si acaso, sino solo el
 * que trae algo que un resolver reconoce por su forma.
 */
func carry(state State, text string, res fillResult, now time.Time) State {
	if res.Need == "" {
		return state
	}

	/*
	 * Un número suelto lo consumió el paso al que respondía y no significa nada
	 * fuera de él: optionSources ya se lo niega a los demás campos. Guardarlo
	 * dejaría que el "3" con el que se eligió el servicio eligiera también el
	 * día un par de turnos después, si para entonces el cliente contesta algo
	 * que no se entiende.
	 */
	if isBareOption(text) {
		return state
	}

	if res.Filled > 0 || len(res.Candidates) > 0 || carriesLaterField(text, now) {
		state.Pending = text
	}
	return state
}

/*
 * carriesLaterField dice si el mensaje trae un día o una hora reconocibles.
 *
 * Es deliberadamente estrecho: solo lo que namedDay y parseClock aceptan por su
 * forma —un día con nombre, una hora escrita como tal—. El resto del mensaje da
 * igual, y si no hay ninguna de las dos cosas no se guarda nada: guardar por si
 * acaso llenaría Pending de ruido que luego compite con lo que el cliente diga
 * después.
 *
 * Un número suelto no llega hasta aquí —carry lo descarta antes— y tampoco lo
 * aceptaría ninguno de los dos: para parseClock, un número sin marca horaria no
 * es una hora.
 */
func carriesLaterField(text string, now time.Time) bool {
	if _, _, ok := namedDay(dayText(text), now); ok {
		return true
	}
	_, ok := parseClock(text)
	return ok
}

// resolveFrom prueba las fuentes en orden y se queda con la primera que diga
// algo. Una ambigüedad también es decir algo: corta la búsqueda.
func resolveFrom(sources []string, resolve func(string) resolution) resolution {
	for _, src := range sources {
		if src == "" {
			continue
		}
		if res := resolve(src); res.Ok || res.Ambiguous() {
			return res
		}
	}
	return unresolved()
}

/*
 * optionSources decide qué fuentes puede leer un campo.
 *
 * Un número suelto es la respuesta a la pregunta que se acaba de hacer y nada
 * más. Sin esta regla, el "1" con el que el cliente elige el servicio serviría
 * también como día 1 y hora 1, y la conversación saltaría hasta la
 * confirmación sin que nadie hubiera elegido fecha.
 *
 * Las respuestas que no son un número suelto —"viernes 4", "a las 10"— pasan
 * siempre: ahí el número va acompañado y no puede confundirse con una opción.
 */
func optionSources(sources []string, allowOption bool) []string {
	if allowOption {
		return sources
	}

	out := make([]string, 0, len(sources))
	for _, src := range sources {
		if !isBareOption(src) {
			out = append(out, src)
		}
	}
	return out
}

// isBareOption dice si el mensaje entero es un número, con la misma tolerancia
// de formato que pick ("2.", "2)").
func isBareOption(text string) bool {
	trimmed := strings.TrimRight(strings.TrimSpace(text), ".)-")
	_, err := strconv.Atoi(strings.TrimSpace(trimmed))
	return err == nil
}

// --- opciones reales de cada campo ------------------------------------------

/*
 * serviceOptions son los servicios contra los que se interpreta.
 *
 * Si ya se le enseñó una lista al cliente, esa manda: el número que responda
 * tiene que señalar a lo que vio. Si todavía no se le ha enseñado ninguna
 * —porque lo dijo todo en el primer mensaje—, se usa el catálogo reservable.
 */
func (s *Service) serviceOptions(in Input, state State) []business.Service {
	if len(state.ServiceIDs) > 0 {
		return offeredServices(in.Services, state.ServiceIDs)
	}
	return bookableServices(in.Services)
}

// dayOptions son los días ya ofrecidos o, si no se ofreció ninguno, los
// próximos abiertos. Siempre días que el negocio abre de verdad.
func (s *Service) dayOptions(in Input, state State) []time.Time {
	if len(state.Days) > 0 {
		return state.Days
	}
	return openDays(in.Hours, s.localNow(in), daysOffered)
}

// slotOptions son los huecos ya ofrecidos o, si no se ofreció ninguno, los que
// el motor calcule para el servicio y el día elegidos.
func (s *Service) slotOptions(ctx context.Context, in Input, state State) ([]time.Time, error) {
	if len(state.Slots) > 0 {
		return state.Slots, nil
	}

	slots, err := s.booker.GetAvailableSlots(ctx, in.Business.ID, state.ServiceID, state.Day)
	if err != nil {
		return nil, err
	}
	if len(slots) > slotsOffered {
		slots = slots[:slotsOffered]
	}

	starts := make([]time.Time, 0, len(slots))
	for _, slot := range slots {
		starts = append(starts, slot.StartsAt)
	}
	return starts, nil
}

// localNow sitúa el reloj en la zona del negocio: "mañana" es mañana allí.
func (s *Service) localNow(in Input) time.Time {
	now := s.now()
	if loc, err := time.LoadLocation(in.Business.Timezone); err == nil {
		return now.In(loc)
	}
	return now
}

func pickIDs(services []business.Service, indexes []int) []string {
	out := make([]string, 0, len(indexes))
	for _, i := range indexes {
		out = append(out, services[i].ID)
	}
	return out
}

func pickDays(days []time.Time, indexes []int) []time.Time {
	out := make([]time.Time, 0, len(indexes))
	for _, i := range indexes {
		out = append(out, days[i])
	}
	return out
}
