import { findService, formatMoney } from '@/domain/business/format'
import type { BusinessConfig, BusinessService } from '@/domain/business/types'

/**
 * "Cerebro" del asistente de la demo.
 *
 * Es deliberadamente simple: reconoce la intención por palabras clave y responde
 * SOLO con datos que el negocio ya declaró en su `BusinessConfig`. Si no reconoce
 * la pregunta, lo dice en lugar de inventar precios, horarios o disponibilidad.
 *
 * Recibe el negocio como parámetro: nunca lee datos de un negocio en concreto, de
 * modo que el mismo asistente sirve a todos sin mezclar información.
 *
 * No hay ninguna API de IA conectada.
 */

export interface AssistantAnswer {
  lines: string[]
  /** Cuando la respuesta lleva a agendar, el chat muestra los horarios. */
  offersSlots?: boolean
}

/** Minúsculas y sin acentos, para comparar sin sorpresas. */
function normalize(text: string): string {
  return text
    .toLowerCase()
    .normalize('NFD')
    // Quita los acentos combinantes que deja NFD: "árbol" -> "arbol".
    .replace(/[\u0300-\u036f]/g, '')
    .trim()
}

const has = (text: string, words: string[]): boolean => words.some((word) => text.includes(word))

/**
 * Detecta a qué servicio del negocio se refiere la pregunta.
 *
 * Compara contra el nombre y el id de cada servicio, así que funciona igual para
 * una barbería que para un salón o un taller, sin listas de palabras por giro.
 * Devuelve null si la pregunta no menciona ninguno.
 */
function detectService(text: string, business: BusinessConfig): BusinessService | null {
  // 1. El nombre completo, tal cual: es la señal más fiable.
  for (const service of business.services) {
    if (text.includes(normalize(service.name))) return service
  }

  /*
   * 2. Por palabras: gana el servicio del que la pregunta menciona más términos,
   * de modo que "corte + barba" gane a "corte" a secas. Los empates se resuelven
   * por el orden del catálogo, que es el que el negocio decidió.
   */
  let best: { service: BusinessService; hits: number } | null = null

  for (const service of business.services) {
    const words = [normalize(service.name), normalize(service.id.replace(/-/g, ' '))]
      .join(' ')
      .split(/\s+/)
      .filter((word) => word.length > 3)

    const hits = new Set(words.filter((word) => text.includes(word))).size
    if (hits > 0 && (!best || hits > best.hits)) best = { service, hits }
  }

  return best?.service ?? null
}

function priceLines(business: BusinessConfig): string[] {
  return [
    'Estos son nuestros servicios y precios:',
    '',
    ...business.services.map(
      (service) => `${service.icon} ${service.name} — ${formatMoney(service.price)} MXN`,
    ),
  ]
}

export function answerQuestion(question: string, business: BusinessConfig): AssistantAnswer {
  const text = normalize(question)
  const fallback = business.assistant.fallback

  if (!text) return { lines: [fallback] }

  const asksPrice = has(text, ['precio', 'cuesta', 'cuanto', 'costo', 'vale', 'tarifa', 'cobran'])
  const asksSchedule = has(text, [
    'hora',
    'horario',
    'abren',
    'cierran',
    'abierto',
    'cerrado',
    'domingo',
    'sabado',
    'atienden',
  ])
  const asksLocation = has(text, ['donde', 'ubicac', 'direccion', 'llegar', 'ubicados', 'quedan'])
  const asksBooking = has(text, [
    'cita',
    'agendar',
    'reservar',
    'apartar',
    'disponib',
    'turno',
    'espacio',
    'lugar',
  ])
  const asksServices = has(text, ['servicio', 'que hacen', 'que ofrecen', 'ofrecen'])

  // Precio de un servicio concreto.
  if (asksPrice) {
    const service = detectService(text, business)
    if (service) {
      const found = findService(business, service.id)
      return {
        lines: [`El ${found.name.toLowerCase()} tiene un costo de ${formatMoney(found.price)} MXN. ✂️`],
      }
    }
    return { lines: priceLines(business) }
  }

  if (asksSchedule) {
    const { open, closed } = business.schedule
    return {
      lines: [
        `Estamos abiertos de ${open.spokenDays ?? open.days} de ${open.spokenHours ?? open.hours}.`,
        `${closed.days} permanecemos cerrados.`,
      ],
    }
  }

  if (asksLocation) {
    // Si el negocio tiene dirección escrita se dice; si no, solo el enlace real.
    return {
      lines: business.location.address
        ? [business.location.address, `📍 ${business.location.mapsUrl}`]
        : ['Puedes ver nuestra ubicación exacta en Google Maps:', `📍 ${business.location.mapsUrl}`],
    }
  }

  if (asksBooking) {
    return {
      lines: ['Claro. Puedo ayudarte a consultar los horarios disponibles.'],
      offersSlots: true,
    }
  }

  if (asksServices) {
    return { lines: priceLines(business) }
  }

  // Un saludo sin pregunta: se ofrece ayuda, no se inventa nada.
  if (has(text, ['hola', 'buenas', 'buenos dias', 'buen dia', 'que tal'])) {
    return {
      lines: [
        '¡Hola! 👋 Puedo ayudarte con precios, horarios, ubicación y disponibilidad de citas.',
      ],
    }
  }

  return { lines: [fallback] }
}
