-- Esquema inicial de KNO.
--
-- Regla única: toda tabla de datos operativos lleva business_id y se indexa por
-- él primero. El aislamiento multi-tenant se sostiene en que ninguna consulta
-- pueda escribirse sin acotar el negocio.

CREATE TABLE IF NOT EXISTS businesses (
    id         TEXT PRIMARY KEY,
    slug       TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    legal_name TEXT NOT NULL,
    category   TEXT NOT NULL,
    phone      TEXT,
    whatsapp   TEXT,
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS services (
    id          TEXT NOT NULL,
    business_id TEXT NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
    duration    TEXT NOT NULL,
    PRIMARY KEY (business_id, id)
);

CREATE TABLE IF NOT EXISTS customers (
    id          TEXT NOT NULL,
    business_id TEXT NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    phone       TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, id)
);

CREATE TABLE IF NOT EXISTS appointments (
    id          TEXT NOT NULL,
    business_id TEXT NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    customer_id TEXT,
    service_id  TEXT,
    starts_at   TIMESTAMPTZ NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, id),
    FOREIGN KEY (business_id, customer_id) REFERENCES customers (business_id, id) ON DELETE SET NULL,
    FOREIGN KEY (business_id, service_id) REFERENCES services (business_id, id) ON DELETE SET NULL
);

/*
 * Metadata técnica de las imágenes procesadas. Es dueña de dimensiones, pesos y
 * URLs: lo que el servicio de imágenes sabe del archivo.
 *
 * A propósito NO lleva título, texto alternativo, portada ni posición en la
 * galería. Eso es contenido editorial del negocio y pertenecerá a otra tabla:
 * mezclarlo aquí ataría el ciclo de vida del archivo al de su presentación.
 */
CREATE TABLE IF NOT EXISTS images (
    business_id         TEXT NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    image_id            TEXT NOT NULL,
    /*
     * Rutas relativas dentro del almacenamiento, p. ej.
     * "yin-barber/abc123/image.webp". La URL pública se compone al responder,
     * con el dominio que toque en cada entorno: así pasar de localhost a
     * producción no obliga a reescribir ninguna fila.
     */
    image_path          TEXT NOT NULL DEFAULT '',
    thumbnail_path      TEXT NOT NULL DEFAULT '',
    /* Heredadas: se siguen escribiendo, pero ya nadie las lee. */
    image_url           TEXT NOT NULL,
    thumbnail_url       TEXT NOT NULL,
    width               INTEGER NOT NULL CHECK (width > 0),
    height              INTEGER NOT NULL CHECK (height > 0),
    original_size_bytes BIGINT NOT NULL CHECK (original_size_bytes > 0),
    output_size_bytes   BIGINT NOT NULL CHECK (output_size_bytes > 0),
    thumbnail_size_bytes BIGINT NOT NULL CHECK (thumbnail_size_bytes > 0),
    content_type        TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, image_id)
);

-- Único listado que existe: las imágenes de un negocio, las más nuevas primero.
CREATE INDEX IF NOT EXISTS images_business_created_at_idx
    ON images (business_id, created_at DESC);

/*
 * Para volúmenes creados antes de que existieran las columnas de ruta. Es
 * idempotente y no destructivo: añade lo que falte y rellena las filas viejas a
 * partir del diseño fijo del almacenamiento.
 */
ALTER TABLE images ADD COLUMN IF NOT EXISTS image_path TEXT NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN IF NOT EXISTS thumbnail_path TEXT NOT NULL DEFAULT '';

UPDATE images
   SET image_path     = business_id || '/' || image_id || '/image.webp',
       thumbnail_path = business_id || '/' || image_id || '/thumbnail.webp'
 WHERE image_path = '' OR thumbnail_path = '';

/*
 * Galería del negocio: qué imágenes quiere enseñar y cómo.
 *
 * Es la capa editorial sobre `images`. La clave foránea compuesta
 * (business_id, image_id) es lo que impide que un negocio publique la imagen de
 * otro: no existe combinación válida que cruce inquilinos.
 */
CREATE TABLE IF NOT EXISTS gallery_items (
    business_id     TEXT NOT NULL,
    gallery_item_id TEXT NOT NULL,
    image_id        TEXT NOT NULL,
    title           TEXT NOT NULL,
    alt_text        TEXT NOT NULL DEFAULT '',
    position        INTEGER NOT NULL DEFAULT 0,
    published       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, gallery_item_id),
    FOREIGN KEY (business_id, image_id)
        REFERENCES images (business_id, image_id) ON DELETE CASCADE
);

-- La consulta pública: lo publicado de un negocio, en su orden.
CREATE INDEX IF NOT EXISTS gallery_items_business_published_position_idx
    ON gallery_items (business_id, published, position);

/*
 * Usuarios que administran negocios.
 *
 * El email se guarda ya normalizado (minúsculas, sin espacios) y además hay un
 * índice único sobre lower(email): la normalización es del código, la garantía
 * es de la base.
 */
CREATE TABLE IF NOT EXISTS users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_idx ON users (lower(email));

/*
 * Qué negocios administra cada usuario.
 *
 * Hoy solo existe el rol `owner`. El CHECK documenta los roles válidos y evita
 * erratas; añadir `staff` más adelante es un ALTER, no un rediseño.
 */
CREATE TABLE IF NOT EXISTS business_memberships (
    business_id TEXT NOT NULL REFERENCES businesses (id) ON DELETE CASCADE,
    user_id     TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, user_id),
    CONSTRAINT business_memberships_role_check CHECK (role IN ('owner'))
);

-- "¿Qué negocios administra este usuario?" es la consulta de /api/v1/me.
CREATE INDEX IF NOT EXISTS business_memberships_user_idx
    ON business_memberships (user_id);

/*
 * Sesiones activas.
 *
 * `id` es el SHA-256 del token que viaja en la cookie, nunca el token en sí:
 * quien lea esta tabla no puede suplantar a nadie.
 */
CREATE TABLE IF NOT EXISTS sessions (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    /*
     * Token CSRF de esta sesión. Va en una cookie legible por JavaScript y el
     * cliente lo repite en la cabecera X-CSRF-Token; aquí se guarda el valor
     * bueno. Al estar atado a la sesión, no basta con que un atacante consiga
     * fijar una cookie en el dominio: tendría que adivinar este valor.
     */
    csrf_token TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

-- Para volúmenes creados antes de que existiera la columna. No destructivo.
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS csrf_token TEXT NOT NULL DEFAULT '';

-- Cerrar todas las sesiones de un usuario, y limpiar las caducadas.
CREATE INDEX IF NOT EXISTS sessions_user_idx ON sessions (user_id);
CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions (expires_at);

-- Las consultas del panel siempre son "lo de este negocio, por fecha".
CREATE INDEX IF NOT EXISTS appointments_business_starts_at_idx
    ON appointments (business_id, starts_at);

CREATE INDEX IF NOT EXISTS customers_business_name_idx
    ON customers (business_id, name);

-- Los mismos negocios que sirve hoy el frontend, para que ambos lados hablen
-- del mismo tenant.
INSERT INTO businesses (id, slug, name, legal_name, category, phone, whatsapp)
VALUES
    ('yin-barber', 'yin-barber', 'Yin Barber', 'Yin Barber Barbería y Peluquería',
     'Barbería y peluquería', '5215541755928', '5215541755928'),
    ('salon-maria', 'salon-maria', 'Salón María', 'Salón María — Estética y Belleza',
     'Salón de belleza', '5215500000000', '5215500000000')
ON CONFLICT (id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- WhatsApp multi-tenant.
--
-- El webhook de Meta solo trae metadata.phone_number_id: de ahí tiene que
-- salir el negocio, y de ahí en adelante todo se lee acotado por business_id.
--
-- Nullable porque no todo negocio tiene WhatsApp. UNIQUE porque un número no
-- puede pertenecer a dos negocios; en PostgreSQL un índice único deja pasar
-- varios NULL, que es justo lo que hace falta aquí.
-- ---------------------------------------------------------------------------
ALTER TABLE businesses ADD COLUMN IF NOT EXISTS whatsapp_phone_number_id TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS businesses_whatsapp_phone_number_id_idx
    ON businesses (whatsapp_phone_number_id);

-- El número piloto es hoy el de prueba de Meta, no el número público de Yin
-- Barber: por eso la asociación es un dato explícito y no se deduce de
-- businesses.whatsapp.
UPDATE businesses
   SET whatsapp_phone_number_id = '1356378820884738'
 WHERE id = 'yin-barber'
   AND whatsapp_phone_number_id IS DISTINCT FROM '1356378820884738';

-- Servicios reales de Yin Barber. Sin descripción: esa columna todavía no
-- existe y no se inventa aquí.
INSERT INTO services (business_id, id, name, price_cents, duration)
VALUES
    ('yin-barber', 'corte',         'Corte de cabello básico',   10000, '30 min'),
    ('yin-barber', 'corte-moderno', 'Corte moderno',             12000, '45 min'),
    ('yin-barber', 'corte-barba',   'Servicio de barba y corte', 18000, '1 h')
ON CONFLICT (business_id, id) DO NOTHING;
