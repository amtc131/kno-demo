/*
 * Package whatsapp conecta el bot con WhatsApp Cloud API de Meta.
 *
 * Solo HTTP contra la API oficial: nada de automatizar WhatsApp Web ni de
 * intermediarios. El servicio expone el webhook que Meta llama y usa Graph API
 * para responder.
 *
 * Esta primera versión no usa IA: contesta un texto fijo. El proveedor de
 * lenguaje (`internal/ai`) sigue donde estaba y entrará aquí más adelante,
 * sustituyendo `Reply`.
 */
package whatsapp

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

/*
 * Tipos mínimos del payload de Meta.
 *
 * A propósito no se modela el API entero: solo lo que hace falta para responder
 * a un mensaje de texto. Todo lo demás —estados de entrega, imágenes, audio,
 * reacciones, campos que Meta añada mañana— cae en campos que no se leen, y el
 * webhook lo ignora sin fallar.
 */
type webhookPayload struct {
	Object string  `json:"object"`
	Entry  []entry `json:"entry"`
}

type entry struct {
	ID      string   `json:"id"`
	Changes []change `json:"changes"`
}

type change struct {
	Field string      `json:"field"`
	Value changeValue `json:"value"`
}

type changeValue struct {
	Metadata *metadata `json:"metadata"`
	Contacts []contact `json:"contacts"`
	Messages []message `json:"messages"`
	// Statuses existe solo para documentar que se recibe y se ignora.
	Statuses []json.RawMessage `json:"statuses"`
}

type metadata struct {
	PhoneNumberID string `json:"phone_number_id"`
}

/*
 * contact trae el nombre con el que el cliente tiene configurado su WhatsApp.
 *
 * Es dato del propio cliente, no una suposición: sirve para no preguntarle
 * cómo se llama cuando ya lo ha dicho. Meta puede no mandarlo, y entonces se
 * pregunta.
 */
type contact struct {
	WaID    string `json:"wa_id"`
	Profile *struct {
		Name string `json:"name"`
	} `json:"profile"`
}

type message struct {
	ID        string       `json:"id"`
	From      string       `json:"from"`
	Timestamp string       `json:"timestamp"`
	Type      string       `json:"type"`
	Text      *messageText `json:"text"`
}

type messageText struct {
	Body string `json:"body"`
}

// TextMessage es un mensaje de texto ya extraído, con lo justo para responderlo.
type TextMessage struct {
	// ID es el wamid de Meta. Es la clave de deduplicación.
	ID string
	// From es el wa_id de quien escribe: su número en formato internacional.
	From string
	// PhoneNumberID identifica el número del negocio que recibió el mensaje, y
	// es a quien se le pide a Graph API que envíe la respuesta.
	PhoneNumberID string
	Timestamp     time.Time
	Text          string
	// ProfileName es el nombre del perfil de WhatsApp de quien escribe. Vacío
	// si Meta no lo manda.
	ProfileName string
}

/*
 * ParseTextMessages saca los mensajes de texto de un webhook de Meta.
 *
 * Devuelve error solo si el cuerpo no es JSON: un payload bien formado del que
 * no interesa nada —un estado de entrega, una imagen— es una lista vacía, no un
 * fallo. Esa distinción es la que permite responder 400 a lo que está roto y
 * 200 a lo que simplemente todavía no se atiende.
 *
 * Recorrer listas vacías o nil es seguro en Go, y los campos ausentes quedan en
 * su valor cero: no hay forma de que un payload inesperado provoque un panic.
 */
func ParseTextMessages(raw []byte) ([]TextMessage, error) {
	var payload webhookPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	var out []TextMessage
	for _, e := range payload.Entry {
		for _, c := range e.Changes {
			phoneNumberID := ""
			if c.Value.Metadata != nil {
				phoneNumberID = c.Value.Metadata.PhoneNumberID
			}

			// El nombre del perfil viene en contacts, indexado por wa_id.
			names := make(map[string]string, len(c.Value.Contacts))
			for _, ct := range c.Value.Contacts {
				if ct.Profile != nil {
					names[ct.WaID] = strings.TrimSpace(ct.Profile.Name)
				}
			}

			for _, m := range c.Value.Messages {
				// Solo texto. El resto de tipos se ignora en silencio.
				if m.Type != "text" || m.Text == nil {
					continue
				}
				body := strings.TrimSpace(m.Text.Body)
				if m.ID == "" || body == "" {
					continue
				}

				out = append(out, TextMessage{
					ID:            m.ID,
					From:          m.From,
					PhoneNumberID: phoneNumberID,
					Timestamp:     parseTimestamp(m.Timestamp),
					Text:          body,
					ProfileName:   names[m.From],
				})
			}
		}
	}
	return out, nil
}

// parseTimestamp convierte el epoch en segundos que manda Meta. Si viene raro
// se queda a cero: la marca de tiempo no vale para rechazar un mensaje.
func parseTimestamp(raw string) time.Time {
	seconds, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

/*
 * MaskPhone deja solo los últimos cuatro dígitos.
 *
 * Un número de teléfono identifica a una persona: en el log basta con poder
 * distinguir dos conversaciones, no con poder reconstruir el número.
 */
func MaskPhone(phone string) string {
	if len(phone) <= 4 {
		return "****"
	}
	return strings.Repeat("*", len(phone)-4) + phone[len(phone)-4:]
}

/*
 * NormalizeRecipient corrige el destinatario justo antes de enviarle un mensaje.
 *
 * México arrastra un "1" entre el código de país y el número: los webhooks
 * llegan como 521 + 10 dígitos, pero Graph API espera 52 + 10 y rechaza el
 * otro formato con el error 131030. Solo se toca ese caso exacto; cualquier
 * otro número se devuelve tal cual, porque un prefijo parecido sí es
 * significativo en otros países.
 */
func NormalizeRecipient(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) != 13 || !strings.HasPrefix(phone, "521") || !onlyDigits(phone) {
		return phone
	}
	return "52" + phone[3:]
}

func onlyDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}
