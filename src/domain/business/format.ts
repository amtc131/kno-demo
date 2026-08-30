import type { BusinessConfig, BusinessService } from '@/domain/business/types'

/** Formato de dinero. Es común a todos los negocios (mercado mexicano). */
export const formatMoney = (amount: number): string => `$${amount.toLocaleString('es-MX')}`

/** Convierte "16:00" en "4:00 PM" para las listas que se leen de corrido. */
export function to12h(time: string): string {
  const [rawHour, minute] = time.split(':')
  const hour = Number(rawHour)
  const suffix = hour >= 12 ? 'PM' : 'AM'
  const display = hour % 12 === 0 ? 12 : hour % 12
  return `${display}:${minute} ${suffix}`
}

const MINUTE = 60_000
const DAY = 24 * 60 * MINUTE

/** "Hace unos minutos", "Hace 2 días"… para las tarjetas de la página pública. */
export function relativeTime(timestamp: number): string {
  const diff = Date.now() - timestamp
  if (diff < 5 * MINUTE) return 'Hace unos minutos'
  if (diff < 60 * MINUTE) return `Hace ${Math.round(diff / MINUTE)} minutos`
  if (diff < DAY) return `Hace ${Math.round(diff / (60 * MINUTE))} horas`
  const days = Math.round(diff / DAY)
  return days === 1 ? 'Ayer' : `Hace ${days} días`
}

/**
 * Busca un servicio dentro del catálogo de UN negocio. Nunca mira los servicios
 * de otro: el `businessId` de la configuración delimita la búsqueda.
 */
export function findService(business: BusinessConfig, serviceId: string): BusinessService {
  return business.services.find((service) => service.id === serviceId) ?? business.services[0]
}

/** Enlace de WhatsApp (wa.me) del negocio, con mensaje precargado. */
export function businessWhatsAppLink(business: BusinessConfig, message?: string): string {
  const text = message ?? business.whatsappMessage
  return `https://wa.me/${business.whatsapp}?text=${encodeURIComponent(text)}`
}
