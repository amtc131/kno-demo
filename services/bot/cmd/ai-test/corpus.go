package main

import "github.com/amtc131/kno-demo/services/bot/internal/ai"

/*
 * Corpus de comparación entre intérpretes.
 *
 * Frases del tipo que escribe un cliente de una barbería en México, con la
 * expectativa escrita al lado. Se versiona porque comparar dos proveedores solo
 * significa algo si los dos ven exactamente lo mismo: cambiar una frase
 * invalida las medidas anteriores.
 *
 * No confundir con el corpus de whatsapp/corpus_test.go, que prueba otra cosa
 * —qué camino toma cada frase, matcher o IA— y no llama a ningún modelo.
 *
 * Lo que se evalúa aquí es solo lo que esta utilidad puede saber sin catálogo
 * ni negocio: la intención y si el modelo aportó pistas. El texto de una pista
 * no se juzga, porque quien decide si "corte moderno" existe es fill contra el
 * catálogo del tenant, y aquí no hay tenant.
 */

/*
 * hintExpectation es lo que se espera de una pista.
 *
 * Tres estados y no un booleano: hay frases donde exigir la pista sería
 * arbitrario —"me das una arreglada" nombra algo que puede o no interpretarse
 * como servicio— y penalizar cualquiera de las dos lecturas mediría el gusto de
 * quien escribió el corpus, no la calidad del proveedor.
 */
type hintExpectation int

const (
	// hintAny: las dos respuestas son defendibles y no puntúa.
	hintAny hintExpectation = iota
	// hintYes: la frase nombra algo, y no verlo es un fallo.
	hintYes
	// hintNo: no hay nada que nombrar, e inventarlo es un fallo.
	hintNo
)

func (h hintExpectation) String() string {
	switch h {
	case hintYes:
		return "yes"
	case hintNo:
		return "no"
	default:
		return "any"
	}
}

// cumple dice si la presencia observada satisface la expectativa.
func (h hintExpectation) cumple(present bool) bool {
	switch h {
	case hintYes:
		return present
	case hintNo:
		return !present
	default:
		return true
	}
}

/*
 * benchCase es una frase con lo que se espera de ella.
 *
 * alsoOK son lecturas alternativas igual de defendibles. Existe porque el
 * lenguaje real es ambiguo: "se puede pasar al rato" es pedir cita y es
 * preguntar si están abiertos, y un corpus que solo admita una de las dos
 * mediría ruido. Una frase con alternativas puntúa igual con cualquiera de
 * ellas; las que no las llevan son las que sí tienen una única lectura.
 */
type benchCase struct {
	text   string
	intent ai.Intent
	alsoOK []ai.Intent

	service hintExpectation
	day     hintExpectation
}

// aceptaIntent dice si la intención recibida es una de las defendibles.
func (c benchCase) aceptaIntent(got ai.Intent) bool {
	if got == c.intent {
		return true
	}
	for _, alt := range c.alsoOK {
		if got == alt {
			return true
		}
	}
	return false
}

/*
 * corpus son los casos, en orden fijo.
 *
 * El orden importa: dos ejecuciones distintas tienen que poder compararse línea
 * a línea.
 */
func corpus() []benchCase {
	return []benchCase{
		// --- booking explícito ---------------------------------------------
		{text: "Quiero agendar una cita", intent: ai.IntentBooking, service: hintNo, day: hintNo},
		{text: "Quiero reservar para mañana", intent: ai.IntentBooking, service: hintNo, day: hintYes},
		{text: "Me puedes apartar un lugar el lunes", intent: ai.IntentBooking, service: hintNo, day: hintYes},
		{text: "Quiero cita para corte moderno", intent: ai.IntentBooking, service: hintYes, day: hintNo},
		{text: "Se puede agendar hoy?", intent: ai.IntentBooking, service: hintNo, day: hintYes},

		// --- booking coloquial ---------------------------------------------
		{text: "Hazme un huequito para barba y corte el lunes",
			intent: ai.IntentBooking, service: hintYes, day: hintYes},
		{text: "Tienes chance para un corte moderno hoy",
			intent: ai.IntentBooking, service: hintYes, day: hintYes},
		{text: "Quiero arreglarme la barba mañana",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentServices},
			service: hintYes, day: hintYes},
		{text: "Me das una arreglada mañana",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentServices},
			service: hintAny, day: hintYes},
		{text: "Hazme lo de siempre",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentUnknown},
			service: hintNo, day: hintNo},
		{text: "Me haces un espacio para el jueves",
			intent: ai.IntentBooking, service: hintNo, day: hintYes},
		{text: "Se puede pasar al rato?",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentOpenNow},
			service: hintNo, day: hintAny},

		// --- services -------------------------------------------------------
		{text: "Quiero algo para la barba",
			intent: ai.IntentServices, alsoOK: []ai.Intent{ai.IntentBooking},
			service: hintYes, day: hintNo},
		{text: "Qué servicios manejan", intent: ai.IntentServices, service: hintNo, day: hintNo},
		{text: "Qué me recomiendas para el pelo",
			intent: ai.IntentServices, service: hintAny, day: hintNo},
		{text: "Hacen tintes?", intent: ai.IntentServices, service: hintYes, day: hintNo},
		{text: "Tienen corte y barba?", intent: ai.IntentServices, service: hintYes, day: hintNo},

		// --- price ----------------------------------------------------------
		{text: "Cuánto cuesta el corte", intent: ai.IntentPrice, service: hintYes, day: hintNo},
		{text: "Cuánto sale la barba", intent: ai.IntentPrice, service: hintYes, day: hintNo},
		{text: "Qué precio tienen los cortes", intent: ai.IntentPrice, service: hintYes, day: hintNo},
		{text: "Cuánto me sale corte y barba juntos", intent: ai.IntentPrice, service: hintYes, day: hintNo},
		{text: "Está caro el tinte?", intent: ai.IntentPrice, service: hintYes, day: hintNo},

		// --- hours ----------------------------------------------------------
		{text: "A qué hora abren", intent: ai.IntentHours, service: hintNo, day: hintAny},
		{text: "Qué días trabajan", intent: ai.IntentHours, service: hintNo, day: hintNo},
		{text: "Abren el domingo?", intent: ai.IntentHours, service: hintNo, day: hintYes},
		{text: "A qué hora cierran hoy", intent: ai.IntentHours, service: hintNo, day: hintYes},
		{text: "Cuál es su horario", intent: ai.IntentHours, service: hintNo, day: hintNo},

		// --- location -------------------------------------------------------
		{text: "Dónde están ubicados", intent: ai.IntentLocation, service: hintNo, day: hintNo},
		{text: "Me pasas la dirección", intent: ai.IntentLocation, service: hintNo, day: hintNo},
		{text: "Cómo llego a la barbería", intent: ai.IntentLocation, service: hintNo, day: hintNo},
		{text: "Están por el centro?", intent: ai.IntentLocation, service: hintNo, day: hintNo},

		// --- open_now -------------------------------------------------------
		{text: "Están abiertos ahorita?", intent: ai.IntentOpenNow, service: hintNo, day: hintAny},
		{text: "Siguen abiertos?", intent: ai.IntentOpenNow, service: hintNo, day: hintAny},
		{text: "Ya cerraron?", intent: ai.IntentOpenNow,
			alsoOK: []ai.Intent{ai.IntentHours}, service: hintNo, day: hintAny},
		{text: "Hay alguien en la barbería?",
			intent: ai.IntentOpenNow, alsoOK: []ai.Intent{ai.IntentUnknown},
			service: hintNo, day: hintAny},

		// --- servicio y día en la misma frase -------------------------------
		{text: "Quiero corte moderno el viernes",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentServices},
			service: hintYes, day: hintYes},
		{text: "Barba mañana temprano",
			intent: ai.IntentBooking, alsoOK: []ai.Intent{ai.IntentServices},
			service: hintYes, day: hintYes},

		// --- ambiguas -------------------------------------------------------
		{text: "Mañana salgo como a las 4, todavía alcanzo?",
			intent: ai.IntentHours, alsoOK: []ai.Intent{ai.IntentOpenNow},
			service: hintNo, day: hintYes},
		{text: "Ando peludo",
			intent: ai.IntentServices, alsoOK: []ai.Intent{ai.IntentUnknown, ai.IntentBooking},
			service: hintAny, day: hintNo},
		{text: "Y para el fin?",
			intent:  ai.IntentHours,
			alsoOK:  []ai.Intent{ai.IntentUnknown, ai.IntentBooking, ai.IntentOpenNow},
			service: hintNo, day: hintAny},

		// --- greeting -------------------------------------------------------
		{text: "Hola buenas tardes", intent: ai.IntentGreeting, service: hintNo, day: hintNo},
		{text: "Qué onda, buen día", intent: ai.IntentGreeting, service: hintNo, day: hintNo},

		// --- unknown --------------------------------------------------------
		{text: "Gracias, muy amable", intent: ai.IntentUnknown, service: hintNo, day: hintNo},
		{text: "Vendes tacos?", intent: ai.IntentUnknown, service: hintNo, day: hintNo},
		{text: "jajaja está bien", intent: ai.IntentUnknown, service: hintNo, day: hintNo},
		{text: "Me llamo Ana", intent: ai.IntentUnknown, service: hintNo, day: hintNo},
	}
}

/*
 * corpusIntents son las intenciones que el corpus puede esperar.
 *
 * Es la lista de ai.Intent menos ninguna: si un día se añade una intención al
 * enum y el corpus no la cubre, el test que compara las dos listas lo dice.
 */
func corpusIntents() []ai.Intent {
	return []ai.Intent{
		ai.IntentUnknown, ai.IntentGreeting, ai.IntentServices, ai.IntentPrice,
		ai.IntentBooking, ai.IntentLocation, ai.IntentHours, ai.IntentOpenNow,
	}
}
