package conversation

import (
	"context"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Corrección de una reserva que todavía no existe.
 *
 * Estar en la confirmación no congela lo elegido: "mejor el martes a las 10:30"
 * delante de un "¿Confirmo?" es una corrección, no una respuesta inválida.
 *
 * Esto vale **solo para la conversación en curso**. Una cita ya escrita en
 * PostgreSQL no se toca desde aquí: cambiarla o cancelarla es Appointment
 * Management V2, y este paquete ni siquiera sabe leer citas creadas.
 *
 * No hay un segundo intérprete. Una corrección es exactamente esto:
 *
 *  1. mirar de qué campos habla el mensaje (detectRepair);
 *  2. vaciar esos campos y todo lo que dependa de ellos (applyRepair);
 *  3. volver a pasar el mensaje por fill, que es quien ya sabe resolver
 *     servicio, día y hora contra el catálogo, los días abiertos y los huecos
 *     reales.
 *
 * El paso 3 es el que garantiza que una corrección no pueda inventar nada: se
 * valida igual que el primer mensaje de la conversación.
 */

// repairIntent es de qué campos habla el mensaje. No dice con qué valor: eso lo
// resuelve fill después, contra las opciones reales.
type repairIntent struct {
	Service bool
	Day     bool
	Time    bool

	// Shift mueve la hora al hueco contiguo: +1 más tarde, -1 más temprano.
	// Es excluyente con los demás campos.
	Shift int

	// Text es el mensaje sin las marcas de corrección ("mejor", "cámbialo").
	// Es lo que se le pasa a fill.
	Text string
}

func (r repairIntent) any() bool {
	return r.Service || r.Day || r.Time || r.Shift != 0
}

/*
 * changes dice si la corrección tocaría algo ya elegido.
 *
 * Sirve donde fill ya tuvo su oportunidad —los pasos de servicio, día y hora—:
 * si el mensaje solo habla de un campo que además está vacío, fill ya intentó
 * resolverlo y no pudo, y repetirlo daría vueltas sin avanzar.
 */
func (r repairIntent) changes(state State) bool {
	switch {
	case r.Shift != 0:
		return !state.SlotStart.IsZero()
	case r.Service && state.ServiceID != "":
		return true
	case r.Day && !state.Day.IsZero():
		return true
	case r.Time && !state.SlotStart.IsZero():
		return true
	}
	return false
}

/*
 * Marcas de corrección: no nombran ningún campo, solo anuncian el cambio.
 *
 * Se quitan antes de resolver porque resolveService exige que **todas** las
 * palabras con contenido estén en el nombre del servicio: sin esto, "mejor
 * corte básico" no encajaría con "Corte básico".
 */
var repairMarkers = map[string]bool{
	"mejor": true, "prefiero": true, "preferiria": true,
	"cambialo": true, "cambiala": true, "cambiamelo": true, "cambiamela": true,
	"cambia": true, "cambiar": true, "cambiame": true,
	"ponlo": true, "ponla": true, "hazlo": true, "dejalo": true,
	"mas": true, "bien": true,
}

// repairText quita las marcas y deja el mensaje como si fuera una respuesta
// normal, que es lo que fill sabe leer.
func repairText(text string) string {
	fields := strings.Fields(normalize(text))
	kept := make([]string, 0, len(fields))
	for _, f := range fields {
		if repairMarkers[f] {
			continue
		}
		kept = append(kept, f)
	}
	return strings.Join(kept, " ")
}

/*
 * detectRepair mira de qué habla el mensaje, sin decidir todavía nada.
 *
 * Es conservador por diseño: solo cuenta como corrección lo que nombra un
 * servicio **del catálogo de este negocio**, un día con nombre o una hora
 * escrita como tal. Nada de eso está escrito a mano aquí: los servicios salen
 * de in.Services y los días, del horario publicado.
 *
 * Un número suelto nunca es una corrección. En la confirmación "1" y "2" son sí
 * y no, y en los demás pasos es la opción de la lista: reinterpretarlo como
 * servicio o como hora rompería la forma en que ya responde la gente.
 */
func detectRepair(text string, services []business.Service, now time.Time) repairIntent {
	if isBareOption(text) {
		return repairIntent{}
	}

	normalized := normalize(text)

	// "más tarde" / "un poco más temprano": se mira antes de quitar marcas,
	// porque "más" es justo lo que le da el sentido.
	switch {
	case strings.Contains(normalized, "mas tarde"):
		return repairIntent{Shift: 1, Text: normalized}
	case strings.Contains(normalized, "mas temprano"):
		return repairIntent{Shift: -1, Text: normalized}
	}

	cleaned := repairText(text)
	intent := repairIntent{Text: cleaned}

	if _, ok := parseClock(cleaned); ok {
		intent.Time = true
	}
	if _, _, ok := namedDay(dayText(cleaned), now); ok {
		intent.Day = true
	}
	if match := resolveService(serviceText(cleaned), services); match.Ok || match.Ambiguous() {
		intent.Service = true
	}

	return intent
}

/*
 * applyRepair vacía lo que la corrección invalida.
 *
 * La regla es conservadora a propósito: **cualquier** corrección suelta la
 * hora. La disponibilidad depende del servicio —su duración mueve la rejilla de
 * huecos— y del día, así que un hueco que no se ha vuelto a validar no puede
 * sobrevivir a un cambio. Conservarlo en silencio es exactamente lo que llevaría
 * a confirmar una cosa y crear otra.
 *
 * Lo que la corrección no menciona se conserva: cambiar el día no obliga a
 * repetir el servicio.
 */
func applyRepair(state State, intent repairIntent) State {
	/*
	 * Pending se tira siempre. Es el mensaje a medias de un turno anterior, y
	 * dejarlo vivo permitiría que un dato viejo rellenase en silencio el hueco
	 * que la corrección acaba de abrir.
	 */
	state.Pending = ""
	state.Attempts = 0

	if intent.Service {
		state.ServiceID = ""
		state.ServiceIDs = nil
	}
	if intent.Day {
		state.Day = time.Time{}
		state.Days = nil
	}

	state.SlotStart = time.Time{}
	state.Slots = nil
	return state
}

/*
 * onRepair aplica la corrección y vuelve a preguntar lo que haga falta.
 *
 * Termina siempre en render, igual que un mensaje normal: si los tres campos
 * quedan resueltos se pide confirmación otra vez, y si falta alguno se pregunta
 * por él. Ningún camino llama a CreateAppointment: la cita sigue necesitando un
 * *sí* explícito después.
 */
func (s *Service) onRepair(ctx context.Context, in Input, state State, intent repairIntent) (string, bool, error) {
	if intent.Shift != 0 {
		return s.shiftSlot(ctx, in, state, intent.Shift)
	}

	/*
	 * La hora de antes se guarda para poder **revalidarla**, no para
	 * conservarla: solo se recupera si sigue existiendo de verdad para el
	 * servicio nuevo, y pasando por el mismo resolver de siempre.
	 *
	 * Solo aplica cuando el cliente cambió únicamente el servicio. Si cambió el
	 * día, la hora anterior no significa nada en el día nuevo; si dio una hora,
	 * manda la suya.
	 */
	revalidate := ""
	if intent.Service && !intent.Day && !intent.Time && !state.SlotStart.IsZero() {
		revalidate = clock(state.SlotStart)
	}

	state = applyRepair(state, intent)

	filled, res, err := s.fill(ctx, in, state, intent.Text)
	if err != nil {
		return s.giveUpOnError(ctx, in, err)
	}

	/*
	 * Solo se recupera la hora exacta. Un "lo más cercano" aquí movería la cita
	 * hasta hora y media sin que el cliente hubiera dicho nada de la hora: si
	 * la suya ya no está, se le enseñan las que hay.
	 */
	if res.Need == StepSlot && revalidate != "" {
		again, againRes, err := s.fill(ctx, in, filled, revalidate)
		if err == nil && againRes.Need == "" && !againRes.Approx {
			filled, res = again, againRes
		}
	}

	res.Repaired = true

	return s.render(ctx, in, filled, res)
}

/*
 * shiftSlot mueve la cita al hueco contiguo.
 *
 * "más tarde" no es una hora: es una dirección. Necesita los tres campos ya
 * resueltos y se apoya en la disponibilidad real del motor, sin inventar
 * horarios ni suponer que el hueco siguiente existe.
 */
func (s *Service) shiftSlot(ctx context.Context, in Input, state State, direction int) (string, bool, error) {
	if state.ServiceID == "" || state.Day.IsZero() || state.SlotStart.IsZero() {
		return s.retry(ctx, in, state, "Dime a qué hora te viene bien, por ejemplo 10:15.")
	}

	slots, err := s.availableSlots(ctx, in, state)
	if err != nil {
		return s.giveUpOnError(ctx, in, err)
	}

	next, ok := neighbourSlot(slots, state.SlotStart, direction)
	if !ok {
		/*
		 * No hay hueco en esa dirección. La reserva se queda exactamente como
		 * estaba —la hora elegida no se toca— y se vuelve a preguntar lo mismo,
		 * para que el estado y lo que ve el cliente sigan coincidiendo.
		 */
		note := "No me queda nada más tarde ese día."
		if direction < 0 {
			note = "No me queda nada más temprano ese día."
		}
		reply, handled, err := s.render(ctx, in, state, fillResult{})
		if err != nil || !handled {
			return reply, handled, err
		}
		return note + "\n\n" + reply, true, nil
	}

	state.SlotStart = next
	// La lista ofrecida ya no describe lo elegido: se suelta para que se vuelva
	// a calcular cuando haga falta.
	state.Slots = nil
	state.Attempts = 0
	state.Pending = ""

	return s.render(ctx, in, state, fillResult{Repaired: true})
}

/*
 * availableSlots pide al motor los huecos del día, sin recortar.
 *
 * slotOptions recorta a los que caben en un mensaje, y para enumerar está bien;
 * para moverse al hueco contiguo, no: el recorte haría decir "no queda nada más
 * tarde" cuando sí quedaba.
 */
func (s *Service) availableSlots(ctx context.Context, in Input, state State) ([]time.Time, error) {
	slots, err := s.booker.GetAvailableSlots(ctx, in.Business.ID, state.ServiceID, state.Day)
	if err != nil {
		return nil, err
	}

	starts := make([]time.Time, 0, len(slots))
	for _, slot := range slots {
		starts = append(starts, slot.StartsAt)
	}
	return starts, nil
}

// neighbourSlot es el hueco libre más próximo en una dirección, sin contar el
// actual. ok=false cuando no hay ninguno.
func neighbourSlot(slots []time.Time, from time.Time, direction int) (time.Time, bool) {
	var (
		best  time.Time
		found bool
	)
	for _, slot := range slots {
		switch {
		case direction > 0 && slot.After(from):
			if !found || slot.Before(best) {
				best, found = slot, true
			}
		case direction < 0 && slot.Before(from):
			if !found || slot.After(best) {
				best, found = slot, true
			}
		}
	}
	return best, found
}
