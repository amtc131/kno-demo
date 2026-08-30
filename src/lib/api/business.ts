import { apiGet } from '@/lib/api/apiClient'

/**
 * Identidad del negocio tal como la devuelve `GET /api/v1/businesses/{slug}`.
 *
 * Es a propósito más corta que `BusinessConfig`: en esta etapa solo la identidad
 * vive en PostgreSQL. Servicios, galería, tema y demás siguen siendo locales
 * (ver `mergeBusinessIdentity`).
 */
export interface BusinessIdentity {
  id: string
  slug: string
  name: string
  legalName: string
  category: string
  phone: string
  whatsapp: string
  active: boolean
}

/** Lanza `ApiNotFoundError` si el slug no existe, `ApiError` si la API falla. */
export function fetchBusinessBySlug(
  slug: string,
  signal?: AbortSignal,
): Promise<BusinessIdentity> {
  return apiGet<BusinessIdentity>(`/api/v1/businesses/${encodeURIComponent(slug)}`, { signal })
}
