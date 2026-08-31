import type { AuthBusiness } from '@/lib/api/auth'

/**
 * Negocio sobre el que actúa el panel.
 *
 * Sale siempre de las membresías del usuario, nunca de la URL ni de un id
 * escrito a mano: si mañana se da de alta otro negocio, el panel lo sigue sin
 * tocar código.
 *
 * TEMPORAL: con varias membresías se toma la primera. Todavía no existe
 * selector de negocios; cuando lo haya, esta función pasa a recibir la elección
 * del usuario y es lo único que cambia.
 */
export function pickActiveBusiness(businesses: AuthBusiness[]): AuthBusiness | null {
  return businesses[0] ?? null
}

/** ¿Hay más de un negocio y por tanto la elección de arriba es provisional? */
export function hasMultipleBusinesses(businesses: AuthBusiness[]): boolean {
  return businesses.length > 1
}
