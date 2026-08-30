import { DEMO_BUSINESS_ID } from '@/domain/business/registry'
import { resolveBusiness } from '@/domain/business/resolveBusiness'
import type { BusinessConfig, BusinessId } from '@/domain/business/types'

/**
 * Sesión del panel: qué negocio administra quien entró.
 *
 *     User → Business → BusinessConfig
 *
 * NO hay autenticación todavía y este archivo no la introduce: solo deja escrito
 * el vínculo `userId → businessId`, que es el punto donde encajará el login real.
 * Mientras tanto devuelve el negocio de la demostración.
 *
 * Cuando exista autenticación, `currentSession()` leerá el usuario de verdad y
 * todo lo demás (panel, agenda, publicaciones) seguirá funcionando igual, porque
 * ya se apoya en el `businessId` que sale de aquí.
 */
export interface Session {
  userId: string
  /** Único negocio que este usuario puede administrar. */
  businessId: BusinessId
}

const demoSession: Session = {
  userId: 'demo',
  businessId: DEMO_BUSINESS_ID,
}

export function currentSession(): Session {
  return demoSession
}

/** Negocio que le toca administrar al usuario de la sesión. */
export function sessionBusiness(): BusinessConfig {
  const business = resolveBusiness({ businessId: currentSession().businessId })
  if (!business) {
    throw new Error(`La sesión apunta a un negocio inexistente: ${currentSession().businessId}`)
  }
  return business
}

/**
 * ¿Puede este usuario administrar ese negocio? El panel lo consultará en cuanto
 * haya usuarios reales; hoy documenta la regla: un usuario, un negocio.
 */
export function canManage(session: Session, businessId: BusinessId): boolean {
  return session.businessId === businessId
}
