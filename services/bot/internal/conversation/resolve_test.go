package conversation

import (
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

// Catálogo real de Yin Barber: los tres comparten la palabra "corte", que es
// justo lo que hace interesante la desambiguación.
func catalogo() []business.Service {
	return []business.Service{
		{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, DurationMinutes: 30},
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, DurationMinutes: 45},
		{ID: "corte-barba", Name: "Barba y corte", PriceCents: 18000, DurationMinutes: 60},
	}
}

// --- servicio ---------------------------------------------------------------

func TestResolveServicePorNumero(t *testing.T) {
	svcs := catalogo()
	for entrada, want := range map[string]int{"1": 0, "2": 1, "3": 2, "2.": 1, " 3 ": 2} {
		res := resolveService(entrada, svcs)
		if !res.Ok || res.Index != want {
			t.Errorf("%q: se esperaba el índice %d, se obtuvo %+v", entrada, want, res)
		}
	}
}

// Un número fuera de rango no elige nada: no se cae en el primero.
func TestResolveServiceNumeroFueraDeRango(t *testing.T) {
	if res := resolveService("9", catalogo()); res.Ok {
		t.Errorf("el 9 no es ninguna opción: %+v", res)
	}
}

func TestResolveServicePorNombre(t *testing.T) {
	cases := map[string]string{
		"Corte moderno":           "corte-moderno",
		"corte moderno":           "corte-moderno",
		"CORTE MODERNO":           "corte-moderno",
		"  corte   moderno  ":     "corte-moderno",
		"Corte de cabello básico": "corte",
		"corte de cabello basico": "corte",
		"Barba y corte":           "corte-barba",
	}

	for entrada, wantID := range cases {
		t.Run(entrada, func(t *testing.T) {
			svcs := catalogo()
			res := resolveService(entrada, svcs)
			if !res.Ok {
				t.Fatalf("debería resolver: %+v", res)
			}
			if got := svcs[res.Index].ID; got != wantID {
				t.Errorf("se esperaba %q, se obtuvo %q", wantID, got)
			}
		})
	}
}

// Una palabra que solo aparece en un servicio basta.
func TestResolveServicePorPalabraDistintiva(t *testing.T) {
	cases := map[string]string{
		"el moderno":              "corte-moderno",
		"moderno":                 "corte-moderno",
		"quiero el corte moderno": "corte-moderno",
		"barba y corte":           "corte-barba",
		"la barba":                "corte-barba",
		"basico":                  "corte",
		"el básico":               "corte",
	}

	for entrada, wantID := range cases {
		t.Run(entrada, func(t *testing.T) {
			svcs := catalogo()
			res := resolveService(entrada, svcs)
			if !res.Ok {
				t.Fatalf("debería resolver: %+v", res)
			}
			if got := svcs[res.Index].ID; got != wantID {
				t.Errorf("se esperaba %q, se obtuvo %q", wantID, got)
			}
		})
	}
}

/*
 * Lo más importante del resolver: no elegir cuando hay varias lecturas.
 *
 * "corte" aparece en los tres servicios. Elegir el primero reservaría el
 * servicio equivocado sin que el cliente se entere.
 */
func TestResolveServiceAmbiguoNoElige(t *testing.T) {
	res := resolveService("corte", catalogo())

	if res.Ok {
		t.Fatalf("no debería elegir con tres candidatos: %+v", res)
	}
	if !res.Ambiguous() {
		t.Fatalf("debería devolver candidatos: %+v", res)
	}
	if len(res.Candidates) != 3 {
		t.Errorf("se esperaban los 3 servicios como candidatos, hay %d", len(res.Candidates))
	}
}

// Y tras estrechar, la misma palabra sí resuelve.
func TestResolveServiceEstrechadoResuelve(t *testing.T) {
	svcs := catalogo()
	res := resolveService("corte", svcs)

	candidatos := make([]business.Service, 0, len(res.Candidates))
	for _, i := range res.Candidates {
		candidatos = append(candidatos, svcs[i])
	}

	if segunda := resolveService("moderno", candidatos); !segunda.Ok ||
		candidatos[segunda.Index].ID != "corte-moderno" {
		t.Errorf("sobre los candidatos debería resolver: %+v", segunda)
	}
	// Y el número también, contra la lista reducida.
	if porNumero := resolveService("2", candidatos); !porNumero.Ok ||
		candidatos[porNumero.Index].ID != "corte-moderno" {
		t.Errorf("el número debe resolverse contra la lista reducida: %+v", porNumero)
	}
}

func TestResolveServicePorPrecio(t *testing.T) {
	svcs := catalogo()
	for _, entrada := range []string{"el de 120", "120", "$120", "el de 120 pesos"} {
		t.Run(entrada, func(t *testing.T) {
			res := resolveService(entrada, svcs)
			if !res.Ok {
				t.Fatalf("debería resolver por precio: %+v", res)
			}
			if got := svcs[res.Index].ID; got != "corte-moderno" {
				t.Errorf("$120 es el corte moderno, se obtuvo %q", got)
			}
		})
	}
}

// Dos servicios al mismo precio no se eligen a ciegas.
func TestResolveServicePrecioAmbiguo(t *testing.T) {
	svcs := []business.Service{
		{ID: "a", Name: "Alfa", PriceCents: 10000},
		{ID: "b", Name: "Beta", PriceCents: 10000},
	}

	res := resolveService("el de 100", svcs)
	if res.Ok {
		t.Fatalf("dos servicios a $100: no debería elegir: %+v", res)
	}
	if !res.Ambiguous() || len(res.Candidates) != 2 {
		t.Errorf("debería devolver los dos candidatos: %+v", res)
	}
}

func TestResolveServiceErrataDeUnaLetra(t *testing.T) {
	svcs := catalogo()

	res := resolveService("modrno", svcs)
	if !res.Ok || svcs[res.Index].ID != "corte-moderno" {
		t.Errorf("una errata de una letra debería resolverse: %+v", res)
	}
}

/*
 * La tolerancia a erratas no puede confundir servicios distintos.
 *
 * "barba" y "barbe" están a una letra, pero también lo estarían palabras que
 * separan servicios de verdad. La regla exige cinco letras y una sola
 * diferencia; nada más generoso.
 */
func TestResolveServiceNoInventaConPalabrasCortas(t *testing.T) {
	svcs := catalogo()

	for _, entrada := range []string{"xyz", "corta", "algo que no existe"} {
		if res := resolveService(entrada, svcs); res.Ok {
			t.Errorf("%q no debería resolver a %q", entrada, svcs[res.Index].Name)
		}
	}
}

func TestResolveServiceSinPalabrasUtiles(t *testing.T) {
	if res := resolveService("el de", catalogo()); res.Ok || res.Ambiguous() {
		t.Errorf("sin palabras con contenido no hay nada que resolver: %+v", res)
	}
}

// --- día --------------------------------------------------------------------

// Días ofrecidos: jueves 3, viernes 4, lunes 7, martes 8, miércoles 9 de
// septiembre de 2026, en la zona del negocio.
func diasOfrecidos(t *testing.T) ([]time.Time, time.Time, *time.Location) {
	t.Helper()
	loc, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatalf("zona horaria: %v", err)
	}

	dia := func(d int) time.Time { return time.Date(2026, 9, d, 0, 0, 0, 0, loc) }
	ahora := time.Date(2026, 9, 3, 10, 0, 0, 0, loc) // jueves 3

	return []time.Time{dia(3), dia(4), dia(7), dia(8), dia(9)}, ahora, loc
}

func TestResolveDayPorNumero(t *testing.T) {
	days, now, _ := diasOfrecidos(t)

	if res := resolveDay("2", days, now); !res.Ok || res.Index != 1 {
		t.Errorf("el 2 es el viernes: %+v", res)
	}
}

func TestResolveDayRelativos(t *testing.T) {
	days, now, _ := diasOfrecidos(t)

	cases := map[string]int{
		"hoy":             0, // jueves 3
		"mañana":          1, // viernes 4
		"manana":          1,
		"para mañana":     1,
		"pasado mañana":   -1, // sábado 5: cerrado, no está en la lista
		"pasado manana":   -1,
		"quiero hoy":      0,
		"mejor hoy porfa": 0,
	}

	for entrada, want := range cases {
		t.Run(entrada, func(t *testing.T) {
			res := resolveDay(entrada, days, now)
			if want < 0 {
				if res.Ok {
					t.Fatalf("%q cae en un día cerrado: no debe resolver, dio %+v", entrada, res)
				}
				return
			}
			if !res.Ok || res.Index != want {
				t.Errorf("%q: se esperaba el índice %d, se obtuvo %+v", entrada, want, res)
			}
		})
	}
}

func TestResolveDayPorNombreDeDia(t *testing.T) {
	days, now, _ := diasOfrecidos(t)

	cases := map[string]int{
		"viernes":            1,
		"el viernes":         1,
		"viernes 4":          1,
		"el viernes 4":       1,
		"martes":             3,
		"miercoles":          4,
		"miércoles":          4,
		"el lunes por favor": 2,
	}

	for entrada, want := range cases {
		t.Run(entrada, func(t *testing.T) {
			if res := resolveDay(entrada, days, now); !res.Ok || res.Index != want {
				t.Errorf("%q: se esperaba %d, se obtuvo %+v", entrada, want, res)
			}
		})
	}
}

// Un día que no está entre los ofrecidos no se inventa.
func TestResolveDayFueraDeLaLista(t *testing.T) {
	days, now, _ := diasOfrecidos(t)

	for _, entrada := range []string{"sabado", "domingo", "viernes 11"} {
		if res := resolveDay(entrada, days, now); res.Ok {
			t.Errorf("%q no está entre los días ofrecidos, no debería resolver: %+v", entrada, res)
		}
	}
}

/*
 * Un negocio que solo abre los lunes ofrece cinco lunes.
 *
 * "lunes" no distingue ninguno, así que hay que preguntar; "lunes 14" sí.
 */
func TestResolveDayVariosMismosDiaEsAmbiguo(t *testing.T) {
	loc, _ := time.LoadLocation("America/Mexico_City")
	dia := func(d int) time.Time { return time.Date(2026, 9, d, 0, 0, 0, 0, loc) }
	days := []time.Time{dia(7), dia(14), dia(21)} // tres lunes
	now := time.Date(2026, 9, 3, 10, 0, 0, 0, loc)

	res := resolveDay("lunes", days, now)
	if res.Ok {
		t.Fatalf("tres lunes: no debería elegir: %+v", res)
	}
	if !res.Ambiguous() || len(res.Candidates) != 3 {
		t.Errorf("debería devolver los tres: %+v", res)
	}

	if concreto := resolveDay("lunes 14", days, now); !concreto.Ok || concreto.Index != 1 {
		t.Errorf("con el número de día sí debería resolver: %+v", concreto)
	}
}

// --- hora -------------------------------------------------------------------

// Huecos de 45 min desde las 08:00: 08:00, 08:45, 09:30, 10:15, 11:00.
func slotsOfrecidos(t *testing.T) []time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatalf("zona horaria: %v", err)
	}

	base := time.Date(2026, 9, 4, 8, 0, 0, 0, loc)
	slots := make([]time.Time, 0, 5)
	for i := 0; i < 5; i++ {
		slots = append(slots, base.Add(time.Duration(i*45)*time.Minute))
	}
	return slots
}

func TestResolveSlotPorNumero(t *testing.T) {
	slots := slotsOfrecidos(t)

	if res := resolveSlot("3", slots); !res.Ok || res.Index != 2 || res.Approx {
		t.Errorf("el 3 es el tercer hueco, exacto: %+v", res)
	}
}

func TestResolveSlotHoraExacta(t *testing.T) {
	slots := slotsOfrecidos(t)

	cases := map[string]int{
		"08:45":        1,
		"8:45":         1,
		"10:15":        3,
		"a las 10:15":  3,
		"a las 8:45":   1,
		"quiero 11:00": 4,
		"a las 11 hrs": 4,
		"a las 8":      0,
		"a las 8 am":   0,
	}

	for entrada, want := range cases {
		t.Run(entrada, func(t *testing.T) {
			res := resolveSlot(entrada, slots)
			if !res.Ok || res.Index != want {
				t.Fatalf("%q: se esperaba %d, se obtuvo %+v", entrada, want, res)
			}
			if res.Approx {
				t.Errorf("%q coincide exactamente con un hueco: no es aproximada", entrada)
			}
		})
	}
}

/*
 * Hora aproximada: se elige el hueco más cercano y se marca como tal.
 *
 * "como a las 10" con huecos a 09:30 y 10:15 debe caer en 10:15, que está a 15
 * minutos, y no en 09:30, que está a 30.
 */
func TestResolveSlotHoraAproximada(t *testing.T) {
	slots := slotsOfrecidos(t)

	cases := map[string]int{
		"como a las 10": 3, // 10:00 -> 10:15
		"a las 10":      3,
		"a las 9":       1, // 09:00 -> 08:45
		"9:00":          1,
		"10:30":         3, // -> 10:15
	}

	for entrada, want := range cases {
		t.Run(entrada, func(t *testing.T) {
			res := resolveSlot(entrada, slots)
			if !res.Ok || res.Index != want {
				t.Fatalf("%q: se esperaba %d, se obtuvo %+v", entrada, want, res)
			}
			if !res.Approx {
				t.Errorf("%q no coincide con ningún hueco: debería marcarse aproximada", entrada)
			}
		})
	}
}

// Una hora lejos de todo no se aproxima: se pregunta.
func TestResolveSlotFueraDeTolerancia(t *testing.T) {
	slots := slotsOfrecidos(t)

	for _, entrada := range []string{"a las 22", "22:00", "a las 16:30"} {
		if res := resolveSlot(entrada, slots); res.Ok {
			t.Errorf("%q está lejos de cualquier hueco, no debería resolver: %+v", entrada, res)
		}
	}
}

/*
 * Un número suelto sigue siendo el número de opción, no una hora.
 *
 * Con cinco huecos, "8" no es ninguna opción y tampoco es "las ocho": para
 * decir una hora hay que escribirla como hora o anunciarla.
 */
func TestResolveSlotNumeroSueltoNoEsHora(t *testing.T) {
	slots := slotsOfrecidos(t)

	if res := resolveSlot("8", slots); res.Ok {
		t.Errorf("con 5 huecos, \"8\" no es una opción ni una hora: %+v", res)
	}
	if res := resolveSlot("1", slots); !res.Ok || res.Index != 0 {
		t.Errorf("\"1\" sigue siendo la primera opción: %+v", res)
	}
}

func TestResolveSlotTextoSinHora(t *testing.T) {
	slots := slotsOfrecidos(t)

	for _, entrada := range []string{"cuando sea", "la que tengas", ""} {
		if res := resolveSlot(entrada, slots); res.Ok {
			t.Errorf("%q no dice ninguna hora: %+v", entrada, res)
		}
	}
}
