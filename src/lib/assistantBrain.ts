import {
  assistantFallback,
  barber,
  formatMoney,
  services,
  type BarberService,
} from '@/data/barberDemoData'

/**
 * "Cerebro" del asistente de la demo.
 *
 * Es deliberadamente simple: reconoce la intención por palabras clave y responde
 * SOLO con datos que el negocio ya declaró en `barberDemoData.ts`. Si no reconoce
 * la pregunta, lo dice en lugar de inventar precios, horarios o disponibilidad.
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

/** Detecta a qué servicio se refiere la pregunta. Devuelve null si no menciona ninguno. */
function detectService(text: string): BarberService | null {
  const find = (id: string) => services.find((service) => service.id === id) ?? null

  // Lo más específico primero: "corte + barba" contiene "corte" y "barba".
  if (has(text, ['corte + barba', 'corte y barba', 'corte con barba', 'corte mas barba', 'corte+barba'])) {
    return find('corte-barba')
  }
  if (has(text, ['infantil', 'nino', 'ninos', 'nene', 'chamaco'])) return find('infantil')
  if (has(text, ['barba'])) return find('barba')
  if (has(text, ['corte', 'pelo', 'cabello'])) return find('corte')
  return null
}

function priceLines(): string[] {
  return [
    'Estos son nuestros servicios y precios:',
    '',
    ...services.map(
      (service) => `${service.icon} ${service.name} — ${formatMoney(service.price)} MXN`,
    ),
  ]
}

export function answerQuestion(question: string): AssistantAnswer {
  const text = normalize(question)

  if (!text) return { lines: [assistantFallback] }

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
    const service = detectService(text)
    if (service) {
      return {
        lines: [`El ${service.name.toLowerCase()} tiene un costo de ${formatMoney(service.price)} MXN. ✂️`],
      }
    }
    return { lines: priceLines() }
  }

  if (asksSchedule) {
    return {
      lines: [
        `Estamos abiertos de ${barber.schedule.weekdays.spokenDays} de ${barber.schedule.weekdays.spokenHours}.`,
        `Los ${barber.schedule.sunday.days.toLowerCase()}s permanecemos cerrados.`,
      ],
    }
  }

  if (asksLocation) {
    return {
      lines: [
        `Estamos ubicados en el ${barber.location.area.toLowerCase()}.`,
        `📍 ${barber.location.address}`,
      ],
    }
  }

  if (asksBooking) {
    return {
      lines: ['Claro. Puedo ayudarte a consultar los horarios disponibles.'],
      offersSlots: true,
    }
  }

  if (asksServices) {
    return { lines: priceLines() }
  }

  // Un saludo sin pregunta: se ofrece ayuda, no se inventa nada.
  if (has(text, ['hola', 'buenas', 'buenos dias', 'buen dia', 'que tal'])) {
    return {
      lines: [
        '¡Hola! 👋 Puedo ayudarte con precios, horarios, ubicación y disponibilidad de citas.',
      ],
    }
  }

  return { lines: [assistantFallback] }
}
