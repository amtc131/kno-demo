/*
 * Respuestas relativas al momento actual: hoy, mañana, ahora y un día concreto.
 *
 * Todo lo de aquí es puro: recibe el horario, la zona del negocio y un "ahora"
 * explícito, y devuelve texto. Nada llama a time.Now() —eso lo hace el
 * handler— para que la respuesta de un lunes a las 10:00 se pueda comprobar en
 * un test sin esperar al lunes.
 *
 * La zona sale siempre de Business.Timezone. Sin ella no se contesta "¿están
 * abiertos?": la hora del servidor no es la del negocio, y una respuesta
 * equivocada sobre si está abierto es peor que no responder.
 */
package whatsapp

import (
	"fmt"
	"strings"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

const (
	// Cuando no se puede situar el "ahora" del negocio (sin zona, con una zona
	// que el sistema no conoce, o sin reloj) se dice justo eso.
	noTimezoneReply = "No puedo confirmar el horario actual en este momento. " +
		"Puedes consultar nuestro horario general."

	closedTodayReply = "Hoy estamos cerrados."
)

/*
 * timeAnswer contesta lo relativo al tiempo, o devuelve false si el mensaje no
 * era de este tipo y le toca al resto del matcher.
 *
 * El orden dentro de la intención va de lo más explícito a lo más vago: un día
 * nombrado gana a "mañana", y "mañana" gana a "hoy", porque quien escribe
 * "¿abren el sábado?" ya dijo exactamente qué día le interesa.
 */
func timeAnswer(rc ReplyContext, tokens []string) (string, bool) {
	// Un día con nombre no necesita reloj ni zona: es una consulta del horario
	// publicado, así que se contesta aunque falte el timezone.
	if day, ok := parseWeekday(tokens); ok {
		return namedDayAnswer(rc.Hours, day), true
	}

	asksTomorrow := mentionsAny(tokens, tomorrowWords)
	asksToday := mentionsAny(tokens, todayWords)
	asksNow := mentionsAny(tokens, openNowWords)

	if !asksTomorrow && !asksToday && !asksNow {
		return "", false
	}

	local, err := localNow(rc.Now, rc.Business.Timezone)
	if err != nil {
		return noTimezoneReply, true
	}

	switch {
	case asksTomorrow:
		return dayAnswer(rc.Hours, local.AddDate(0, 0, 1).Weekday(), "Mañana", tokens), true
	case asksToday:
		return dayAnswer(rc.Hours, local.Weekday(), "Hoy", tokens), true
	default:
		return openNowAnswer(rc.Hours, local), true
	}
}

/*
 * localNow sitúa el instante recibido en la zona del negocio.
 *
 * Devuelve error en los tres casos en los que no se puede responder con
 * honestidad: sin zona configurada, con una zona que el sistema no reconoce, o
 * sin un "ahora" que situar.
 */
func localNow(now time.Time, timezone string) (time.Time, error) {
	if timezone == "" {
		return time.Time{}, fmt.Errorf("whatsapp: el negocio no tiene zona horaria")
	}
	if now.IsZero() {
		return time.Time{}, fmt.Errorf("whatsapp: no hay reloj para situar la hora")
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("whatsapp: zona horaria desconocida: %w", err)
	}

	return now.In(loc), nil
}

// hoursForDay busca el día dentro del horario recibido. Sin fila para ese día
// no se inventa una: el negocio simplemente no lo tiene publicado.
func hoursForDay(week []business.DayHours, day time.Weekday) (business.DayHours, bool) {
	for _, d := range week {
		if d.Weekday == day {
			return d, true
		}
	}
	return business.DayHours{}, false
}

// isOpenAt aplica la regla del horario: abierto desde la apertura, incluida, y
// hasta el cierre, excluido. A la hora exacta de cierre ya está cerrado.
func isOpenAt(day business.DayHours, minutes int) bool {
	if day.Closed {
		return false
	}
	return minutes >= day.OpensMinutes && minutes < day.ClosesMinutes
}

// minutesOfDay convierte una hora local en minutos desde medianoche, que es
// como se guarda el horario.
func minutesOfDay(t time.Time) int {
	return t.Hour()*60 + t.Minute()
}

/*
 * dayAnswer contesta por un día relativo ("Hoy", "Mañana").
 *
 * Si la pregunta era por una hora concreta —lleva "a qué hora"— se responde
 * solo esa; si no, el rango completo.
 */
func dayAnswer(week []business.DayHours, weekday time.Weekday, label string, tokens []string) string {
	day, ok := hoursForDay(week, weekday)
	if !ok {
		return noHoursReply
	}
	if day.Closed {
		if label == "Hoy" {
			return closedTodayReply
		}
		return fmt.Sprintf("%s estamos cerrados.", label)
	}

	if mentionsAny(tokens, clockWords) {
		if mentionsAny(tokens, closingWords) {
			return fmt.Sprintf("%s cerramos a las %s.", label, FormatClock(day.ClosesMinutes))
		}
		if mentionsAny(tokens, openingWords) {
			return fmt.Sprintf("%s abrimos a las %s.", label, FormatClock(day.OpensMinutes))
		}
	}

	return fmt.Sprintf("%s abrimos de %s a %s.",
		label, FormatClock(day.OpensMinutes), FormatClock(day.ClosesMinutes))
}

// namedDayAnswer contesta por un día con nombre: "El sábado estamos cerrados".
func namedDayAnswer(week []business.DayHours, weekday time.Weekday) string {
	day, ok := hoursForDay(week, weekday)
	if !ok {
		return noHoursReply
	}

	name := lowerWeekdayName(weekday)
	if day.Closed {
		return fmt.Sprintf("El %s estamos cerrados.", name)
	}

	return fmt.Sprintf("El %s abrimos de %s a %s.",
		name, FormatClock(day.OpensMinutes), FormatClock(day.ClosesMinutes))
}

/*
 * openNowAnswer compara la hora local con el horario del día.
 *
 * Los tres casos cerrados se distinguen porque al cliente le sirven cosas
 * distintas: si aún no abren, la hora de apertura; si ya cerraron, a qué hora
 * fue; y si hoy no abren, decirlo sin más.
 */
func openNowAnswer(week []business.DayHours, local time.Time) string {
	day, ok := hoursForDay(week, local.Weekday())
	if !ok {
		return noHoursReply
	}
	if day.Closed {
		return closedTodayReply
	}

	minutes := minutesOfDay(local)
	switch {
	case isOpenAt(day, minutes):
		return fmt.Sprintf("Sí, estamos abiertos ahora 💈 Cerramos a las %s.",
			FormatClock(day.ClosesMinutes))
	case minutes < day.OpensMinutes:
		return fmt.Sprintf("Ahora estamos cerrados. Hoy abrimos a las %s.",
			FormatClock(day.OpensMinutes))
	default:
		return fmt.Sprintf("Ahora estamos cerrados. Hoy cerramos a las %s.",
			FormatClock(day.ClosesMinutes))
	}
}

// parseWeekday reconoce un día nombrado. Las claves van sin acentos porque
// tokenize ya los quita: "miércoles" y "miercoles" llegan igual.
func parseWeekday(tokens []string) (time.Weekday, bool) {
	names := map[string]time.Weekday{
		"domingo":   time.Sunday,
		"lunes":     time.Monday,
		"martes":    time.Tuesday,
		"miercoles": time.Wednesday,
		"jueves":    time.Thursday,
		"viernes":   time.Friday,
		"sabado":    time.Saturday,
	}

	for _, t := range tokens {
		if day, ok := names[t]; ok {
			return day, true
		}
	}
	return time.Sunday, false
}

// lowerWeekdayName reutiliza WeekdayName para no tener dos listas de días.
func lowerWeekdayName(d time.Weekday) string {
	return strings.ToLower(WeekdayName(d))
}

/*
 * Vocabularios de la intención temporal.
 *
 * Igual que los demás: listas cerradas, sin stemming. Se descartan al puntuar
 * servicios (ver meaningful).
 */
var (
	todayWords    = map[string]bool{"hoy": true}
	tomorrowWords = map[string]bool{"manana": true}

	openNowWords = map[string]bool{
		"ahora":    true,
		"ahorita":  true,
		"abierto":  true,
		"abiertos": true,
		"abierta":  true,
		"abiertas": true,
		"siguen":   true,
		"sigues":   true,
		"momento":  true,
	}

	// "a qué hora" convierte la pregunta de rango en pregunta de hora suelta.
	clockWords = map[string]bool{"hora": true, "horas": true}

	openingWords  = map[string]bool{"abren": true, "abre": true, "abrir": true, "abrimos": true}
	closingWords  = map[string]bool{"cierran": true, "cierra": true, "cerrar": true, "cerramos": true}
	weekdayTokens = map[string]bool{
		"domingo": true, "lunes": true, "martes": true, "miercoles": true,
		"jueves": true, "viernes": true, "sabado": true,
	}
)
