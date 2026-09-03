
-- ---------------------------------------------------------------------------
-- Zona horaria del negocio.
--
-- Un horario publicado ("de 8 a 5") solo se puede comparar con "ahora" si se
-- sabe en qué zona vive el negocio. Nullable: mientras un negocio no la tenga,
-- el bot contesta su horario semanal pero no responde preguntas relativas al
-- momento actual, en vez de suponer la hora del servidor.
--
-- Se guarda el nombre IANA (America/Mexico_City), no un desplazamiento fijo:
-- el desplazamiento cambia con el horario de verano y el nombre no.
-- ---------------------------------------------------------------------------
ALTER TABLE businesses ADD COLUMN IF NOT EXISTS timezone TEXT;

UPDATE businesses
   SET timezone = 'America/Mexico_City'
 WHERE id = 'yin-barber'
   AND timezone IS DISTINCT FROM 'America/Mexico_City';
