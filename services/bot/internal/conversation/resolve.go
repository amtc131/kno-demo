package conversation

import (
	"strconv"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Interpretación de las respuestas del cliente.
 *
 * Todo lo de aquí es puro: recibe el texto y las opciones que se ofrecieron, y
 * devuelve cuál eligió. No consulta nada, no llama a ningún modelo y no tiene
 * estado. Por eso se puede probar frase a frase.
 *
 * La regla que gobierna el archivo entero: **nunca elegir por el cliente cuando
 * hay más de una lectura razonable**. Ante la duda se devuelven los candidatos
 * y quien llama vuelve a preguntar. Reservar el servicio equivocado es peor que
 * preguntar una vez más.
 */

// resolution es lo que se entendió de una respuesta.
type resolution struct {
	// Index es la opción elegida; solo vale si Ok.
	Index int
	Ok    bool

	// Candidates son los índices que encajaban cuando había más de uno. Quien
	// llama vuelve a preguntar mostrando solo esos.
	Candidates []int

	// Approx indica que la elección es la más cercana a lo pedido, no una
	// coincidencia exacta. Se usa para avisar antes de confirmar.
	Approx bool
}

func resolved(i int) resolution      { return resolution{Index: i, Ok: true} }
func ambiguous(c []int) resolution   { return resolution{Candidates: c} }
func approximate(i int) resolution   { return resolution{Index: i, Ok: true, Approx: true} }
func unresolved() resolution         { return resolution{} }
func (r resolution) Ambiguous() bool { return len(r.Candidates) > 1 }

/*
 * Palabras que no distinguen nada.
 *
 * Se descartan antes de comparar para que "el moderno" y "quiero el corte
 * moderno" lleguen al mismo sitio. La lista es cerrada y corta a propósito: no
 * es un stemmer ni pretende serlo.
 */
var fillerWords = map[string]bool{
	"el": true, "la": true, "los": true, "las": true, "un": true, "una": true,
	"de": true, "del": true, "y": true, "o": true, "con": true, "para": true,
	"por": true, "mi": true, "me": true, "quiero": true, "queria": true,
	"ese": true, "esa": true, "este": true, "esta": true, "eso": true,
	"servicio": true, "cita": true, "porfa": true, "favor": true,
	"seria": true, "sera": true, "pues": true, "que": true, "a": true,
	"al": true, "en": true, "es": true, "dame": true, "ponme": true,
}

// tokens parte el texto en palabras normalizadas, quedándose con letras y
// dígitos. "Corte de cabello básico" -> [corte de cabello basico].
func tokens(text string) []string {
	normalized := normalize(text)
	return strings.FieldsFunc(normalized, func(r rune) bool {
		isLetter := (r >= 'a' && r <= 'z') || r == 'n' || r == 'ñ'
		isDigit := r >= '0' && r <= '9'
		return !isLetter && !isDigit
	})
}

// meaningful quita las palabras de relleno. Si no queda nada, la respuesta no
// distingue ninguna opción.
func meaningful(list []string) []string {
	out := make([]string, 0, len(list))
	for _, t := range list {
		if !fillerWords[t] {
			out = append(out, t)
		}
	}
	return out
}

/*
 * Vocabulario de los campos, para poder quitarlo del texto del vecino.
 *
 * Un mensaje como "quiero corte moderno mañana" trae dos campos a la vez. El
 * resolver de servicio exige que **todas** las palabras con contenido estén en
 * el nombre, así que "manana" lo rompería. Antes de resolver cada campo se le
 * quita al texto lo que pertenece a los otros.
 */
var (
	dayVocabulary = map[string]bool{
		"hoy": true, "manana": true, "pasado": true,
		"domingo": true, "lunes": true, "martes": true, "miercoles": true,
		"jueves": true, "viernes": true, "sabado": true,
	}
	timeVocabulary = map[string]bool{
		"las": true, "la": true, "como": true, "sobre": true, "tipo": true,
		"am": true, "pm": true, "hrs": true, "hora": true, "horas": true,
	}
)

func isClockField(field string) bool { return strings.Contains(field, ":") }

func isNumberField(field string) bool {
	_, err := strconv.Atoi(field)
	return err == nil
}

/*
 * serviceText deja solo lo que puede nombrar un servicio.
 *
 * Quita días, horas y las palabras que las anuncian. Un número se quita solo si
 * viene pegado a una de esas marcas ("a las 10", "viernes 4"): así "el de 120"
 * conserva su precio, que es lo que lo identifica.
 */
func serviceText(text string) string {
	fields := strings.Fields(normalize(text))
	kept := make([]string, 0, len(fields))

	for i, f := range fields {
		switch {
		case dayVocabulary[f], timeVocabulary[f], isClockField(f):
			continue
		case isNumberField(f) && i > 0 && (dayVocabulary[fields[i-1]] || timeVocabulary[fields[i-1]]):
			continue
		}
		kept = append(kept, f)
	}
	return strings.Join(kept, " ")
}

/*
 * dayText deja fuera las horas, que son la única fuente de confusión con una
 * fecha: sin esto, "el viernes a las 10:15" leería el 15 como día del mes.
 *
 * Los nombres de día y los números sueltos se conservan: son justamente lo que
 * resolveDay necesita para "viernes 4".
 */
func dayText(text string) string {
	fields := strings.Fields(normalize(text))
	kept := make([]string, 0, len(fields))

	for i, f := range fields {
		switch {
		case isClockField(f):
			continue
		case isNumberField(f) && i > 0 && timeVocabulary[fields[i-1]]:
			continue
		case timeVocabulary[f]:
			continue
		}
		kept = append(kept, f)
	}
	return strings.Join(kept, " ")
}

// --- servicio ---------------------------------------------------------------

/*
 * resolveService interpreta la respuesta al paso de servicio.
 *
 * El orden es de más seguro a menos:
 *
 *  1. El número de la opción. Un número suelto siempre es la opción, nunca un
 *     precio: es lo que el mensaje anterior le pidió al cliente.
 *  2. El nombre exacto, ya normalizado.
 *  3. El nombre del servicio dicho **dentro** de una frase más larga: todas las
 *     palabras distintivas del nombre aparecen en el mensaje. Ver matchByName.
 *  4. Las palabras distintivas al revés: todas las palabras con contenido de la
 *     respuesta tienen que aparecer en el nombre del servicio.
 *  5. El precio, y solo si señala a un único servicio.
 *  6. Una erratas de una sola letra, con la regla conservadora de abajo.
 *
 * Los pasos 3 y 4 son los dos sentidos de la misma pregunta y hacen falta los
 * dos: el 3 reconoce "corte moderno" dentro de "tienes chance para un corte
 * moderno hoy"; el 4 reconoce "el moderno", que nombra el servicio sin decirlo
 * entero. El 3 va antes porque nombrar el servicio completo es más específico
 * que aludir a él con una palabra.
 */
func resolveService(text string, services []business.Service) resolution {
	if len(services) == 0 {
		return unresolved()
	}

	if index, ok := pick(text, len(services)); ok {
		return resolved(index)
	}

	normalized := normalize(text)

	// Nombre exacto.
	for i, svc := range services {
		if normalize(svc.Name) == normalized {
			return resolved(i)
		}
	}

	words := meaningful(tokens(text))
	if len(words) == 0 {
		return unresolved()
	}

	// El nombre del servicio, dicho dentro de una frase más larga.
	if match := matchByName(words, services); match.Ok || match.Ambiguous() {
		return match
	}

	// Palabras distintivas: todas deben estar en el nombre.
	if match := matchByWords(words, services, false); match.Ok || match.Ambiguous() {
		return match
	}

	// Precio: "el de 120". Solo si es inequívoco.
	if match := matchByPrice(words, services); match.Ok || match.Ambiguous() {
		return match
	}

	// Última oportunidad, con tolerancia a una errata. Ver closeEnough.
	return matchByWords(words, services, true)
}

/*
 * matchByName reconoce el nombre de un servicio dicho dentro de una frase.
 *
 * Es el sentido contrario de matchByWords: en vez de exigir que todo el mensaje
 * quepa en el nombre, exige que todo el **nombre** —sus palabras distintivas—
 * esté en el mensaje. Sin esto, "tienes chance para un corte moderno hoy" no
 * resolvía nada, porque "tienes" y "chance" no están en ningún nombre del
 * catálogo, y el cliente recibía un "no entendí cuál" por algo que había dicho
 * perfectamente.
 *
 * No es matching difuso: lo que se busca sale del catálogo del negocio, palabra
 * por palabra, y tienen que estar **todas**. Un mensaje que solo trae una parte
 * del nombre no encaja aquí —lo recoge matchByWords, que sí sabe pedir
 * aclaración—, y una palabra suelta que aparece en varios servicios sigue sin
 * elegir nada.
 *
 * Con nombres que se solapan puede encajar más de uno: "corte y barba" nombra
 * entero el servicio "Corte y barba" y también el servicio "Barba". Ahí sí se
 * elige, y solo ahí: cuando lo que un candidato explica lo explica otro
 * **entero y además algo más**, el corto es una lectura peor del mismo mensaje,
 * no otra lectura. Si dos candidatos explican cosas distintas —el cliente
 * nombró dos servicios—, no se elige: se devuelven los dos.
 */
func matchByName(words []string, services []business.Service) resolution {
	said := make(map[string]bool, len(words))
	for _, w := range words {
		said[w] = true
	}

	type hit struct {
		index int
		name  map[string]bool
	}
	var hits []hit

	for i, svc := range services {
		distinctive := meaningful(tokens(svc.Name))
		/*
		 * Un nombre hecho solo de palabras de relleno ("Servicio") no distingue
		 * nada, y darlo por contenido lo haría encajar con cualquier mensaje,
		 * incluido uno que no habla de servicios.
		 */
		if len(distinctive) == 0 {
			continue
		}

		name := make(map[string]bool, len(distinctive))
		all := true
		for _, t := range distinctive {
			if !said[t] {
				all = false
				break
			}
			name[t] = true
		}
		if all {
			hits = append(hits, hit{index: i, name: name})
		}
	}

	// Se descarta el candidato cuyo nombre está contenido entero en el de otro:
	// ese otro explica lo mismo y más.
	var maximal []int
	for i, h := range hits {
		contained := false
		for j, other := range hits {
			if i != j && strictSubset(h.name, other.name) {
				contained = true
				break
			}
		}
		if !contained {
			maximal = append(maximal, h.index)
		}
	}

	switch len(maximal) {
	case 0:
		return unresolved()
	case 1:
		return resolved(maximal[0])
	default:
		return ambiguous(maximal)
	}
}

// strictSubset dice si a está contenido en b y b tiene algo más. Dos nombres
// con las mismas palabras distintivas no se descartan entre sí: son empate.
func strictSubset(a, b map[string]bool) bool {
	if len(a) >= len(b) {
		return false
	}
	for word := range a {
		if !b[word] {
			return false
		}
	}
	return true
}

/*
 * matchByWords exige que todas las palabras con contenido de la respuesta
 * aparezcan en el nombre del servicio.
 *
 * "corte" encaja con los tres servicios de una barbería, así que devuelve los
 * tres como candidatos en vez de elegir el primero. "corte moderno" encaja con
 * uno solo.
 */
func matchByWords(words []string, services []business.Service, tolerateTypos bool) resolution {
	var hits []int

	for i, svc := range services {
		nameTokens := tokens(svc.Name)
		all := true
		for _, w := range words {
			if !containsWord(nameTokens, w, tolerateTypos) {
				all = false
				break
			}
		}
		if all {
			hits = append(hits, i)
		}
	}

	switch len(hits) {
	case 0:
		return unresolved()
	case 1:
		return resolved(hits[0])
	default:
		return ambiguous(hits)
	}
}

func containsWord(nameTokens []string, word string, tolerateTypos bool) bool {
	for _, t := range nameTokens {
		if t == word {
			return true
		}
		if tolerateTypos && closeEnough(t, word) {
			return true
		}
	}
	return false
}

/*
 * closeEnough es la única tolerancia a erratas, y es deliberadamente pobre.
 *
 * Una sola letra de diferencia y solo en palabras de cinco letras o más:
 * "modrno" llega a "moderno", pero "corte" y "barba" no se confunden entre sí.
 * Un emparejamiento difuso más generoso podría reservar el servicio
 * equivocado, y eso es peor que no entender.
 */
func closeEnough(a, b string) bool {
	if len(a) < 5 || len(b) < 5 {
		return false
	}
	if abs(len(a)-len(b)) > 1 {
		return false
	}
	return editDistance(a, b) <= 1
}

// editDistance es la distancia de Levenshtein clásica, sobre runas.
func editDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	prev := make([]int, len(br)+1)
	curr := make([]int, len(br)+1)

	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		curr[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			curr[j] = min3(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(br)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

/*
 * matchByPrice resuelve "el de 120".
 *
 * Compara contra el precio en pesos enteros, que es como lo dice la gente. Si
 * dos servicios cuestan lo mismo no elige: devuelve los dos.
 */
func matchByPrice(words []string, services []business.Service) resolution {
	for _, w := range words {
		value, err := strconv.Atoi(w)
		if err != nil || value <= 0 {
			continue
		}

		var hits []int
		for i, svc := range services {
			if svc.PriceCents == value*100 {
				hits = append(hits, i)
			}
		}

		switch len(hits) {
		case 0:
			continue
		case 1:
			return resolved(hits[0])
		default:
			return ambiguous(hits)
		}
	}
	return unresolved()
}

// --- día --------------------------------------------------------------------

var weekdayByName = map[string]time.Weekday{
	"domingo": time.Sunday, "lunes": time.Monday, "martes": time.Tuesday,
	"miercoles": time.Wednesday, "jueves": time.Thursday,
	"viernes": time.Friday, "sabado": time.Saturday,
}

/*
 * resolveDay interpreta la respuesta al paso de día.
 *
 * Solo puede devolver días **de los que se ofrecieron**. "mañana" cuando mañana
 * es domingo y el negocio cierra no inventa una fecha: no resuelve, y quien
 * llama vuelve a preguntar. Ese es el límite que hace que Natural Input no
 * pueda proponer una cita imposible.
 *
 * `now` llega ya situado en la zona del negocio.
 */
func resolveDay(text string, days []time.Time, now time.Time) resolution {
	if len(days) == 0 {
		return unresolved()
	}

	if index, ok := pick(text, len(days)); ok {
		return resolved(index)
	}

	normalized := normalize(text)

	// Relativas. "pasado mañana" antes que "mañana": contiene la palabra.
	switch {
	case strings.Contains(normalized, "pasado manana"):
		return dayOn(days, now.AddDate(0, 0, 2))
	case strings.Contains(normalized, "manana"):
		return dayOn(days, now.AddDate(0, 0, 1))
	case strings.Contains(normalized, "hoy"):
		return dayOn(days, now)
	}

	words := meaningful(tokens(text))
	if len(words) == 0 {
		return unresolved()
	}

	// Día con nombre, con o sin número: "viernes", "el viernes", "viernes 4".
	var (
		weekday    time.Weekday
		hasWeekday bool
		dayOfMonth int
	)
	for _, w := range words {
		if d, ok := weekdayByName[w]; ok {
			weekday, hasWeekday = d, true
			continue
		}
		if n, err := strconv.Atoi(w); err == nil && n >= 1 && n <= 31 {
			dayOfMonth = n
		}
	}

	if !hasWeekday && dayOfMonth == 0 {
		return unresolved()
	}

	var hits []int
	for i, d := range days {
		if hasWeekday && d.Weekday() != weekday {
			continue
		}
		if dayOfMonth != 0 && d.Day() != dayOfMonth {
			continue
		}
		hits = append(hits, i)
	}

	switch len(hits) {
	case 0:
		return unresolved()
	case 1:
		return resolved(hits[0])
	default:
		// Un negocio que solo abre los lunes ofrece cinco lunes: "lunes" no
		// basta y hay que preguntar cuál.
		return ambiguous(hits)
	}
}

/*
 * namedDay saca la fecha que nombra el mensaje, sin mirar si el negocio abre.
 *
 * resolveDay solo puede devolver días **ofrecidos**, y eso es lo que impide
 * proponer una cita imposible; el precio es que un día cerrado sale de ahí como
 * "no entendí", que no es verdad. Esta función separa las dos preguntas: qué
 * día quiso decir el cliente, y si ese día sirve.
 *
 * Devuelve también cómo nombrarlo, para poder decírselo con sus palabras.
 */
func namedDay(text string, now time.Time) (time.Time, string, bool) {
	normalized := normalize(text)

	switch {
	case strings.Contains(normalized, "pasado manana"):
		return startOfDay(now.AddDate(0, 0, 2)), "pasado mañana", true
	case strings.Contains(normalized, "manana"):
		return startOfDay(now.AddDate(0, 0, 1)), "mañana", true
	case strings.Contains(normalized, "hoy"):
		return startOfDay(now), "hoy", true
	}

	for _, w := range tokens(text) {
		weekday, ok := weekdayByName[w]
		if !ok {
			continue
		}
		// La fecha exacta da igual para saber si se abre ese día: lo que manda
		// es el día de la semana. Se devuelve la próxima que caiga.
		offset := (int(weekday) - int(now.Weekday()) + 7) % 7
		return startOfDay(now.AddDate(0, 0, offset)), "el " + weekdayNames[int(weekday)], true
	}

	return time.Time{}, "", false
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

/*
 * closedDayLabel dice cómo llamar al día que pidió el cliente cuando el negocio
 * no abre ese día. Vacío si no nombró ninguno, o si sí abre.
 *
 * Es lo que permite contestar "no abrimos el sábado" en vez de "no entendí qué
 * día", que es lo que se respondía a un día perfectamente entendido.
 */
func closedDayLabel(text string, week []business.DayHours, now time.Time) string {
	day, label, ok := namedDay(text, now)
	if !ok {
		return ""
	}

	hours, found := dayHours(week, day.Weekday())
	if !found || hours.Closed {
		return label
	}
	return ""
}

// closedDayFrom busca la explicación en varias fuentes, en orden. El día pudo
// nombrarse en el mensaje anterior, que es lo que Pending conserva.
func closedDayFrom(sources []string, week []business.DayHours, now time.Time) string {
	for _, src := range sources {
		if label := closedDayLabel(dayText(src), week, now); label != "" {
			return label
		}
	}
	return ""
}

// dayOn busca una fecha concreta entre los días ofrecidos. Compara el día
// natural, no el instante.
func dayOn(days []time.Time, target time.Time) resolution {
	for i, d := range days {
		if d.Year() == target.Year() && d.Month() == target.Month() && d.Day() == target.Day() {
			return resolved(i)
		}
	}
	return unresolved()
}

// --- hora -------------------------------------------------------------------

/*
 * nearestTolerance es lo lejos que puede estar un hueco de la hora pedida para
 * seguir considerándose "lo que quería decir".
 *
 * Sin este techo, pedir las 22:00 en un negocio que cierra a las 17:00
 * propondría el último hueco de la tarde, que no es lo que nadie quiso decir.
 */
const nearestTolerance = 90 * time.Minute

/*
 * resolveSlot interpreta la respuesta al paso de hora.
 *
 *  1. El número de la opción.
 *  2. Una hora explícita que coincida exactamente con un hueco ofrecido.
 *  3. Una hora aproximada: el hueco más cercano, si cae dentro de la
 *     tolerancia. Se marca Approx para poder avisar antes de confirmar.
 *
 * Un número suelto sigue siendo la opción, no la hora: "8" con diez huecos en
 * la lista es la octava opción. Para decir una hora hay que escribirla como
 * hora ("8:00") o anunciarla ("a las 8").
 */
func resolveSlot(text string, slots []time.Time) resolution {
	if len(slots) == 0 {
		return unresolved()
	}

	if index, ok := pick(text, len(slots)); ok {
		return resolved(index)
	}

	minutes, ok := parseClock(text)
	if !ok {
		return unresolved()
	}

	best, bestDiff := -1, time.Duration(1<<62)
	for i, slot := range slots {
		slotMinutes := slot.Hour()*60 + slot.Minute()
		diff := time.Duration(abs(slotMinutes-minutes)) * time.Minute
		if diff == 0 {
			return resolved(i)
		}
		if diff < bestDiff {
			best, bestDiff = i, diff
		}
	}

	if best >= 0 && bestDiff <= nearestTolerance {
		return approximate(best)
	}
	return unresolved()
}

/*
 * parseClock saca una hora del día en minutos desde medianoche.
 *
 * Reconoce "8:45", "08:45", "a las 10:15", "a las 10" y "10 am". Un número
 * suelto sin "a las" ni dos puntos NO es una hora: eso lo resuelve pick como
 * número de opción, y cambiarlo rompería la forma en que ya responde la gente.
 */
func parseClock(text string) (int, bool) {
	normalized := normalize(text)
	list := tokens(text)

	// Con dos puntos es inequívocamente una hora.
	for _, raw := range strings.Fields(normalized) {
		clean := strings.Trim(raw, ".,;")
		if !strings.Contains(clean, ":") {
			continue
		}
		parts := strings.SplitN(clean, ":", 2)
		hour, errH := strconv.Atoi(parts[0])
		minute, errM := strconv.Atoi(parts[1])
		if errH != nil || errM != nil {
			continue
		}
		if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
			continue
		}
		return normalizeHour(hour, normalized)*60 + minute, true
	}

	/*
	 * Sin dos puntos, el número tiene que ir **pegado** a la marca horaria.
	 *
	 * Buscar el primer número de la frase se equivocaría en "el viernes 4 a las
	 * 10", donde leería el 4. La marca va delante ("a las 10") o detrás
	 * ("10 am"), y solo ese número cuenta como hora.
	 */
	for i, t := range list {
		hour, err := strconv.Atoi(t)
		if err != nil || hour < 0 || hour > 23 {
			continue
		}

		before, after := "", ""
		if i > 0 {
			before = list[i-1]
		}
		if i+1 < len(list) {
			after = list[i+1]
		}

		anchored := before == "las" || before == "la" ||
			after == "am" || after == "pm" || after == "hrs" ||
			after == "hora" || after == "horas"
		if anchored {
			return normalizeHour(hour, normalized) * 60, true
		}
	}
	return 0, false
}

/*
 * normalizeHour pasa a formato de 24 h cuando la frase lo dice.
 *
 * Sin "am" ni "pm" se deja la hora tal cual: adivinar si "a las 4" es la
 * madrugada o la tarde sería inventar, y el filtro de tolerancia ya descarta lo
 * que quede lejos de cualquier hueco.
 */
func normalizeHour(hour int, normalized string) int {
	switch {
	case strings.Contains(normalized, "pm") && hour < 12:
		return hour + 12
	case strings.Contains(normalized, "am") && hour == 12:
		return 0
	default:
		return hour
	}
}
