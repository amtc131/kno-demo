
-- ---------------------------------------------------------------------------
-- Deduplicación de mensajes de WhatsApp que sobrevive a un reinicio.
--
-- Meta reenvía el webhook si no recibe un 200 a tiempo, así que el mismo wamid
-- puede llegar varias veces. Hasta ahora eso se recordaba en memoria: al
-- reiniciar el bot, un reenvío se atendía como si fuera nuevo y el cliente
-- recibía la misma respuesta dos veces.
--
-- Compatible hacia atrás: es una tabla nueva y nada existente la mira. Un
-- binario anterior al que la usa sigue funcionando —vuelve a deduplicar en
-- memoria— sin tocar el esquema. Esa es la condición para poder hacer rollback
-- del binario sin revertir migraciones, que en este repo no se revierten.
-- ---------------------------------------------------------------------------

/*
 * Excepción consciente a la regla de la casa "business_id primero".
 *
 * Esta tabla no guarda datos de un negocio: guarda qué entregas del transporte
 * ya se atendieron. El wamid de Meta es único globalmente, y la comprobación
 * ocurre ANTES de resolver el negocio —el handler marca el mensaje antes de
 * responder, y el phone_number_id todavía no se ha traducido a un tenant—.
 * Añadir business_id obligaría a invertir ese orden y a perder la garantía de
 * que un reenvío nunca produce una segunda respuesta.
 */
CREATE TABLE IF NOT EXISTS processed_messages (
    -- El wamid tal cual llega en el webhook.
    message_id  TEXT PRIMARY KEY,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Para la limpieza por antigüedad: la tabla solo crece si nadie la poda.
CREATE INDEX IF NOT EXISTS processed_messages_received_at_idx
    ON processed_messages (received_at);
