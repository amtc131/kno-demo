
-- ---------------------------------------------------------------------------
-- Reservas, ubicación y horario.
--
-- El enlace de reservas y el de Google Maps viven en `businesses` porque hay
-- exactamente uno por negocio. No hay columna de dirección escrita: de Yin
-- Barber solo existe el enlace de Maps verificado, y una dirección inventada
-- sería peor que no tener ninguna.
-- ---------------------------------------------------------------------------
ALTER TABLE businesses ADD COLUMN IF NOT EXISTS booking_url TEXT;
ALTER TABLE businesses ADD COLUMN IF NOT EXISTS maps_url TEXT;

/*
 * business_hours: una fila por día y negocio.
 *
 * day_of_week es 0=domingo … 6=sábado. Esa numeración es la de `time.Weekday`
 * en Go y la de `EXTRACT(DOW)` en PostgreSQL a la vez, así que el día que
 * calcule el servicio y el que guarde la base son el mismo número sin tabla de
 * conversión en medio. El orden de presentación (lunes primero) es una
 * decisión de la consulta, no del almacenamiento.
 *
 * La clave primaria (business_id, day_of_week) impide duplicar un día para el
 * mismo negocio y mantiene la regla de la casa: business_id primero.
 */
CREATE TABLE IF NOT EXISTS business_hours (
    business_id TEXT     NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    day_of_week SMALLINT NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
    opens_at    TIME,
    closes_at   TIME,
    closed      BOOLEAN  NOT NULL DEFAULT FALSE,
    PRIMARY KEY (business_id, day_of_week),
    -- Un día abierto necesita las dos horas y en orden; uno cerrado, ninguna.
    CONSTRAINT business_hours_horas_coherentes CHECK (
        (closed AND opens_at IS NULL AND closes_at IS NULL)
        OR (NOT closed AND opens_at IS NOT NULL AND closes_at IS NOT NULL
            AND opens_at < closes_at)
    )
);

-- Datos reales de Yin Barber. Salón María no tiene enlaces ni horario
-- publicados: se queda sin filas antes que con datos inventados.
UPDATE businesses
   SET booking_url = 'https://efrain02j4.setmore.com/',
       maps_url    = 'https://maps.app.goo.gl/2csDNMS4w5YAgdPQ6'
 WHERE id = 'yin-barber'
   AND (booking_url IS DISTINCT FROM 'https://efrain02j4.setmore.com/'
        OR maps_url IS DISTINCT FROM 'https://maps.app.goo.gl/2csDNMS4w5YAgdPQ6');

INSERT INTO business_hours (business_id, day_of_week, opens_at, closes_at, closed)
VALUES
    ('yin-barber', 0, NULL,    NULL,    TRUE),   -- domingo
    ('yin-barber', 1, '08:00', '17:00', FALSE),  -- lunes
    ('yin-barber', 2, '08:00', '17:00', FALSE),  -- martes
    ('yin-barber', 3, '08:00', '17:00', FALSE),  -- miércoles
    ('yin-barber', 4, '08:00', '17:00', FALSE),  -- jueves
    ('yin-barber', 5, '08:00', '17:00', FALSE),  -- viernes
    ('yin-barber', 6, NULL,    NULL,    TRUE)    -- sábado
ON CONFLICT (business_id, day_of_week) DO NOTHING;
