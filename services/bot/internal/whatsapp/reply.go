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
	Text     string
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
 *  4. horario     — antes que servicios porque "a qué hora abren" contiene
 *                   palabras que también aparecen en los nombres.
 *  5. servicios   — catálogo, precios y servicio concreto.
 *  6. saludo      — lo que no se reconoce.
 *
 * Nunca inventa: si falta el dato, lo dice; si la pregunta encaja con varios
 * servicios, los muestra todos y deja elegir al cliente.
 */
func Reply(rc ReplyContext) string {
	if strings.EqualFold(strings.TrimSpace(rc.Text), "ping") {
		return pongReply
	}

	tokens := tokenize(rc.Text)

	switch {
	case mentionsAny(tokens, bookingWords):
		if rc.Business.BookingURL == "" {
			return noBookingReply
		}
		return bookingHeader + "\n" + rc.Business.BookingURL

	case mentionsAny(tokens, locationWords):
		if rc.Business.MapsURL == "" {
			return noMapsReply
		}
		return locationHeader + "\n" + rc.Business.MapsURL

	case mentionsAny(tokens, hoursWords):
		return weeklyHours(rc.Hours)
	}

	asksCatalog := mentionsAny(tokens, catalogWords)
	matches := matchServices(rc.Services, tokens)

	// Ni palabras de catálogo ni un servicio reconocible: no es una pregunta
	// que esta versión sepa contestar.
	if !asksCatalog && len(matches) == 0 {
		return defaultReply
	}
	if len(rc.Services) == 0 {
		return noCatalogReply
	}

	switch {
	case len(matches) == 1:
		s := matches[0]
		return fmt.Sprintf("%s cuesta %s y dura %s.", s.Name, FormatPrice(s.PriceCents), s.Duration)
	case len(matches) > 1:
		return serviceList(matchesHeader, matches)
	default:
		return serviceList(catalogHeader, rc.Services)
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
		if stopWords[t] || catalogWords[t] || bookingWords[t] || locationWords[t] || hoursWords[t] {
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
