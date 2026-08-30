/**
 * Punto de entrada del dominio "negocio". Importa desde aquí:
 *
 *     import { useBusiness, resolveBusiness } from '@/domain/business'
 */
export * from '@/domain/business/types'
export * from '@/domain/business/format'
export * from '@/domain/business/tenant'
export * from '@/domain/business/theme'
export * from '@/domain/business/registry'
export * from '@/domain/business/resolveBusiness'
export * from '@/domain/business/session'
export { BusinessProvider, useBusiness } from '@/domain/business/BusinessContext'
