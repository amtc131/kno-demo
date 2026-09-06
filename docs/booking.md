# Booking — motor de citas y reserva por WhatsApp

Dos piezas: el motor (`services/bot/internal/booking/`), que almacena citas y
calcula disponibilidad, y la conversación (`services/bot/internal/conversation/`),
que la lleva paso a paso dentro de WhatsApp.

La conversación está detrás de **`BOOKING_CONVERSATION_ENABLED`, apagada por
defecto**. Con el flag apagado —o si al negocio le falta algún dato— la intención
de reservar contesta el enlace externo de siempre.

## Esquema

Migración `000005_appointments_booking.up.sql`. La tabla `appointments` **ya
existía** desde `000001` pero estaba huérfana (ningún servicio la escribía), así
que se completa en vez de crear una tabla paralela.

| Columna | Origen | Nota |
| --- | --- | --- |
| `id`, `business_id`, `customer_id`, `service_id`, `starts_at`, `status`, `created_at` | ya existían en `000001` | PK compuesta `(business_id, id)`, FKs compuestas |
| `ends_at` | nueva, `NOT NULL` | lo calcula el servicio, nunca llega de fuera |
| `customer_name`, `customer_phone` | nuevas | con qué datos se reservó |
| `notes`, `updated_at` | nuevas | |

Restricciones e índices añadidos:

- `appointments_status_check` — `status IN ('confirmed', 'cancelled')`.
- `appointments_rango_valido` — `ends_at > starts_at`.
- `appointments_sin_solape` — restricción de exclusión (ver abajo).
- `appointments_business_status_starts_at_idx` — la consulta de disponibilidad.

También se añade `services.duration_minutes INTEGER` **nullable**.
`services.duration` era texto de presentación (`'30 min'`, `'1 h'`): sirve para
contestar por WhatsApp, no para calcular. La migración rellena lo que puede
parsear del texto existente; lo que no encaje se queda en `NULL` y el motor se
**niega a calcular disponibilidad** para ese servicio (`ErrServiceWithoutDuration`)
en vez de suponer una duración. Es el mismo criterio que `businesses.timezone`
en `000004`.

## Decisiones de diseño

- **`business_id` en todas las operaciones del repositorio**, incluidas las que
  ya reciben un `appointmentID`. Con un id de cita suelto no se llega a la cita
  de otro negocio: `ByID` y `Cancel` devuelven `ErrNotFound`, sin distinguir
  entre "no existe" y "es de otro".
- **Cancelar es cambiar el estado**, nunca borrar. El historial del negocio
  incluye lo que se canceló.
- **`ends_at` se guarda, no se deriva al leer.** Es lo que permite que la
  restricción de exclusión compare rangos en la propia base.
- **El dominio no conoce WhatsApp ni Setmore.** `Appointment` es una cita
  genérica; quien la cree puede ser el bot, el panel o un script.
- **La lógica vive en `booking.Service`**, no en handlers. Cuando exista la
  conversación de reserva, el handler solo traducirá mensajes a estas llamadas.
- **Reutiliza `business.Repository`** para horario, catálogo y zona horaria. Se
  le añadieron dos cosas mínimas: `ByID` (hacía falta la zona horaria partiendo
  de un `businessId`) y `DurationMinutes` en `business.Service`.

## Cómo funciona la disponibilidad

`GetAvailableSlots(ctx, businessID, serviceID, date)`:

1. Resuelve el negocio y carga su zona horaria (`ErrNoTimezone` si no la tiene).
2. Busca el servicio **en el catálogo de ese negocio**. Un servicio ajeno da
   `ErrUnknownService`: el aislamiento sale gratis de leer el catálogo acotado.
3. Lee el horario del día correspondiente **en la zona del negocio**. Día
   cerrado o sin fila publicada → lista vacía y ningún error.
4. Genera huecos desde la apertura, con **paso igual a la duración del
   servicio** (las citas se encadenan; V1 no tiene margen entre citas).
5. Descarta un hueco si:
   - terminaría **después del cierre**;
   - **ya empezó** (solo afecta al día en curso; el reloj se inyecta);
   - **se solapa** con una cita `confirmed`. Una `cancelled` no ocupa nada.

El solape usa rangos semiabiertos `[inicio, fin)` en los tres sitios donde se
decide —Go, el repositorio en memoria y la restricción SQL—: una cita que acaba
a las 11:00 y otra que empieza a las 11:00 **no** se solapan.

Ejemplo: negocio 08:00–17:00, servicio de 45 min, cita 10:30–11:15 → 12 huecos
teóricos (08:00, 08:45 … 16:15), menos los que pisan la cita.

## Cómo se evita el double booking

La garantía es de PostgreSQL, no del código:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE appointments
    ADD CONSTRAINT appointments_sin_solape
    EXCLUDE USING gist (
        business_id WITH =,
        tstzrange(starts_at, ends_at, '[)') WITH &&
    ) WHERE (status = 'confirmed');
```

De dos `INSERT` concurrentes solo uno entra; el otro recibe `SQLSTATE 23P01`,
que `PostgresRepository.Create` traduce a `ErrSlotTaken`. No hace falta
transacción explícita, ni `SELECT … FOR UPDATE`, ni lock de aplicación, ni
infraestructura externa.

El `WHERE status = 'confirmed'` es lo que hace que **cancelar libere el hueco en
el mismo instante**: la cita cancelada sale del índice parcial.

`btree_gist` es un módulo *contrib* incluido en `postgres:16-alpine`; hace falta
para mezclar la igualdad de `business_id` con el solape de rangos en un mismo
índice GiST. No es una dependencia nueva del proyecto.

`Service.CreateAppointment` **también** comprueba el solape antes de insertar,
pero eso es solo para devolver un error legible: comprobar y luego insertar no
garantiza nada bajo concurrencia. `MemoryRepository` imita la misma regla para
que los tests unitarios prueben la regla real y no una versión relajada.

## Validaciones de `CreateAppointment`

`ErrMissingCustomer` (falta nombre o teléfono) · `ErrInvalidStart` (sin hora, o
en el pasado) · `business.ErrNotFound` (negocio inexistente) · `ErrNoTimezone` ·
`ErrUnknownService` (servicio ajeno o inexistente) · `ErrServiceWithoutDuration` ·
`ErrBusinessClosed` (día cerrado) · `ErrOutsideBusinessHours` (antes de abrir o
terminaría después del cierre) · `ErrSlotTaken`.

`ends_at` **nunca** se recibe: se calcula como `starts_at + duration_minutes`.

## Tests

```bash
cd services/bot && go vet ./... && go test ./...
```

Los tests unitarios (`service_test.go`) usan `MemoryRepository` y un reloj fijo:
no necesitan PostgreSQL.

Los de integración (`postgres_test.go`) se saltan solos si no hay
`TEST_DATABASE_URL`, siguiendo la convención de `business/postgres_test.go`:

```bash
make up && make migrate-up
cd services/bot && TEST_DATABASE_URL="postgres://kno:kno@localhost:5432/kno?sslmode=disable" go test ./internal/booking/...
```

Solo ahí se comprueba lo que importa de verdad de la concurrencia:
`TestPostgresConcurrentCreateOnlyOneWins` lanza dos reservas idénticas a la vez
contra la base y verifica que gana exactamente una.

## La conversación de reserva

Máquina de estados en `internal/conversation`, con opciones **numeradas**: el
cliente de WhatsApp solo recibe texto, así que no hay botones ni listas de Meta.

```
servicio → día → hora → [nombre] → confirmación → CreateAppointment
```

- El paso **servicio** se salta si el negocio solo tiene uno reservable, y nunca
  ofrece servicios sin `duration_minutes`.
- Los **días** son los próximos 5 abiertos, enumerados: así no hace falta
  interpretar a qué viernes se refiere el cliente, ni duplicar el parser de días
  del matcher.
- El paso **nombre** se salta si el webhook trae `contacts[0].profile.name`.
- La **confirmación es explícita**: nada se crea sin un sí.
- `cancelar` sale en cualquier paso. Tres respuestas seguidas que no se entienden
  devuelven al cliente al enlace externo.

El estado vive en memoria y por instancia (`MemoryStore`, TTL 15 min), igual que
el deduplicador de mensajes: cubre una conversación real de unos minutos, no un
reinicio. La clave es `(business_id, teléfono)` y nunca el teléfono solo, porque
la misma persona puede estar reservando en dos negocios a la vez.

**Si el hueco se ocupa entre que se ofrece y se confirma**, `CreateAppointment`
devuelve `ErrSlotTaken` desde la restricción de exclusión y la conversación
vuelve a ofrecer las horas que quedan. Es el caso que justifica esa restricción.

La conversación no arranca si al negocio le falta zona horaria, horario publicado
o algún servicio con duración. Misma política que la IA: si el dato no está, se
degrada al camino que ya funciona.

### La IA como última parada, dentro de la conversación

Los resolvers de `resolve.go` leen la **forma** del mensaje —un número, un nombre
del catálogo, un día con nombre, una hora escrita como tal— y con eso cubren la
conversación normal, pero no el lenguaje coloquial: "tienes chance para un corte
moderno hoy" moría en el paso del servicio.

Ahí entra el intérprete, y solo ahí:

- **Cuándo**: en los pasos de servicio, día y hora, cuando el mensaje no rellenó
  ningún campo, no dejó candidatos que aclarar, no era un número suelto, no era
  una corrección y no era un día entendido pero cerrado o sin huecos. El sí/no de
  la confirmación no pasa por ahí. Es un único punto de llamada, así que **como
  mucho una llamada por turno**; y como el enganche de la conversación va antes
  que el matcher, dentro de una reserva esa es la única puerta al modelo.
- **Qué puede devolver**: `conversation.Hints`, dos textos —servicio y día— y
  nada más. La costura (`conversation.Hinter`) se declara del lado del consumidor,
  como `Booker`: `internal/conversation` no importa `internal/ai`. El adaptador
  vive en `whatsapp/hinter.go` y es quien aplica `AI_MIN_CONFIDENCE`, `AI_TIMEOUT`
  y el filtro de intenciones.
- **Cómo se revalida**: las pistas se juntan en un texto y **vuelven a pasar por
  `fill`**, el mismo camino que valida el primer mensaje del cliente: el servicio
  contra `in.Services` del negocio, el día contra los que abre de verdad y la hora
  contra lo que devuelve el motor. Si no sale ningún campo resuelto, se descarta
  todo y el turno termina en el retry de siempre. El texto del modelo no se guarda
  en el estado.

`Hinter` no devuelve error a propósito: un timeout, un 429, una confianza baja o
un JSON inválido son, desde la conversación, "no hay pistas". Una caída del
proveedor no puede romper una reserva en curso. Con `AI_ENABLED=false` el
adaptador es `nil` y la conversación es exactamente la de antes.

## Pendiente para Booking V2

- **Cancelar y reprogramar desde WhatsApp**: el motor ya lo soporta
  (`CancelAppointment`), la conversación todavía no.
- **Recursos múltiples**: hoy la exclusión es por `business_id`, es decir un solo
  empleado. Con varios habría que añadir `resource_id` a la restricción.
- **Descansos, festivos y margen entre citas**: los tres primeros amplían lo que
  lee `business_hours`; el margen es sumar minutos al paso en `GetAvailableSlots`.
- **`service_id` sigue siendo nullable** en la base, con `ON DELETE SET NULL`
  heredado de `000001`. El servicio lo exige, la base no. Hacerlo `NOT NULL`
  obliga a decidir antes qué pasa con las citas de un servicio borrado.
- **Enlazar `customer_id`** con la tabla `customers`, que existe y sigue vacía.
- **Rellenar `duration_minutes`** de los servicios que la migración no pudo
  parsear, y decidir si el texto `duration` pasa a derivarse de los minutos.
- **Zona horaria de `salon-maria`**: sin ella no puede reservar. Hoy solo
  `yin-barber` la tiene.
