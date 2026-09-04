# Bot (WhatsApp + interpretación)

## La IA interpreta, nunca responde

`AI_ENABLED=false` por defecto.

1. El matcher determinístico (`whatsapp/reply.go`, `whatsapp/schedule.go`) es el camino
   rápido y la **única** vía cuando la IA está apagada.
2. El modelo entra solo cuando el matcher no entiende. Devuelve JSON validado contra un
   enum cerrado: `ai.ParseInterpretation` es la frontera de confianza, aunque el proveedor
   tenga esquema estricto.
3. La intención interpretada se mapea a las **mismas** funciones determinísticas.

**Ni un texto del modelo llega al cliente.** Precios, horarios, ubicación y enlace de
reservas salen siempre de PostgreSQL. El prompt no lleva catálogo, precios, horarios ni
URLs.

Proveedor real: Gemini por `net/http` en `internal/ai`; `whatsapp` no lo conoce.
`AI_MAX_REQUESTS_PER_MINUTE` limita las llamadas reales y el fast path no consume cuota.
Un 429/503 se reintenta una vez dentro del mismo presupuesto (`AI_TIMEOUT`), sin gastar
cuota extra.

Probar una frase sin WhatsApp: `go run ./cmd/ai-test "frase"`.

## Añadir un intent

Tocar los tres sitios o no tocar ninguno: la constante y `allowedIntents` en
`ai/interpret.go`, el vocabulario del matcher en `whatsapp/reply.go`, y el corpus de
`whatsapp/corpus_test.go`. Un intent que el matcher no sepa producir por sí solo hace que
el sistema dependa de la IA para algo que debería funcionar con ella apagada.

## Multi-tenant en el bot

El webhook de Meta solo trae `metadata.phone_number_id`; de ahí sale el negocio
(`business.ByPhoneNumberID`) y todo lo que se lea después va acotado por ese `businessId`.
Un número vacío o desconocido no cae en un negocio por defecto: no se responde.

## Booking

El motor vive en `internal/booking` y está **terminado pero no cableado**: `main.go` no lo
instancia y `whatsapp/reply.go` sigue contestando la intención `booking` con el enlace
externo. **No cambiar ese flujo** hasta que exista la conversación de reserva.

Diseño, disponibilidad, protección contra doble reserva y pendientes: `docs/booking.md`.
