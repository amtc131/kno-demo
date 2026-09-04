/*
 * Respuestas de la versión 1.
 *
 * Deterministas y sin modelo: se reconoce la intención por palabras, no por
 * NLP. Reply no consulta nada —recibe el negocio y su catálogo ya resueltos
 * por business_id— para que el aislamiento entre negocios se decida en una
 * sola capa y aquí no pueda romperse.
 *
 * Cuando entre `internal/ai`, lo que cambia es el cuerpo de Reply; el contexto
 * que recibe ya es el que necesita un modelo.
 */
package whatsapp

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/amtc131/kno-demo/services/bot/internal/ai"
	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

const (
	defaultReply = "Hola 👋 Soy el asistente de KNO. Por ahora estoy en pruebas."
	pongReply    = "pong"

	// Cuando el negocio todavía no tiene el dato, se prefiere decirlo a
	// improvisar un precio, un enlace o una dirección que nadie ha publicado.
	noCatalogReply = "Por ahora no tengo el catálogo disponible. " +
		"Puedes escribirnos directamente por WhatsApp."
	noBookingReply = "Claro 💈 Escríbenos por aquí y te ayudamos a agendar tu cita."
	noMapsReply    = "Por ahora no tengo la ubicación disponible. " +
		"Puedes escribirnos directamente por WhatsApp."
	noHoursReply = "Por ahora no tengo el horario disponible. " +
		"Puedes escribirnos directamente por WhatsApp."

	catalogHeader  = "Estos son nuestros servicios 💈"
	matchesHeader  = "Tenemos estas opciones 💈"
	bookingHeader  = "Claro 💈 Puedes reservar tu cita aquí:"
	locationHeader = "Puedes encontrarnos aquí 📍"
	hoursHeader    = "Nuestro horario 💈"

	closedLabel = "Cerrado"
)

/*
 * ReplyContext es todo lo que hace falta para contestar.
 *
 * Todo llega ya resuelto y acotado por business_id: el negocio, su catálogo y
 * su horario. Reply no consulta nada, así que el aislamiento entre negocios se
 * decide en una sola capa —quien carga estos datos— y aquí no puede romperse.
 */
type ReplyContext struct {
	Business business.Business
	Services []business.Service
	Hours    []business.DayHours

	// Now es el instante desde el que se leen "hoy", "mañana" y "ahora". Lo pone
	// quien llama —en producción, time.Now()— para que la lógica temporal sea
	// comprobable con una fecha fija en los tests.
	Now time.Time

	Text string
}

/*
 * Reply decide qué contestar.
 *
 * La prioridad es fija y está pensada para lo que pide un cliente cuando mezcla
 * temas en una frase:
 *
 *  1. ping        — comprobar el circuito de un vistazo.
 *  2. reserva     — "quiero agendar un corte" es una intención de reservar, no
 *                   una consulta de precio: quien quiere cita quiere el enlace.
 *  3. ubicación   — "cómo llegar" no admite otra lectura.
 *  4. tiempo      — hoy, mañana, ahora o un día con nombre: "a qué hora
 *                   cierran hoy" lleva palabras de horario, pero lo que
 *                   preguntó el cliente es por un día concreto.
 *  5. horario     — la semana completa.
 *  6. servicios   — catálogo, precios y servicio concreto.
 *  7. saludo      — lo que no se reconoce.
 *
 * Nunca inventa: si falta el dato, lo dice; si la pregunta encaja con varios
 * servicios, los muestra todos y deja elegir al cliente.
 */
func Reply(rc ReplyContext) string {
	if answer, _, ok := fastReply(rc); ok {
		return answer
	}
	return defaultReply
}

/*
 * fastReply es el matcher determinístico: el camino rápido y el único que se
 * usa cuando la IA está apagada.
 *
 * Devuelve ok=false solo cuando no reconoce nada. Ese "no lo reconozco" es la
 * única puerta por la que se llama al modelo: todo lo que aquí se entiende se
 * responde sin salir del proceso.
 *
 * Devuelve también con qué intención resolvió, para que quien llama pueda hacer
 * algo distinto con alguna de ellas sin volver a analizar el texto. Hoy solo la
 * usa el handler, y solo para booking. Es aproximada donde el matcher no
 * distingue —una pregunta de horario y una de "abren hoy" caen las dos en
 * IntentHours—; la respuesta, que es lo que ve el cliente, sí es exacta.
 */
func fastReply(rc ReplyContext) (string, ai.Intent, bool) {
	// ping es una comprobación del circuito, no una intención del cliente.
	if strings.EqualFold(strings.TrimSpace(rc.Text), "ping") {
		return pongReply, ai.IntentUnknown, true
	}

	tokens := tokenize(rc.Text)

	switch {
	case wantsBooking(rc, tokens):
		return bookingAnswer(rc.Business), ai.IntentBooking, true
	case mentionsAny(tokens, locationWords):
		return locationAnswer(rc.Business), ai.IntentLocation, true
	}

	// Antes que el horario general: "a qué hora cierran hoy" lleva palabras de
	// ambas intenciones y la del día concreto es la que respondió el cliente.
	if answer, ok := timeAnswer(rc, tokens); ok {
		return answer, ai.IntentHours, true
	}

	if mentionsAny(tokens, hoursWords) {
		return weeklyHours(rc.Hours), ai.IntentHours, true
	}

	answer, ok := servicesAnswer(rc, tokens)
	if !ok {
		return "", ai.IntentUnknown, false
	}
	return answer, ai.IntentServices, true
}

/*
 * ReplyFor responde a partir de una interpretación ya validada.
 *
 * No es un segundo sistema de respuestas: cada intención cae en la misma
 * función determinística que usa el fast path, con los mismos datos reales. El
 * modelo solo eligió por cuál entrar; ni una palabra suya llega al cliente.
 */
func ReplyFor(rc ReplyContext, in ai.Interpretation) (string, bool) {
	switch in.Intent {
	case ai.IntentGreeting:
		return defaultReply, true

	case ai.IntentBooking:
		return bookingAnswer(rc.Business), true

	case ai.IntentLocation:
		return locationAnswer(rc.Business), true

	case ai.IntentServices:
		return catalogAnswer(rc.Services), true

	case ai.IntentPrice:
		// La pista del modelo se resuelve contra el catálogo real; si no encaja
		// con nada, se muestra el catálogo entero en vez de inventar un precio.
		if answer, ok := servicesAnswer(rc, tokenize(in.ServiceHint)); ok {
			return answer, true
		}
		return catalogAnswer(rc.Services), true

	case ai.IntentHours:
		return hoursForHint(rc, in.DayHint), true

	case ai.IntentOpenNow:
		/*
		 * "abiertos ahora" solo si la pregunta es por ahora.
		 *
		 * Cuando el modelo acompaña open_now de un día distinto de hoy
		 * —"mañana a las 4 todavía alcanzo?"— la pregunta ya no es por el
		 * instante actual, y contestarla con el estado de ahora daría una
		 * respuesta sobre el día equivocado. Sin un parser de horas fiable, lo
		 * honesto es dar el horario publicado de ese día.
		 */
		if referencesOtherDay(in.DayHint) {
			return hoursForHint(rc, in.DayHint), true
		}
		if answer, ok := timeAnswer(rc, []string{"ahora"}); ok {
			return answer, true
		}
		return weeklyHours(rc.Hours), true

	default:
		return "", false
	}
}

/*
 * hoursForHint resuelve la pista temporal del modelo.
 *
 * El modelo solo identifica la palabra ("hoy", "sabado"); la fecha la calcula
 * Go con la zona del negocio y su horario real. Una fecha que viniera del
 * modelo no se usaría.
 */
func hoursForHint(rc ReplyContext, hint string) string {
	tokens := tokenize(hint)
	if len(tokens) == 0 {
		return weeklyHours(rc.Hours)
	}

	if answer, ok := timeAnswer(rc, tokens); ok {
		return answer
	}
	return weeklyHours(rc.Hours)
}

/*
 * wantsBooking decide si el mensaje pide una cita.
 *
 * Antes bastaba una palabra de reserva ("cita", "agendar"). Eso dejaba fuera la
 * forma en que la gente pide de verdad —"quiero corte moderno mañana"—, que
 * caía en la rama temporal y recibía el horario del negocio en vez de abrir la
 * conversación de reserva.
 *
 * La regla, en orden:
 *
 *  1. Una palabra de reserva es suficiente, como siempre.
 *  2. Una pregunta explícita por el horario o por el precio **no** es una
 *     reserva, aunque nombre un servicio y un día: "¿abren mañana?" y "cuánto
 *     cuesta el corte el martes" siguen siendo lo que son.
 *  3. Nombrar un servicio real del negocio y situarlo en el tiempo sí lo es.
 *
 * El servicio se reconoce con matchServices, contra el catálogo del negocio que
 * llega en el contexto: no hay ninguna lista de servicios escrita aquí, así que
 * esto vale igual para una barbería que para un salón.
 */
func wantsBooking(rc ReplyContext, tokens []string) bool {
	if mentionsAny(tokens, bookingWords) {
		return true
	}
	if mentionsAny(tokens, hoursWords) || mentionsAny(tokens, catalogWords) {
		return false
	}
	if len(matchServices(rc.Services, tokens)) == 0 {
		return false
	}
	return mentionsWhen(rc.Text, tokens)
}

/*
 * mentionsWhen dice si el mensaje sitúa algo en el tiempo.
 *
 * Son referencias que dan el horario por sabido y hablan de cuándo quiere venir
 * el cliente: un día ("mañana", "el martes", "pasado mañana") o una hora
 * ("10:30", "a las 10"). Por sí solas no significan nada —"¿abren mañana?" es
 * una pregunta de horario—: solo cuentan acompañando al nombre de un servicio.
 */
func mentionsWhen(text string, tokens []string) bool {
	if mentionsAny(tokens, tomorrowWords) || mentionsAny(tokens, todayWords) ||
		mentionsAny(tokens, weekdayTokens) || contains(tokens, "pasado") {
		return true
	}
	if hasClock(text) {
		return true
	}

	// "a las 10": la marca horaria seguida de un número.
	for i, t := range tokens {
		if t != "las" && t != "la" {
			continue
		}
		if i+1 < len(tokens) && isDigits(tokens[i+1]) {
			return true
		}
	}
	return false
}

// hasClock busca un reloj escrito, "8:00" o "10:30". Se mira el texto crudo
// porque tokenize parte por los dos puntos y perdería la forma.
func hasClock(text string) bool {
	runes := []rune(text)
	for i := 1; i+1 < len(runes); i++ {
		if runes[i] == ':' && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]) {
			return true
		}
	}
	return false
}

func isDigits(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func bookingAnswer(biz business.Business) string {
	if biz.BookingURL == "" {
		return noBookingReply
	}
	return bookingHeader + "\n" + biz.BookingURL
}

func locationAnswer(biz business.Business) string {
	if biz.MapsURL == "" {
		return noMapsReply
	}
	return locationHeader + "\n" + biz.MapsURL
}

func catalogAnswer(services []business.Service) string {
	if len(services) == 0 {
		return noCatalogReply
	}
	return serviceList(catalogHeader, services)
}

/*
 * servicesAnswer responde sobre catálogo, precios o un servicio concreto.
 *
 * ok=false cuando el texto no menciona ni palabras de catálogo ni un servicio
 * reconocible: es lo que hace que el fast path se declare incapaz.
 */
func servicesAnswer(rc ReplyContext, tokens []string) (string, bool) {
	asksCatalog := mentionsAny(tokens, catalogWords)
	matches := matchServices(rc.Services, tokens)

	if !asksCatalog && len(matches) == 0 {
		return "", false
	}
	if len(rc.Services) == 0 {
		return noCatalogReply, true
	}

	switch {
	case len(matches) == 1:
		s := matches[0]
		return fmt.Sprintf("%s cuesta %s y dura %s.", s.Name, FormatPrice(s.PriceCents), s.Duration), true
	case len(matches) > 1:
		return serviceList(matchesHeader, matches), true
	default:
		return serviceList(catalogHeader, rc.Services), true
	}
}

/*
 * FormatPrice convierte centavos a pesos.
 *
 * Con enteros a propósito: dividir dinero en coma flotante arrastra errores de
 * redondeo, y aquí el resultado es un precio que lee un cliente.
 */
func FormatPrice(cents int) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}

	pesos, centavos := cents/100, cents%100
	if centavos == 0 {
		return fmt.Sprintf("%s$%d", sign, pesos)
	}
	return fmt.Sprintf("%s$%d.%02d", sign, pesos, centavos)
}

func serviceList(header string, services []business.Service) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n")
	for _, s := range services {
		fmt.Fprintf(&b, "\n• %s — %s — %s", s.Name, FormatPrice(s.PriceCents), s.Duration)
	}
	return b.String()
}

/*
 * matchServices busca los servicios que encajan con el mensaje.
 *
 * Puntúa por palabras compartidas y devuelve todos los que empatan en lo alto:
 * "corte" a secas coincide con varios y no hay forma honesta de adivinar cuál
 * quiso decir el cliente, así que se devuelven los tres.
 */
func matchServices(services []business.Service, tokens []string) []business.Service {
	asked := meaningful(tokens)
	if len(asked) == 0 {
		return nil
	}

	best := 0
	var matches []business.Service

	for _, s := range services {
		score := 0
		for _, word := range meaningful(tokenize(s.Name)) {
			if contains(asked, word) {
				score++
			}
		}
		if score == 0 {
			continue
		}
		if score > best {
			best, matches = score, nil
		}
		if score == best {
			matches = append(matches, s)
		}
	}

	return matches
}

// catalogWords son las que piden catálogo o precio. No sirven para distinguir
// un servicio de otro, así que también se ignoran al puntuar.
var catalogWords = map[string]bool{
	"servicio": true, "servicios": true,
	"precio": true, "precios": true,
	"costo": true, "costos": true,
	"cuesta": true, "cuestan": true,
	"cuanto": true, "cuanta": true, "cuantos": true, "cuantas": true,
	"vale": true, "valen": true,
	"tarifa": true, "tarifas": true,
	"catalogo": true, "carta": true, "lista": true,
}

// stopWords son palabras de relleno: aparecen en las preguntas y en los
// nombres de los servicios, y puntuarlas emparejaría cualquier cosa con todo.
var stopWords = map[string]bool{
	"a": true, "al": true, "con": true, "cual": true, "cuales": true,
	"de": true, "decir": true, "del": true, "el": true, "en": true,
	"es": true, "esta": true, "estan": true, "favor": true, "hay": true,
	"la": true, "las": true, "los": true, "me": true, "mi": true,
	"o": true, "para": true, "por": true, "puedes": true, "que": true,
	"quiero": true, "saber": true, "sobre": true, "son": true, "su": true,
	"tiene": true, "tienen": true, "tu": true, "un": true, "una": true,
	"unas": true, "unos": true, "y": true,
}

func mentionsAny(tokens []string, words map[string]bool) bool {
	for _, t := range tokens {
		if words[t] {
			return true
		}
	}
	return false
}

// meaningful deja solo las palabras que pueden identificar un servicio: fuera
// las de relleno y las de intención, que aparecen en cualquier pregunta.
func meaningful(tokens []string) []string {
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if ignoredForMatching(t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

/*
 * tokenize normaliza y parte el texto en palabras.
 *
 * Minúsculas, sin acentos y sin puntuación: quien escribe "¿Cuánto cuesta?"
 * desde el teléfono y quien escribe "cuanto cuesta" preguntan lo mismo. Los
 * acentos se quitan a mano porque el módulo no tiene dependencias de texto.
 */
func tokenize(text string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteRune(' ')
	}
	return strings.Fields(b.String())
}

/*
 * Vocabularios de intención.
 *
 * Listas cerradas y en singular/plural explícito: sin stemming ni NLP, lo que
 * se reconoce es lo que está escrito aquí. Todas se descartan al puntuar
 * servicios (ver meaningful), porque son palabras de pregunta, no de catálogo.
 */
var bookingWords = map[string]bool{
	"cita": true, "citas": true,
	"agendar": true, "agenda": true, "agendo": true,
	"reservar": true, "reserva": true, "reservo": true,
	"reservacion": true, "reservaciones": true,
	"apartar": true, "aparto": true, "turno": true,
}

var locationWords = map[string]bool{
	"ubicacion": true, "ubicados": true, "ubicado": true,
	"donde": true, "llegar": true, "llego": true,
	"direccion": true, "mapa": true, "maps": true,
	"encontrarlos": true, "encuentran": true,
}

var hoursWords = map[string]bool{
	"horario": true, "horarios": true,
	"hora": true, "horas": true,
	"abren": true, "abre": true, "abierto": true, "abiertos": true,
	"cierran": true, "cierra": true, "cerrado": true, "cerrados": true,
	"atienden": true,
}

/*
 * weeklyHours arma el horario legible.
 *
 * El orden lo pone esta función y no los datos: se muestra de lunes a domingo
 * venga como venga del repositorio, para que la respuesta no dependa de cómo
 * ordenó la consulta.
 */
func weeklyHours(week []business.DayHours) string {
	if len(week) == 0 {
		return noHoursReply
	}

	days := append([]business.DayHours(nil), week...)
	sort.SliceStable(days, func(i, j int) bool {
		return mondayFirst(days[i].Weekday) < mondayFirst(days[j].Weekday)
	})

	var b strings.Builder
	b.WriteString(hoursHeader)
	b.WriteString("\n")
	for _, d := range days {
		if d.Closed {
			fmt.Fprintf(&b, "\n%s: %s", WeekdayName(d.Weekday), closedLabel)
			continue
		}
		fmt.Fprintf(&b, "\n%s: %s – %s",
			WeekdayName(d.Weekday), FormatClock(d.OpensMinutes), FormatClock(d.ClosesMinutes))
	}
	return b.String()
}

// mondayFirst reordena la semana para leerla: domingo (0) pasa al final.
func mondayFirst(d time.Weekday) int {
	return (int(d) + 6) % 7
}

// WeekdayName es el nombre del día en español. Fuera de rango devuelve cadena
// vacía en vez de un día inventado.
func WeekdayName(d time.Weekday) string {
	names := [...]string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}
	if d < time.Sunday || int(d) >= len(names) {
		return ""
	}
	return names[d]
}

/*
 * FormatClock convierte minutos desde medianoche en hora de reloj.
 *
 * Con enteros y en formato de 12 horas, que es como lee la hora un cliente en
 * México. 480 → "8:00 AM", 1020 → "5:00 PM", 720 → "12:00 PM".
 */
func FormatClock(minutes int) string {
	const day = 24 * 60
	minutes = ((minutes % day) + day) % day

	hour, minute := minutes/60, minutes%60
	suffix := "AM"
	if hour >= 12 {
		suffix = "PM"
	}
	if hour %= 12; hour == 0 {
		hour = 12
	}

	return fmt.Sprintf("%d:%02d %s", hour, minute, suffix)
}

// ignoredForMatching junta todo lo que no sirve para identificar un servicio:
// relleno y palabras de intención. Se declara en un solo sitio para que añadir
// un vocabulario nuevo no obligue a acordarse de esta lista.
func ignoredForMatching(token string) bool {
	vocabularies := []map[string]bool{
		stopWords, catalogWords, bookingWords, locationWords, hoursWords,
		todayWords, tomorrowWords, openNowWords, clockWords,
		openingWords, closingWords, weekdayTokens,
	}

	for _, v := range vocabularies {
		if v[token] {
			return true
		}
	}
	return false
}

/*
 * referencesOtherDay dice si la pista temporal apunta a un día que no es hoy.
 *
 * "hoy" y la pista vacía siguen siendo preguntas por el momento actual; mañana
 * o un día con nombre, no. Es la comprobación mínima para no responder sobre
 * el día equivocado, sin meter todavía un parser de horas.
 */
func referencesOtherDay(hint string) bool {
	tokens := tokenize(hint)
	if len(tokens) == 0 || mentionsAny(tokens, todayWords) {
		return false
	}
	if mentionsAny(tokens, tomorrowWords) {
		return true
	}

	_, named := parseWeekday(tokens)
	return named
}
