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
