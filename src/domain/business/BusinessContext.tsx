import { createContext, useContext, type ReactNode } from 'react'
import type { BusinessConfig } from '@/domain/business/types'

/**
 * Negocio activo.
 *
 * Los componentes no importan datos de ningún negocio en concreto: piden el que
 * esté activo con `useBusiness()`. Eso es lo que permite que la misma página
 * sirva a Yin Barber, a Salón María o a cualquier alta futura sin duplicar nada.
 */
const BusinessContext = createContext<BusinessConfig | null>(null)

interface BusinessProviderProps {
  business: BusinessConfig
  children: ReactNode
}

export function BusinessProvider({ business, children }: BusinessProviderProps) {
  return <BusinessContext.Provider value={business}>{children}</BusinessContext.Provider>
}

export function useBusiness(): BusinessConfig {
  const business = useContext(BusinessContext)
  if (!business) {
    throw new Error('useBusiness debe usarse dentro de <BusinessProvider>')
  }
  return business
}
