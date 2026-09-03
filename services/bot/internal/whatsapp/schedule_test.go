package whatsapp

import (
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

const testTimezone = "America/Mexico_City"

/*
 * Fechas concretas para no depender del día en que se ejecute el test ni del
 * horario de verano: se construyen con time.Date en la zona del negocio y se
 * comprueba que el día de la semana es el esperado antes de usarlas.
 */
func localTime(t *testing.T, year int, month time.Month, day, hour, minute int) time.Time {
	t.Helper()

	loc, err := time.LoadLocation(testTimezone)
	if err != nil {
		t.Fatalf("no se pudo cargar %s: %v", testTimezone, err)
	}
	return time.Date(year, month, day, hour, minute, 0, 0, loc)
}

// 2026-09-07 fue lunes; 2026-09-11 viernes; 2026-09-12 sábado; 2026-09-13 domingo.
func mondayAt(t *testing.T, hour, minute int) time.Time {
	t.Helper()
	when := localTime(t, 2026, time.September, 7, hour, minute)
	if when.Weekday() != time.Monday {
		t.Fatalf("la fecha de prueba no cae en lunes: %v", when.Weekday())
	}
	return when
}

func replyAt(text string, now time.Time, timezone string) string {
	return Reply(ReplyContext{
		Business: business.Business{
			ID: "yin-barber", Slug: "yin-barber", Name: "Yin Barber",
			BookingURL: "https://ejemplo.test/reservas",
			MapsURL:    "https://ejemplo.test/mapa",
			Timezone:   timezone,
		},
		Services: yinBarber(),
		Hours:    yinBarberHours(),
		Now:      now,
		Text:     text,
	})
}

// --- Hoy ------------------------------------------------------------------

func TestReplyAbrenHoyEnLunes(t *testing.T) {
	for _, text := range []string{"abren hoy", "¿abren hoy?", "horario de hoy"} {
		t.Run(text, func(t *testing.T) {
			got := replyAt(text, mondayAt(t, 10, 0), testTimezone)

			if got != "Hoy abrimos de 8:00 AM a 5:00 PM." {
				t.Fatalf("Reply(%q) = %q", text, got)
			}
		})
	}
}

func TestReplyAbrenHoyEnSabado(t *testing.T) {
	saturday := localTime(t, 2026, time.September, 12, 10, 0)
	if saturday.Weekday() != time.Saturday {
		t.Fatalf("la fecha de prueba no cae en sábado: %v", saturday.Weekday())
	}

	if got := replyAt("abren hoy", saturday, testTimezone); got != closedTodayReply {
		t.Fatalf("Reply = %q, se esperaba %q", got, closedTodayReply)
	}
}

func TestReplyHoraDeAperturaYCierreDeHoy(t *testing.T) {
	now := mondayAt(t, 10, 0)

	cases := []struct{ text, want string }{
		{"a qué hora abren hoy", "Hoy abrimos a las 8:00 AM."},
		{"a que hora abren hoy", "Hoy abrimos a las 8:00 AM."},
		{"a qué hora cierran hoy", "Hoy cerramos a las 5:00 PM."},
		{"a que hora cierran hoy", "Hoy cerramos a las 5:00 PM."},
	}

	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			if got := replyAt(tc.text, now, testTimezone); got != tc.want {
				t.Fatalf("Reply(%q) = %q, se esperaba %q", tc.text, got, tc.want)
			}
		})
	}
}

// --- Mañana ---------------------------------------------------------------

// Desde el viernes, mañana es sábado: cerrado.
func TestReplyAbrenMananaDesdeViernes(t *testing.T) {
	friday := localTime(t, 2026, time.September, 11, 15, 0)
	if friday.Weekday() != time.Friday {
		t.Fatalf("la fecha de prueba no cae en viernes: %v", friday.Weekday())
	}

	if got := replyAt("abren mañana", friday, testTimezone); got != "Mañana estamos cerrados." {
		t.Fatalf("Reply = %q", got)
	}
}

// Desde el domingo, mañana es lunes: abierto.
func TestReplyAbrenMananaDesdeDomingo(t *testing.T) {
	sunday := localTime(t, 2026, time.September, 13, 12, 0)
	if sunday.Weekday() != time.Sunday {
		t.Fatalf("la fecha de prueba no cae en domingo: %v", sunday.Weekday())
	}

	for _, text := range []string{"abren mañana", "abren manana", "horario de mañana"} {
		t.Run(text, func(t *testing.T) {
			if got := replyAt(text, sunday, testTimezone); got != "Mañana abrimos de 8:00 AM a 5:00 PM." {
				t.Fatalf("Reply(%q) = %q", text, got)
			}
		})
	}
}

func TestReplyHoraDeCierreDeManana(t *testing.T) {
	sunday := localTime(t, 2026, time.September, 13, 12, 0)

	if got := replyAt("a qué hora cierran mañana", sunday, testTimezone); got != "Mañana cerramos a las 5:00 PM." {
		t.Fatalf("Reply = %q", got)
	}
}

// --- Abierto ahora --------------------------------------------------------

func TestReplyAbiertoAhoraDuranteElHorario(t *testing.T) {
	now := mondayAt(t, 10, 0)
	want := "Sí, estamos abiertos ahora 💈 Cerramos a las 5:00 PM."

	for _, text := range []string{
		"están abiertos", "estan abiertos", "están abiertos ahora",
		"abren ahora", "siguen abiertos",
	} {
		t.Run(text, func(t *testing.T) {
			if got := replyAt(text, now, testTimezone); got != want {
				t.Fatalf("Reply(%q) = %q, se esperaba %q", text, got, want)
			}
		})
	}
}

func TestReplyAntesDeAbrir(t *testing.T) {
	got := replyAt("están abiertos", mondayAt(t, 7, 30), testTimezone)

	if got != "Ahora estamos cerrados. Hoy abrimos a las 8:00 AM." {
		t.Fatalf("Reply = %q", got)
	}
}

// A la hora exacta de cierre ya está cerrado: el rango es [apertura, cierre).
func TestReplyALaHoraExactaDeCierreYaEstaCerrado(t *testing.T) {
	got := replyAt("están abiertos", mondayAt(t, 17, 0), testTimezone)

	if got != "Ahora estamos cerrados. Hoy cerramos a las 5:00 PM." {
		t.Fatalf("Reply = %q", got)
	}
}

func TestReplyDespuesDelCierre(t *testing.T) {
	got := replyAt("están abiertos", mondayAt(t, 18, 0), testTimezone)

	if got != "Ahora estamos cerrados. Hoy cerramos a las 5:00 PM." {
		t.Fatalf("Reply = %q", got)
	}
}

func TestReplyUnMinutoAntesDelCierreSigueAbierto(t *testing.T) {
	got := replyAt("están abiertos", mondayAt(t, 16, 59), testTimezone)

	if !strings.HasPrefix(got, "Sí, estamos abiertos ahora") {
		t.Fatalf("Reply = %q", got)
	}
}

func TestReplyAbiertoAhoraEnDiaCerrado(t *testing.T) {
	sunday := localTime(t, 2026, time.September, 13, 12, 0)

	if got := replyAt("están abiertos", sunday, testTimezone); got != closedTodayReply {
		t.Fatalf("Reply = %q, se esperaba %q", got, closedTodayReply)
	}
}

// --- Día con nombre -------------------------------------------------------

func TestReplyDiaConNombre(t *testing.T) {
	now := mondayAt(t, 10, 0)

	cases := []struct{ text, want string }{
		{"abren el sábado", "El sábado estamos cerrados."},
		{"abren sabado", "El sábado estamos cerrados."},
		{"horario del sábado", "El sábado estamos cerrados."},
		{"abren el domingo", "El domingo estamos cerrados."},
		{"abren el lunes", "El lunes abrimos de 8:00 AM a 5:00 PM."},
		{"horario del miércoles", "El miércoles abrimos de 8:00 AM a 5:00 PM."},
		{"horario del miercoles", "El miércoles abrimos de 8:00 AM a 5:00 PM."},
		{"abren el viernes", "El viernes abrimos de 8:00 AM a 5:00 PM."},
	}

	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			if got := replyAt(tc.text, now, testTimezone); got != tc.want {
				t.Fatalf("Reply(%q) = %q, se esperaba %q", tc.text, got, tc.want)
			}
		})
	}
}

// Un día con nombre es horario publicado, no depende del reloj: se contesta
// aunque el negocio no tenga zona horaria configurada.
func TestReplyDiaConNombreSinTimezone(t *testing.T) {
	if got := replyAt("abren el lunes", mondayAt(t, 10, 0), ""); got != "El lunes abrimos de 8:00 AM a 5:00 PM." {
		t.Fatalf("Reply = %q", got)
	}
}

// --- Zona horaria ausente o inválida --------------------------------------

func TestReplySinTimezoneNoAdivinaLaHora(t *testing.T) {
	now := mondayAt(t, 10, 0)

	for _, text := range []string{"abren hoy", "abren mañana", "están abiertos ahora"} {
		t.Run(text, func(t *testing.T) {
			if got := replyAt(text, now, ""); got != noTimezoneReply {
				t.Fatalf("Reply(%q) = %q, se esperaba la respuesta segura", text, got)
			}
		})
	}
}

func TestReplyConTimezoneInvalido(t *testing.T) {
	now := mondayAt(t, 10, 0)

	for _, zona := range []string{"No/Existe", "Marte/Olympus", "GMT+banana"} {
		t.Run(zona, func(t *testing.T) {
			if got := replyAt("están abiertos", now, zona); got != noTimezoneReply {
				t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
			}
		})
	}
}

// Sin reloj tampoco se improvisa: es el caso de un ReplyContext mal construido.
func TestReplySinRelojNoResponde(t *testing.T) {
	got := Reply(ReplyContext{
		Business: business.Business{ID: "yin-barber", Timezone: testTimezone},
		Hours:    yinBarberHours(),
		Text:     "están abiertos",
	})

	if got != noTimezoneReply {
		t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
	}
}

// El horario semanal general sigue contestándose sin zona horaria.
func TestReplyHorarioGeneralNoNecesitaTimezone(t *testing.T) {
	got := replyAt("horario", mondayAt(t, 10, 0), "")

	if !strings.HasPrefix(got, hoursHeader) {
		t.Fatalf("Reply = %q, se esperaba el horario semanal", got)
	}
}

// --- Aislamiento ----------------------------------------------------------

/*
 * La zona y el horario salen del contexto recibido, no de una constante.
 *
 * Un negocio en Madrid con otro horario recibe su respuesta: si Reply llevara
 * America/Mexico_City dentro, este test fallaría.
 */
func TestReplyUsaLaZonaYElHorarioRecibidos(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatalf("no se pudo cargar Europe/Madrid: %v", err)
	}

	// 2026-09-07 a las 20:00 en Madrid es lunes allí y aún no cerraron.
	now := time.Date(2026, time.September, 7, 20, 0, 0, 0, madrid)
	if now.Weekday() != time.Monday {
		t.Fatalf("la fecha de prueba no cae en lunes: %v", now.Weekday())
	}

	got := Reply(ReplyContext{
		Business: business.Business{ID: "otro", Timezone: "Europe/Madrid"},
		Hours: []business.DayHours{
			{Weekday: time.Monday, OpensMinutes: 10 * 60, ClosesMinutes: 21 * 60},
		},
		Now:  now,
		Text: "están abiertos",
	})

	if got != "Sí, estamos abiertos ahora 💈 Cerramos a las 9:00 PM." {
		t.Fatalf("Reply = %q", got)
	}
}

// Sin fila para ese día no se inventa horario.
func TestReplySinFilaParaEseDia(t *testing.T) {
	got := Reply(ReplyContext{
		Business: business.Business{ID: "otro", Timezone: testTimezone},
		Hours: []business.DayHours{
			{Weekday: time.Tuesday, OpensMinutes: 600, ClosesMinutes: 1200},
		},
		Now:  mondayAt(t, 10, 0),
		Text: "abren hoy",
	})

	if got != noHoursReply {
		t.Fatalf("Reply = %q, se esperaba la respuesta segura", got)
	}
}

// --- Helpers puros --------------------------------------------------------

func TestIsOpenAt(t *testing.T) {
	abierto := business.DayHours{Weekday: time.Monday, OpensMinutes: 480, ClosesMinutes: 1020}
	cerrado := business.DayHours{Weekday: time.Sunday, Closed: true}

	cases := []struct {
		name    string
		day     business.DayHours
		minutes int
		want    bool
	}{
		{"justo al abrir", abierto, 480, true},
		{"a media mañana", abierto, 600, true},
		{"un minuto antes de cerrar", abierto, 1019, true},
		{"a la hora exacta de cierre", abierto, 1020, false},
		{"después de cerrar", abierto, 1080, false},
		{"antes de abrir", abierto, 450, false},
		{"día cerrado", cerrado, 600, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isOpenAt(tc.day, tc.minutes); got != tc.want {
				t.Fatalf("isOpenAt(%+v, %d) = %v, se esperaba %v", tc.day, tc.minutes, got, tc.want)
			}
		})
	}
}

func TestHoursForDay(t *testing.T) {
	week := yinBarberHours()

	if day, ok := hoursForDay(week, time.Wednesday); !ok || day.Weekday != time.Wednesday {
		t.Fatalf("no se encontró el miércoles: %+v (ok=%v)", day, ok)
	}
	if _, ok := hoursForDay(nil, time.Monday); ok {
		t.Fatal("un horario vacío no puede devolver un día")
	}
}

func TestParseWeekday(t *testing.T) {
	cases := map[string]time.Weekday{
		"abren el sabado":     time.Saturday,
		"horario del domingo": time.Sunday,
		"abren miercoles":     time.Wednesday,
	}

	for text, want := range cases {
		if got, ok := parseWeekday(tokenize(text)); !ok || got != want {
			t.Errorf("parseWeekday(%q) = %v (ok=%v), se esperaba %v", text, got, ok, want)
		}
	}
	if _, ok := parseWeekday(tokenize("abren hoy")); ok {
		t.Error("\"hoy\" no es un día con nombre")
	}
}

func TestLocalNow(t *testing.T) {
	utc := time.Date(2026, time.September, 7, 15, 0, 0, 0, time.UTC)

	local, err := localNow(utc, testTimezone)
	if err != nil {
		t.Fatalf("localNow devolvió error: %v", err)
	}
	if local.Hour() == utc.Hour() {
		t.Fatalf("la hora no se convirtió a la zona del negocio: %v", local)
	}

	if _, err := localNow(utc, ""); err == nil {
		t.Error("sin zona horaria debe devolver error")
	}
	if _, err := localNow(utc, "No/Existe"); err == nil {
		t.Error("con zona inválida debe devolver error")
	}
	if _, err := localNow(time.Time{}, testTimezone); err == nil {
		t.Error("sin reloj debe devolver error")
	}
}
