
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
