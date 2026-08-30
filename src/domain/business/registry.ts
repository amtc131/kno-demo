import { salonMaria } from '@/data/businesses/salon-maria'
import { yinBarber } from '@/data/businesses/yin-barber'
import type { BusinessConfig, BusinessId } from '@/domain/business/types'

/**
 * Negocios que administra KNO.
 *
 * Hoy es una lista en memoria; el día que exista una base de datos, este archivo
 * es lo único que cambia (una consulta en lugar de un arreglo). Nada más del
 * proyecto sabe de dónde salen los negocios: todo pasa por `resolveBusiness()`.
 */
export const businessRegistry: BusinessConfig[] = [yinBarber, salonMaria]

/**
 * Negocio de la demostración. Es el que se muestra cuando la ruta no nombra
 * ninguno (por ejemplo, la demo enlazada desde la landing).
 */
export const DEMO_BUSINESS_ID: BusinessId = yinBarber.id

/** Lista ligera para menús y selectores, sin arrastrar la configuración completa. */
export function listBusinesses(): { id: BusinessId; name: string; slug: string }[] {
  return businessRegistry.map(({ id, name, slug }) => ({ id, name, slug }))
}
