# KNO: bot de reservas por WhatsApp con LLM

Plataforma multi-negocio (multi-tenant) para negocios locales. Un bot de WhatsApp entiende
mensajes en lenguaje natural, responde con datos reales del negocio y puede llevar una reserva
completa dentro de la conversación.

Proyecto personal en desarrollo. Incluye el bot, una API, un servicio de imágenes y un frontend.

**Stack:** Go 1.23 · PostgreSQL 16 · OpenAI API · Gemini API · WhatsApp Cloud API · React 18 ·
TypeScript · Docker Compose · GitHub Actions

## La idea central: la IA interpreta, nunca responde

El modelo solo clasifica lo que quiso decir el cliente. Los precios, horarios, ubicación y
disponibilidad salen siempre de PostgreSQL, así que el modelo no puede inventarlos.

```mermaid
flowchart TD
    A[Mensaje de WhatsApp] --> B{¿Lo entiende el matcher<br/>determinístico?}
    B -- Sí --> E[Go responde con<br/>datos de PostgreSQL]
    B -- No --> C[LLM: OpenAI o Gemini<br/>clasifica la intención]
    C --> D{¿JSON válido, intención permitida<br/>y confianza suficiente?}
    D -- Sí --> E
    D -- No --> F[Se responde como si<br/>no hubiera IA]
```

- **Salida estructurada:** cada proveedor recibe un esquema JSON, y Go vuelve a validar la
  respuesta contra una lista cerrada de intenciones.
- **Proveedores intercambiables:** OpenAI y Gemini implementan la misma interfaz y se eligen con
  una variable de entorno. También hay un `mock` sin red ni clave.
- **Tolerancia a fallos:** umbral de confianza, timeout, límite de llamadas por minuto y un solo
  reintento ante 429 o 503. Si el proveedor falla, el bot sigue funcionando.
- **Privacidad:** el prompt no incluye catálogo, precios ni enlaces, y los logs no guardan el
  mensaje del cliente.

## Qué hace el bot

- Responde sobre servicios, precios, horarios y ubicación.
- Reserva por conversación: acepta servicio, día y hora en un mismo mensaje ("quiero corte moderno
  el viernes a las 10:15"), pregunta solo lo que falta y permite corregir antes de confirmar.
- Evita reservas dobles con una restricción de exclusión en PostgreSQL, no solo en el código.
- Verifica la firma HMAC-SHA256 de cada webhook de Meta y descarta los mensajes repetidos.
- Identifica el negocio por el número que recibe el mensaje y limita cada consulta a ese negocio.

La IA, WhatsApp y la reserva por conversación están **apagados por defecto** y se activan por
separado.

## Arquitectura

| Componente | Puerto | Responsabilidad |
| --- | --- | --- |
| `services/bot` | 8082 | Webhook de WhatsApp, interpretación con LLM y reservas |
| `services/api` | 8081 | Negocios, sesión del dueño y administración de la galería |
| `services/image` | 8083 | Recepción, conversión a WebP y miniaturas |
| `packages/events` | — | Contrato de eventos; hoy solo escribe en el log |
| `src/` | 5173 | Frontend: landing, página de cada negocio y panel |
| `infrastructure/postgres/migrations` | — | Migraciones versionadas |

## Cómo correrlo

Requisitos: Docker con Compose, `make`, Node.js 20 y, para usar los comandos de Go, Go 1.23.

```bash
make up          # PostgreSQL, migraciones y los tres servicios
npm install
npm run dev      # http://localhost:5173
```

No hace falta ninguna clave. La demo está en `http://localhost:5173/demo/barberia`.

### Probar la interpretación sin WhatsApp

```bash
cd services/bot
GEMINI_API_KEY=... go run ./cmd/ai-test "quiero quedar fresh, ¿qué manejan?"
AI_INTERPRETER=openai OPENAI_API_KEY=... go run ./cmd/ai-test "arreglarme la barba mañana"
```

### Comparar proveedores

El benchmark clasifica un corpus versionado y mide aciertos, respuestas utilizables, errores y
latencia. Hace llamadas reales, que pueden tener costo.

```bash
GEMINI_API_KEY=... go run ./cmd/ai-test -benchmark
AI_INTERPRETER=openai OPENAI_API_KEY=... go run ./cmd/ai-test -benchmark
```

### Activar WhatsApp

Copia `.env.example` a `.env` y completa los valores. Los pasos en el panel de Meta están en la
[guía técnica](docs/guia-tecnica.md#whatsapp-cloud-api-de-meta).

| Variable | Qué activa |
| --- | --- |
| `WHATSAPP_ENABLED` | Webhook de WhatsApp; exige los tres secretos de Meta |
| `AI_ENABLED` | Interpretación con LLM |
| `AI_INTERPRETER` | `gemini`, `openai` o `mock` |
| `BOOKING_CONVERSATION_ENABLED` | Reserva dentro de la conversación |

## Tests

```bash
npm test         # frontend
make go-test     # los cuatro módulos de Go
make ci          # build del frontend y vet, test y build de Go
```

Los tests de integración usan PostgreSQL real y se activan con `TEST_DATABASE_URL`. GitHub Actions
ejecuta todo, incluidas las migraciones desde cero y la construcción de las imágenes Docker.

## Límites conocidos

- Las conversaciones a medias y el límite de llamadas a la IA viven en memoria, por instancia.
- La carga directa al servicio de imágenes no pide sesión: su puerto no debe exponerse en producción.
- El horario no contempla días festivos ni turnos partidos.
- No hay broker de eventos.
- El formulario de la landing y varias secciones del panel de demostración usan datos locales.

## Documentación

- [Guía técnica](docs/guia-tecnica.md): configuración, autenticación, operación y sistema visual
- [Motor de reservas](docs/booking.md): disponibilidad y protección contra reservas dobles
- [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md)
