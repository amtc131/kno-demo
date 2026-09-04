package conversation

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/booking"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Booker es lo que la conversación necesita del motor de citas.
 *
 * Se declara aquí, del lado del consumidor, y lo cumple *booking.Service sin
 * saberlo. Así los tests de la conversación no necesitan un repositorio de
 * citas real y el motor no se entera de que existe WhatsApp.
 */
type Booker interface {
	GetAvailableSlots(ctx context.Context, businessID, serviceID string, date time.Time) ([]booking.Slot, error)
	CreateAppointment(ctx context.Context, req booking.NewAppointment) (booking.Appointment, error)
}

const (
	// daysOffered son los próximos días abiertos que se enumeran.
	daysOffered = 5
	// slotsOffered acota la lista de horas: una jornada entera son demasiadas
	// opciones para un mensaje de WhatsApp.
	slotsOffered = 10
	// maxAttempts antes de rendirse y devolver al cliente al camino de siempre.
	maxAttempts = 3
	// horizonDays es hasta dónde se busca para reunir daysOffered días
	// abiertos. Cubre un negocio que abra un solo día por semana.
	horizonDays = 21
)

/*
 * Service lleva la conversación.
 *
 * No decide si un hueco es válido: eso lo hace booking. Aquí solo se traduce
 * entre el texto del cliente y las llamadas al motor.
 */
type Service struct {
	booker Booker
	store  Store
	now    func() time.Time
}

func NewService(booker Booker, store Store) *Service {
	return &Service{booker: booker, store: store, now: time.Now}
}

/*
 * Input es el contexto ya resuelto de un mensaje.
 *
 * Llega acotado por business_id desde el handler: la conversación no consulta
 * nada por su cuenta, igual que el matcher.
 */
type Input struct {
	Business business.Business
	Services []business.Service
	Hours    []business.DayHours

	// Phone es el wa_id de quien escribe: es el teléfono de la cita y, con el
	// negocio, la clave del estado.
	Phone string
	// ProfileName es el nombre del perfil de WhatsApp. Si viene, se evita
	// preguntarlo.
	ProfileName string
	Text        string

	/*
	 * Fallback es qué contestar cuando la conversación no puede seguir: hoy,
	 * el enlace externo de reservas. Lo pasa el handler para que este paquete
	 * no sepa que Setmore existe.
	 */
	Fallback string
}

/*
 * Outcome es lo que pasó al atender un mensaje.
 *
 * Existe para que el handler pueda registrar en el log qué ocurrió —en qué paso
 * iba el cliente, si se rindió, si se creó una cita— sin que este paquete sepa
 * que existe un logger. Nada aquí lleva datos personales: ni el texto del
 * cliente, ni su nombre, ni su teléfono.
 */
type Outcome struct {
	Reply   string
	Handled bool

	// Step es el paso que respondía este mensaje. Next es el paso al que se
	// llevó al cliente, vacío si la conversación terminó. Juntos dicen dónde
	// avanza y dónde se atasca la gente.
	Step Step
	Next Step

	// GaveUp: la conversación se rindió y devolvió el camino de siempre.
	GaveUp bool

	// Appointment es la cita creada por este mensaje, si la hubo.
	Appointment *booking.Appointment
}

/*
 * Start intenta abrir una conversación de reserva.
 *
 * Devuelve ok=false si al negocio le falta algo para poder reservar. Ese "no
 * puedo" es deliberado y es la regla de toda la integración: si el dato no
 * está, se cae al camino que ya funciona en vez de improvisar.
 */
func (s *Service) Start(ctx context.Context, in Input) (Outcome, bool) {
	bookable := bookableServices(in.Services)

	/*
	 * La zona se comprueba aquí y no solo al ofrecer días: con más de un
	 * servicio, el primer paso no la necesita, y sin esta comprobación se
	 * abriría una conversación condenada a morir en el paso siguiente.
	 */
	if in.Business.Timezone != "" {
		if _, err := time.LoadLocation(in.Business.Timezone); err != nil {
			return Outcome{}, false
		}
	}

	switch {
	case in.Business.Timezone == "":
		return Outcome{}, false
	case !hasOpenDay(in.Hours):
		return Outcome{}, false
	case len(bookable) == 0:
		return Outcome{}, false
	case in.Phone == "":
		return Outcome{}, false
	}

	state := State{CustomerName: strings.TrimSpace(in.ProfileName)}

	// Con un solo servicio reservable no hay nada que elegir: se salta el paso.
	if len(bookable) == 1 {
		state.ServiceID = bookable[0].ID
		reply, ok := s.askDay(ctx, in, state, "")
		if !ok {
			return Outcome{}, false
		}
		return Outcome{Reply: reply, Handled: true, Next: StepDay}, true
	}

	state.Step = StepService
	state.ServiceIDs = serviceIDs(bookable)
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return Outcome{}, false
	}

	return Outcome{
		Reply: "Con gusto 💈 ¿Qué servicio quieres?\n\n" + numbered(serviceLabels(bookable)) +
			"\n\nResponde con el número. Escribe *cancelar* para salir.",
		Handled: true,
		Next:    StepService,
	}, true
}

/*
 * Handle continúa una conversación ya abierta.
 *
 * handled=false significa "aquí no había conversación": el mensaje sigue su
 * camino normal por el matcher.
 */
func (s *Service) Handle(ctx context.Context, in Input) (Outcome, error) {
	if in.Business.ID == "" || in.Phone == "" {
		return Outcome{}, nil
	}

	state, ok, err := s.store.Get(ctx, in.Business.ID, in.Phone)
	if err != nil {
		return Outcome{}, err
	}
	if !ok {
		return Outcome{}, nil
	}

	text := strings.TrimSpace(in.Text)
	if isCancel(text) {
		if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
			return Outcome{}, err
		}
		return Outcome{
			Reply:   "Listo, cancelé la reserva. Aquí estoy si necesitas algo más 👋",
			Handled: true,
			Step:    state.Step,
		}, nil
	}

	var (
		reply       string
		handled     bool
		appointment *booking.Appointment
		stepErr     error
	)

	switch state.Step {
	case StepService:
		reply, handled, stepErr = s.onService(ctx, in, state, text)
	case StepDay:
		reply, handled, stepErr = s.onDay(ctx, in, state, text)
	case StepSlot:
		reply, handled, stepErr = s.onSlot(ctx, in, state, text)
	case StepName:
		reply, handled, stepErr = s.onName(ctx, in, state, text)
	case StepConfirm:
		reply, handled, appointment, stepErr = s.onConfirm(ctx, in, state, text)
	default:
		// Estado corrupto: se limpia y se deja seguir por el camino normal.
		if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
			return Outcome{}, err
		}
		return Outcome{}, nil
	}

	out := Outcome{
		Reply:       reply,
		Handled:     handled,
		Step:        state.Step,
		Appointment: appointment,
	}

	// Dónde quedó el cliente. Sin estado guardado, la conversación terminó: o
	// se completó, o se canceló, o se rindió.
	if next, ok, err := s.store.Get(ctx, in.Business.ID, in.Phone); err == nil && ok {
		out.Next = next.Step
	}

	/*
	 * giveUp devuelve exactamente el texto de fallback y deja la conversación
	 * cerrada. Distinguirlo importa: en el log, un abandono y una reserva
	 * completada son lo mismo salvo por esto.
	 */
	out.GaveUp = handled && out.Next == "" && appointment == nil &&
		in.Fallback != "" && reply == in.Fallback

	return out, stepErr
}

// --- pasos -----------------------------------------------------------------

func (s *Service) onService(ctx context.Context, in Input, state State, text string) (string, bool, error) {
	offered := offeredServices(in.Services, state.ServiceIDs)
	res := resolveService(text, offered)

	if res.Ambiguous() {
		return s.narrowServices(ctx, in, state, offered, res.Candidates)
	}
	if !res.Ok {
		return s.retry(ctx, in, state, "No entendí cuál. Dime el número o el nombre del servicio.")
	}

	state.ServiceID = offered[res.Index].ID
	reply, ok := s.askDay(ctx, in, state, "")
	if !ok {
		return s.giveUp(ctx, in)
	}
	return reply, true, nil
}

/*
 * narrowServices vuelve a preguntar con los candidatos y solo con ellos.
 *
 * La lista ofrecida se reduce en el estado, así que el número que responda el
 * cliente se resuelve contra lo que acaba de ver. Cuenta como intento: sin eso,
 * una respuesta que siempre empata dejaría la conversación dando vueltas.
 */
func (s *Service) narrowServices(ctx context.Context, in Input, state State, offered []business.Service, candidates []int) (string, bool, error) {
	ids := make([]string, 0, len(candidates))
	labels := make([]string, 0, len(candidates))
	for _, i := range candidates {
		ids = append(ids, offered[i].ID)
		labels = append(labels, offered[i].Name)
	}

	state.ServiceIDs = ids
	return s.retry(ctx, in, state,
		"¿Cuál de estos?\n\n"+numbered(labels)+"\n\nResponde con el número o el nombre.")
}

func (s *Service) onDay(ctx context.Context, in Input, state State, text string) (string, bool, error) {
	// El "ahora" se sitúa en la zona del negocio: "mañana" es mañana allí.
	now := s.now()
	if loc, err := time.LoadLocation(in.Business.Timezone); err == nil {
		now = now.In(loc)
	}

	res := resolveDay(text, state.Days, now)

	if res.Ambiguous() {
		return s.narrowDays(ctx, in, state, res.Candidates)
	}
	if !res.Ok {
		return s.retry(ctx, in, state,
			"No entendí qué día. Dime el número, el día de la semana o *mañana*.")
	}

	state.Day = state.Days[res.Index]
	reply, ok, err := s.askSlot(ctx, in, state, "")
	if err != nil {
		return s.giveUpOnError(ctx, in, err)
	}
	if !ok {
		// Ese día se quedó sin huecos: se vuelven a ofrecer los días.
		reply, ok := s.askDay(ctx, in, state,
			"Ese día ya no tiene horarios libres. Estos días sí:")
		if !ok {
			return s.giveUp(ctx, in)
		}
		return reply, true, nil
	}
	return reply, true, nil
}

// narrowDays reduce los días ofrecidos a los que encajan. Pasa con un negocio
// que abre un solo día por semana: "lunes" señala a cinco lunes distintos.
func (s *Service) narrowDays(ctx context.Context, in Input, state State, candidates []int) (string, bool, error) {
	days := make([]time.Time, 0, len(candidates))
	labels := make([]string, 0, len(candidates))
	for _, i := range candidates {
		days = append(days, state.Days[i])
		labels = append(labels, longDate(state.Days[i]))
	}

	state.Days = days
	return s.retry(ctx, in, state,
		"¿Cuál de estos días?\n\n"+numbered(labels)+"\n\nResponde con el número.")
}

func (s *Service) onSlot(ctx context.Context, in Input, state State, text string) (string, bool, error) {
	res := resolveSlot(text, state.Slots)
	if !res.Ok {
		return s.retry(ctx, in, state,
			"No entendí la hora. Dime el número o la hora, por ejemplo 10:15.")
	}

	state.SlotStart = state.Slots[res.Index]
	state.Attempts = 0

	/*
	 * Una hora aproximada elige el hueco más cercano, pero no reserva: se dice
	 * cuál es y se pasa por la confirmación de siempre. El cliente ve la hora
	 * exacta antes de que exista ninguna cita.
	 */
	note := ""
	if res.Approx {
		note = "Lo más cercano que tengo es a las " + clock(state.SlotStart) + "."
	}

	// Con el nombre del perfil de WhatsApp no hace falta preguntarlo.
	if state.CustomerName != "" {
		return s.askConfirm(ctx, in, state, note)
	}

	state.Step = StepName
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false, err
	}
	if note != "" {
		note += " "
	}
	return note + "¿A nombre de quién la agendo?", true, nil
}

func (s *Service) onName(ctx context.Context, in Input, state State, text string) (string, bool, error) {
	name := strings.TrimSpace(text)
	if name == "" || len([]rune(name)) > 80 {
		return s.retry(ctx, in, state, "Dime un nombre para la cita, por favor.")
	}

	state.CustomerName = name
	state.Attempts = 0
	return s.askConfirm(ctx, in, state, "")
}

func (s *Service) onConfirm(ctx context.Context, in Input, state State, text string) (string, bool, *booking.Appointment, error) {
	switch {
	case isYes(text):
		return s.create(ctx, in, state)
	case isNo(text):
		if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
			return "", false, nil, err
		}
		return "Sin problema, no agendé nada. Aquí estoy cuando quieras 👋", true, nil, nil
	default:
		reply, handled, err := s.retry(ctx, in, state, "Responde *sí* para confirmar o *no* para cancelar.")
		return reply, handled, nil, err
	}
}

/*
 * create es el único punto que escribe.
 *
 * ErrSlotTaken no es un error a propagar: significa que otro cliente ganó ese
 * hueco entre que se ofreció y se confirmó. Es exactamente lo que protege la
 * restricción de exclusión de PostgreSQL, y aquí se traduce en volver a
 * ofrecer las horas que quedan.
 */
func (s *Service) create(ctx context.Context, in Input, state State) (string, bool, *booking.Appointment, error) {
	appointment, err := s.booker.CreateAppointment(ctx, booking.NewAppointment{
		BusinessID:    in.Business.ID,
		ServiceID:     state.ServiceID,
		CustomerName:  state.CustomerName,
		CustomerPhone: in.Phone,
		StartsAt:      state.SlotStart,
	})

	if errors.Is(err, booking.ErrSlotTaken) {
		reply, ok, slotErr := s.askSlot(ctx, in, state,
			"Justo acaban de tomar ese horario 😅 Estos siguen libres:")
		if slotErr != nil {
			reply, handled, giveErr := s.giveUpOnError(ctx, in, slotErr)
			return reply, handled, nil, giveErr
		}
		if !ok {
			reply, handled, giveErr := s.giveUp(ctx, in)
			return reply, handled, nil, giveErr
		}
		return reply, true, nil, nil
	}
	if err != nil {
		reply, handled, giveErr := s.giveUpOnError(ctx, in, err)
		return reply, handled, nil, giveErr
	}

	if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
		return "", false, nil, err
	}

	loc := appointment.StartsAt.Location()
	return fmt.Sprintf("¡Listo, %s! 💈 Tu cita quedó para el %s a las %s.\n\n"+
		"Si necesitas cambiarla, escríbenos por aquí.",
		state.CustomerName,
		longDate(appointment.StartsAt.In(loc)),
		clock(appointment.StartsAt.In(loc)),
	), true, &appointment, nil
}

// --- preguntas -------------------------------------------------------------

func (s *Service) askDay(ctx context.Context, in Input, state State, header string) (string, bool) {
	loc, err := time.LoadLocation(in.Business.Timezone)
	if err != nil {
		return "", false
	}

	days := openDays(in.Hours, s.now().In(loc), daysOffered)
	if len(days) == 0 {
		return "", false
	}

	state.Step = StepDay
	state.Days = days
	state.Slots = nil
	state.Attempts = 0
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false
	}

	if header == "" {
		header = "¿Qué día te viene bien?"
	}
	labels := make([]string, 0, len(days))
	for _, d := range days {
		labels = append(labels, longDate(d))
	}

	return header + "\n\n" + numbered(labels) +
		"\n\nResponde con el número. Escribe *cancelar* para salir.", true
}

func (s *Service) askSlot(ctx context.Context, in Input, state State, header string) (string, bool, error) {
	slots, err := s.booker.GetAvailableSlots(ctx, in.Business.ID, state.ServiceID, state.Day)
	if err != nil {
		return "", false, err
	}
	if len(slots) == 0 {
		return "", false, nil
	}

	if len(slots) > slotsOffered {
		slots = slots[:slotsOffered]
	}

	starts := make([]time.Time, 0, len(slots))
	labels := make([]string, 0, len(slots))
	for _, slot := range slots {
		starts = append(starts, slot.StartsAt)
		labels = append(labels, clock(slot.StartsAt))
	}

	state.Step = StepSlot
	state.Slots = starts
	state.Attempts = 0
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false, err
	}

	if header == "" {
		header = fmt.Sprintf("Horarios libres el %s:", longDate(state.Day))
	}
	return header + "\n\n" + numbered(labels) +
		"\n\nResponde con el número. Escribe *cancelar* para salir.", true, nil
}

func (s *Service) askConfirm(ctx context.Context, in Input, state State, note string) (string, bool, error) {
	state.Step = StepConfirm
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false, err
	}

	name := serviceName(in.Services, state.ServiceID)
	if note != "" {
		note += "\n\n"
	}
	return note + fmt.Sprintf("Confirmo tu cita:\n\n• %s\n• %s a las %s\n• A nombre de %s\n\n"+
		"¿Confirmo? Responde *sí* o *no*.",
		name, longDate(state.SlotStart), clock(state.SlotStart), state.CustomerName,
	), true, nil
}

// --- salidas ---------------------------------------------------------------

// retry vuelve a preguntar lo mismo, hasta agotar los intentos.
func (s *Service) retry(ctx context.Context, in Input, state State, message string) (string, bool, error) {
	state.Attempts++
	if state.Attempts >= maxAttempts {
		return s.giveUp(ctx, in)
	}
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false, err
	}
	return message, true, nil
}

// giveUp abandona la conversación y devuelve al cliente al camino de siempre.
func (s *Service) giveUp(ctx context.Context, in Input) (string, bool, error) {
	if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
		return "", false, err
	}
	return in.Fallback, true, nil
}

// giveUpOnError hace lo mismo, pero deja subir el error para que el handler lo
// registre. El cliente recibe el camino de siempre, no el fallo.
func (s *Service) giveUpOnError(ctx context.Context, in Input, cause error) (string, bool, error) {
	if err := s.store.Clear(ctx, in.Business.ID, in.Phone); err != nil {
		return "", false, err
	}
	return in.Fallback, true, cause
}

// --- utilidades ------------------------------------------------------------

// bookableServices son los que tienen duración configurada. Sin ella el motor
// se niega a calcular, así que ofrecerlos sería ofrecer un callejón sin salida.
func bookableServices(services []business.Service) []business.Service {
	var out []business.Service
	for _, svc := range services {
		if svc.DurationMinutes > 0 {
			out = append(out, svc)
		}
	}
	return out
}

/*
 * offeredServices devuelve, en el orden en que se enumeraron, los servicios que
 * el cliente tiene delante.
 *
 * Es lo que se le pasa al resolver: interpretar contra el catálogo entero
 * podría elegir algo que nunca se le ofreció.
 */
func offeredServices(all []business.Service, ids []string) []business.Service {
	out := make([]business.Service, 0, len(ids))
	for _, id := range ids {
		for _, svc := range all {
			if svc.ID == id {
				out = append(out, svc)
				break
			}
		}
	}
	return out
}

func serviceIDs(services []business.Service) []string {
	out := make([]string, 0, len(services))
	for _, svc := range services {
		out = append(out, svc.ID)
	}
	return out
}

func serviceLabels(services []business.Service) []string {
	out := make([]string, 0, len(services))
	for _, svc := range services {
		out = append(out, svc.Name)
	}
	return out
}

func serviceName(services []business.Service, id string) string {
	for _, svc := range services {
		if svc.ID == id {
			return svc.Name
		}
	}
	return id
}

func hasOpenDay(week []business.DayHours) bool {
	for _, d := range week {
		if !d.Closed {
			return true
		}
	}
	return false
}

/*
 * openDays reúne los próximos días abiertos a partir de hoy.
 *
 * Se enumeran en vez de pedir la fecha por escrito: así no hace falta
 * interpretar "el viernes" —¿este o el siguiente?— ni duplicar el parser de
 * días del matcher.
 */
func openDays(week []business.DayHours, from time.Time, want int) []time.Time {
	var out []time.Time
	for offset := 0; offset < horizonDays && len(out) < want; offset++ {
		day := from.AddDate(0, 0, offset)
		hours, ok := dayHours(week, day.Weekday())
		if !ok || hours.Closed {
			continue
		}
		out = append(out, time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location()))
	}
	return out
}

func dayHours(week []business.DayHours, day time.Weekday) (business.DayHours, bool) {
	for _, d := range week {
		if d.Weekday == day {
			return d, true
		}
	}
	return business.DayHours{}, false
}

// pick resuelve "2" contra una lista de n opciones. Devuelve el índice.
func pick(text string, n int) (int, bool) {
	if n == 0 {
		return 0, false
	}
	digits := strings.TrimSpace(text)
	// Se acepta "2." y "2)" porque es como responde mucha gente.
	digits = strings.TrimRight(digits, ".)-")
	value, err := strconv.Atoi(strings.TrimSpace(digits))
	if err != nil || value < 1 || value > n {
		return 0, false
	}
	return value - 1, true
}

func numbered(labels []string) string {
	var b strings.Builder
	for i, label := range labels {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%d. %s", i+1, label)
	}
	return b.String()
}

// Los vocabularios van sin acentos y en minúsculas, y la entrada se normaliza
// igual: "SÍ" y "si" llegan al mismo sitio.
var (
	cancelWords = map[string]bool{
		"cancelar": true, "cancela": true, "salir": true, "no gracias": true, "olvidalo": true,
	}
	yesWords = map[string]bool{
		"si": true, "sii": true, "claro": true, "confirmo": true, "confirmar": true,
		"dale": true, "ok": true, "va": true, "sale": true, "correcto": true,
		"perfecto": true, "1": true,
	}
	noWords = map[string]bool{
		"no": true, "nel": true, "mejor no": true, "2": true,
	}
)

func isCancel(text string) bool { return cancelWords[normalize(text)] }
func isYes(text string) bool    { return yesWords[normalize(text)] }
func isNo(text string) bool     { return noWords[normalize(text)] }

// normalize baja a minúsculas y quita los acentos que importan en español.
func normalize(text string) string {
	// La ñ también: quien escribe "mañana" y quien escribe "manana" quieren lo
	// mismo, y en WhatsApp llegan las dos formas.
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
		"Á", "a", "É", "e", "Í", "i", "Ó", "o", "Ú", "u", "Ü", "u",
		"ñ", "n", "Ñ", "n",
	)
	return strings.TrimSpace(strings.ToLower(replacer.Replace(text)))
}

var weekdayNames = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
var monthNames = [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

func longDate(t time.Time) string {
	return fmt.Sprintf("%s %d de %s", weekdayNames[int(t.Weekday())], t.Day(), monthNames[int(t.Month())-1])
}

func clock(t time.Time) string {
	return fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute())
}
