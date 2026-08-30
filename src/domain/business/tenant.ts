import type { BusinessId, TenantRecord } from '@/domain/business/types'

/** Un registro tal como se escribe en el archivo del negocio, sin repetir el id. */
export type Unscoped<T extends TenantRecord> = Omit<T, 'businessId'>

/**
 * Sella una lista de registros con el `businessId` de su negocio.
 *
 * Evita repetir `businessId: 'yin-barber'` en cada línea y, sobre todo, evita el
 * error de copiar datos de un negocio a otro y olvidar cambiarlo: el id se
 * escribe una sola vez, en la configuración.
 */
export function scope<T extends TenantRecord>(businessId: BusinessId, items: Unscoped<T>[]): T[] {
  return items.map((item) => ({ ...item, businessId }) as T)
}

/** Filtra cualquier lista dejando solo lo que pertenece al negocio indicado. */
export function onlyFrom<T extends TenantRecord>(businessId: BusinessId, items: T[]): T[] {
  return items.filter((item) => item.businessId === businessId)
}
