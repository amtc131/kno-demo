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

Proveedores reales: **Gemini y OpenAI**, los dos por `net/http` en `internal/ai` y sin
SDK; `whatsapp` no conoce ninguno. Se elige con `AI_INTERPRETER=gemini|openai|mock`, y
cada uno lee su credencial y su modelo: `GEMINI_API_KEY`/`AI_MODEL` frente a
`OPENAI_API_KEY`/`OPENAI_MODEL` (por defecto `gpt-5-nano`). La elección ocurre solo en
`newInterpreter` (`main.go`): añadir un tercero es un caso más ahí y un archivo en
`internal/ai`, nada más.

Los dos comparten lo que no puede divergir: `SystemPrompt`, el enum del esquema —que sale
de `allowedIntents`—, `ParseInterpretation` como frontera de confianza, y los decoradores.
`AI_MAX_REQUESTS_PER_MINUTE` limita las llamadas reales y el fast path no consume cuota.
Un 429/503 se reintenta una vez dentro del mismo presupuesto (`AI_TIMEOUT`), sin gastar
cuota extra.

Probar una frase sin WhatsApp: `go run ./cmd/ai-test "frase"`.

Dentro de una conversación de reserva viva hay una segunda entrada al modelo, con
las mismas reglas: `conversation.Hinter`, implementado por `whatsapp/hinter.go`.
Solo entra cuando los resolvers deterministas no sacaron nada, solo devuelve
`ServiceHint` y `DayHint`, y esas pistas se revalidan con `fill` contra el
catálogo y el horario del negocio. Detalle en `docs/booking.md`.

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
