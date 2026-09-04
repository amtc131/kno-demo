
-- ---------------------------------------------------------------------------
-- Booking V1: citas propias.
--
-- La tabla `appointments` ya existía desde 000001, pero ningún servicio la
-- escribía: solo tenía el esqueleto (starts_at, status) y no bastaba para
-- reservar. Aquí se completa en vez de crear una tabla paralela, que dejaría
-- dos verdades sobre lo mismo.
--
-- Sigue siendo dueña la regla de la casa: business_id primero, PK compuesta
-- (business_id, id) y claves foráneas compuestas. Ninguna consulta de citas
-- puede escribirse sin acotar el negocio.
-- ---------------------------------------------------------------------------

/*
 * Duración del servicio en minutos.
 *
 * `services.duration` es texto de presentación ('30 min', '1 h'): sirve para
 * contestar por WhatsApp, no para calcular huecos. Se añade la duración
 * numérica al lado y el texto se queda como está, porque es lo que ve el
 * cliente.
 *
 * Nullable a propósito, igual que `businesses.timezone` en 000004: mientras un
 * servicio no la tenga, el motor de citas se niega a calcular disponibilidad
 * para él en vez de suponer una duración. Suponer aquí significa dar una hora
 * que el negocio no puede cumplir.
 */
ALTER TABLE services ADD COLUMN IF NOT EXISTS duration_minutes INTEGER;

ALTER TABLE services
    ADD CONSTRAINT services_duration_minutes_check
    CHECK (duration_minutes IS NULL OR duration_minutes > 0);

-- Backfill de lo que se puede leer sin ambigüedad del texto existente. Lo que
-- no encaje se queda en NULL: es la señal de que hay que rellenarlo a mano.
UPDATE services
   SET duration_minutes = CASE
       WHEN duration ~ '^\s*[0-9]+\s*min'
           THEN (regexp_match(duration, '^\s*([0-9]+)\s*min'))[1]::int
       WHEN duration ~ '^\s*[0-9]+\s*h'
           THEN (regexp_match(duration, '^\s*([0-9]+)\s*h'))[1]::int * 60
       ELSE NULL
   END
 WHERE duration_minutes IS NULL;

/*
 * Columnas que faltaban en appointments.
 *
 * customer_name y customer_phone se guardan en la cita, no solo en `customers`:
 * son el nombre y el teléfono con los que se reservó. Si el cliente cambia de
 * número después, la cita pasada debe seguir diciendo con qué número se hizo.
 * La columna customer_id existente se mantiene intacta y nullable, para poder
 * enlazar la cita con la ficha del cliente cuando ese flujo exista.
 */
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS ends_at        TIMESTAMPTZ;
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS customer_name  TEXT NOT NULL DEFAULT '';
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS customer_phone TEXT NOT NULL DEFAULT '';
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS notes          TEXT NOT NULL DEFAULT '';
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS updated_at     TIMESTAMPTZ NOT NULL DEFAULT now();

/*
 * ends_at pasa a obligatorio. La tabla está vacía —nunca hubo código que
 * insertara en ella—, así que no hay nada que rellenar. Si en algún entorno
 * hubiera filas, este ALTER falla y es lo correcto: una cita sin fin no se
 * puede inventar, hay que decidir su duración a mano.
 */
ALTER TABLE appointments ALTER COLUMN ends_at SET NOT NULL;

ALTER TABLE appointments
    ADD CONSTRAINT appointments_rango_valido CHECK (ends_at > starts_at);

-- Estados de Booking V1. Cancelar es cambiar el estado, nunca borrar la fila:
-- el historial del negocio incluye lo que se canceló.
ALTER TABLE appointments
    ADD CONSTRAINT appointments_status_check
    CHECK (status IN ('confirmed', 'cancelled'));

/*
 * Sin doble reserva.
 *
 * La garantía la da la base, no el código. Dos peticiones concurrentes pueden
 * leer la misma disponibilidad y llegar las dos al INSERT; con esta restricción
 * solo una entra y la otra recibe un error de exclusión (SQLSTATE 23P01) que el
 * repositorio traduce a ErrSlotTaken. Comprobar disponibilidad antes de
 * insertar sirve para dar un mensaje legible, no para garantizar nada.
 *
 * El rango es '[)': una cita que termina a las 11:00 y otra que empieza a las
 * 11:00 no se solapan, que es como se encadenan las citas de verdad.
 *
 * El WHERE es lo que hace que cancelar libere el hueco: una cita cancelled
 * queda fuera del índice y deja de estorbar.
 *
 * btree_gist viene incluido en la imagen postgres:16-alpine (módulo contrib);
 * hace falta para poder mezclar la igualdad de business_id con el solape de
 * rangos dentro del mismo índice GiST.
 */
CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE appointments
    ADD CONSTRAINT appointments_sin_solape
    EXCLUDE USING gist (
        business_id WITH =,
        tstzrange(starts_at, ends_at, '[)') WITH &&
    ) WHERE (status = 'confirmed');

/*
 * La consulta de disponibilidad es siempre "las citas activas de este negocio
 * en esta franja". El índice de 000001 (business_id, starts_at) no distingue
 * estado, y la mayoría de las lecturas descartan las canceladas.
 */
CREATE INDEX IF NOT EXISTS appointments_business_status_starts_at_idx
    ON appointments (business_id, status, starts_at);
