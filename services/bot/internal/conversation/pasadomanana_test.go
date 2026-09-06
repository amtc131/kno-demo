package conversation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/amtc131/kno-demo/services/bot/internal/business"
)

/*
 * Diagnóstico de "pasado mañana".
 *
 * En el E2E real la frase respondió "No entendí qué día". Hay tres
 * explicaciones posibles y estos tests las separan:
 *
 *  1. la fecha no estaba entre las ofrecidas por estar el negocio cerrado;
 *  2. el contexto arrastrado (Pending) produjo el comportamiento;
 *  3. un fallo del resolver.
 *
 * El resultado: es (1). El resolver funciona y Pending no interviene.
 */

// El resolver entiende "pasado mañana" cuando ese día está abierto.
func TestPasadoMananaResuelveCuandoElDiaEstaAbierto(t *testing.T) {
	loc := testLocation(t)
	dia := func(d int) time.Time { return time.Date(2026, 9, d, 0, 0, 0, 0, loc) }

	// Jueves 3. Pasado mañana es el sábado 5, y aquí sí se ofrece.
	days := []time.Time{dia(3), dia(4), dia(5), dia(7)}
	now := time.Date(2026, 9, 3, 10, 0, 0, 0, loc)

	for _, entrada := range []string{
		"pasado mañana",
		"pasado manana",
		"quiero un corte moderno para pasado mañana",
	} {
		t.Run(entrada, func(t *testing.T) {
			res := resolveDay(dayText(entrada), days, now)
			if !res.Ok {
				t.Fatalf("debería resolver: %+v", res)
			}
			if got := days[res.Index]; !got.Equal(dia(5)) {
				t.Errorf("pasado mañana del jueves 3 es el sábado 5, se obtuvo %s", got)
			}
		})
	}
}

/*
 * Y no resuelve cuando ese día está cerrado, que es lo que pasó de verdad.
 *
 * El E2E fue el jueves 3 de septiembre de 2026 y Yin Barber cierra sábados y
 * domingos: pasado mañana caía en sábado 5, que nunca estuvo entre los días
 * ofrecidos. Negarse es lo correcto —inventar una fecha cerrada sería peor—,
 * aunque el mensaje "No entendí qué día" no lo explique bien.
 */
func TestPasadoMananaNoResuelveSiElDiaEstaCerrado(t *testing.T) {
	loc := testLocation(t)
	dia := func(d int) time.Time { return time.Date(2026, 9, d, 0, 0, 0, 0, loc) }

	// Los días que de verdad se ofrecieron: sin sábado ni domingo.
	days := []time.Time{dia(3), dia(4), dia(7), dia(8), dia(9)}
	now := time.Date(2026, 9, 3, 10, 0, 0, 0, loc)

	if res := resolveDay(dayText("quiero un corte moderno para pasado mañana"), days, now); res.Ok {
		t.Fatalf("el sábado está cerrado: no debería resolver, dio el día %s", days[res.Index])
	}
}

/*
 * Pending no tiene nada que ver: sin contexto previo el resultado es el mismo.
 *
 * Se descarta la hipótesis 2 comprobando el flujo completo con un negocio que
 * cierra el fin de semana y un reloj puesto en jueves.
 */
func TestPasadoMananaEnElFlujoPideOtraFechaYConservaElServicio(t *testing.T) {
	loc := testLocation(t)
	booker := newFakeBooker(loc)
	svc := NewService(booker, NewMemoryStore(DefaultTTL), nil)
	// Jueves 3 de septiembre de 2026.
	svc.now = func() time.Time { return time.Date(2026, 9, 3, 10, 0, 0, 0, loc) }

	in := baseInput("quiero un corte moderno para pasado mañana")
	in.ProfileName = "Ana"
	in.Services = []business.Service{
		{ID: "corte", Name: "Corte de cabello básico", PriceCents: 10000, DurationMinutes: 30},
		{ID: "corte-moderno", Name: "Corte moderno", PriceCents: 12000, DurationMinutes: 30},
	}

	out, started := svc.Start(context.Background(), in)
	if !started {
		t.Fatal("la conversación debería arrancar")
	}

	// El servicio sí se entendió; lo que falta es la fecha.
	if out.Next != StepDay {
		t.Fatalf("debería quedarse pidiendo la fecha, está en %q", out.Next)
	}
	if !strings.Contains(out.Reply, "viernes 4") {
		t.Fatalf("debería ofrecer los días abiertos: %q", out.Reply)
	}
	if strings.Contains(out.Reply, "sábado") || strings.Contains(out.Reply, "domingo") {
		t.Errorf("no debe ofrecer días cerrados: %q", out.Reply)
	}

	// Y el servicio del primer mensaje se conserva.
	step(t, svc, in, "1")
	if confirm := step(t, svc, in, "1"); !strings.Contains(confirm, "Corte moderno") {
		t.Errorf("el servicio debería conservarse: %q", confirm)
	}
	if len(booker.created) != 0 {
		t.Error("no se crea nada antes de confirmar")
	}
}
