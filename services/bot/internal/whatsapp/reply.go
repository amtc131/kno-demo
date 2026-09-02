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
	"strings"
	"unicode"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

const (
	defaultReply = "Hola 👋 Soy el asistente de KNO. Por ahora estoy en pruebas."
	pongReply    = "pong"

	// Cuando el negocio todavía no tiene catálogo, se prefiere decirlo a
	// improvisar precios que nadie ha publicado.
	noCatalogReply = "Por ahora no tengo el catálogo disponible. " +
		"Puedes escribirnos directamente por WhatsApp."

	catalogHeader = "Estos son nuestros servicios 💈"
	matchesHeader = "Tenemos estas opciones 💈"
)

/*
 * ReplyContext es todo lo que hace falta para contestar.
 *
 * Business viaja aquí porque la respuesta pertenece a un negocio concreto:
 * hoy solo se usa el catálogo, pero el dato va junto para que cuando la
 * respuesta se personalice no haya que volver a tocar la firma ni el handler.
 */
type ReplyContext struct {
	Business business.Business
	Services []business.Service
	Text     string
}

/*
 * Reply decide qué contestar.
 *
 * Orden: "ping" para comprobar el circuito de un vistazo; después catálogo y
 * precios a partir del texto; y si no se reconoce nada, el saludo de siempre.
 * Nunca inventa un servicio: si la pregunta encaja con varios, los muestra
 * todos y deja elegir al cliente.
 */
func Reply(rc ReplyContext) string {
	if strings.EqualFold(strings.TrimSpace(rc.Text), "ping") {
		return pongReply
	}

	tokens := tokenize(rc.Text)
	asksCatalog := mentionsCatalog(tokens)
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

func mentionsCatalog(tokens []string) bool {
	for _, t := range tokens {
		if catalogWords[t] {
			return true
		}
	}
	return false
}

// meaningful deja solo las palabras que pueden identificar un servicio.
func meaningful(tokens []string) []string {
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if catalogWords[t] || stopWords[t] {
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
