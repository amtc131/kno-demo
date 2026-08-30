import { DEMO_BUSINESS_ID, businessRegistry } from '@/domain/business/registry'
import type { BusinessIdentity } from '@/lib/api/business'
import type { BusinessConfig, BusinessId } from '@/domain/business/types'

/**
 * Resolución de negocio: el único lugar del proyecto que convierte una URL en un
 * negocio.
 *
 *     hostname / pathname  →  businessId  →  BusinessConfig  →  página pública
 *
 * Que esté centralizado es lo que permitirá conectar dominios propios más
 * adelante sin tocar componentes ni rutas: bastará con llenar `domains` en la
 * configuración del negocio. Ningún componente debe repetir esta lógica.
 */

export interface BusinessQuery {
  /** Identificador directo, cuando ya se conoce (sesión, panel, pruebas). */
  businessId?: BusinessId | null
  /** Slug de la URL pública: kno.mx/{slug} */
  slug?: string | null
  /**
   * Dominio propio del negocio (etapa siguiente). Hoy ningún negocio declara
   * `domains`, así que nunca resuelve: no hay DNS ni certificados de por medio.
   */
  hostname?: string | null
  /** Ruta completa; se toma su primer segmento como slug. */
  pathname?: string | null
}

/** Quita "www." y el puerto para comparar dominios de forma estable. */
function normalizeHostname(hostname: string): string {
  return hostname.toLowerCase().replace(/:\d+$/, '').replace(/^www\./, '')
}

/** Primer segmento de la ruta: "/yin-barber/panel" → "yin-barber". */
export function slugFromPathname(pathname: string): string | null {
  const [segment] = pathname.replace(/^\/+/, '').split('/')
  return segment ? decodeURIComponent(segment) : null
}

/**
 * Devuelve el negocio que corresponde a la consulta, o `null` si ninguno lo
 * hace. El orden va de lo más explícito a lo más inferido.
 */
export function resolveBusiness(query: BusinessQuery): BusinessConfig | null {
  const { businessId, slug, hostname, pathname } = query

  if (businessId) {
    const byId = businessRegistry.find((business) => business.id === businessId)
    if (byId) return byId
  }

  if (hostname) {
    const host = normalizeHostname(hostname)
    const byDomain = businessRegistry.find((business) =>
      business.domains.some((domain) => normalizeHostname(domain) === host),
    )
    if (byDomain) return byDomain
  }

  const wanted = slug ?? (pathname ? slugFromPathname(pathname) : null)
  if (wanted) {
    const bySlug = businessRegistry.find((business) => business.slug === wanted)
    if (bySlug) return bySlug
  }

  return null
}

/** Igual que `resolveBusiness`, pero cae en el negocio de la demo en lugar de `null`. */
export function resolveBusinessOrDemo(query: BusinessQuery): BusinessConfig {
  return resolveBusiness(query) ?? (resolveBusiness({ businessId: DEMO_BUSINESS_ID }) as BusinessConfig)
}

/**
 * Combina la identidad que devuelve la API con la configuración local.
 *
 * En esta etapa PostgreSQL solo es dueño de la identidad del negocio (nombre,
 * categoría, teléfonos). Servicios, galería, promociones, horarios y tema
 * siguen viniendo del archivo local, así que se conservan tal cual.
 */
export function mergeBusinessIdentity(
  local: BusinessConfig,
  identity: BusinessIdentity,
): BusinessConfig {
  return {
    ...local,
    id: identity.id,
    slug: identity.slug,
    name: identity.name,
    legalName: identity.legalName,
    category: identity.category,
    // Los teléfonos solo se pisan si la API trae valor: la columna es nullable
    // y no queremos dejar al negocio sin forma de contacto.
    phone: identity.phone || local.phone,
    whatsapp: identity.whatsapp || local.whatsapp,
  }
}

/** URL pública del negocio: kno.mx/{slug} */
export function businessPublicPath(business: BusinessConfig): string {
  return `/${business.slug}`
}

/** Panel del negocio: kno.mx/{slug}/panel */
export function businessDashboardPath(business: BusinessConfig): string {
  return `/${business.slug}/panel`
}
