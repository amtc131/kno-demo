import { ApiNotFoundError } from '@/lib/api/apiClient'
import type { GalleryItem } from '@/lib/api/gallery'
import type { BusinessConfig, GalleryPhoto } from '@/domain/business/types'

/**
 * Resultado de resolver la galería. Es una función pura para que la decisión
 * —cuándo hay galería, cuándo está vacía y cuándo se recurre al respaldo— pueda
 * probarse sin montar componentes.
 */
export type GalleryOutcome =
  /** La API devolvió elementos. */
  | { status: 'success'; photos: GalleryPhoto[]; source: 'api' }
  /** La API respondió bien pero el negocio no tiene nada publicado. */
  | { status: 'empty' }
  /** La API falló y se usa la galería local. Ver la nota temporal abajo. */
  | { status: 'fallback'; photos: GalleryPhoto[] }
  /** La API falló y no hay nada local que enseñar. */
  | { status: 'error' }

/**
 * Convierte un elemento de la API en la forma que ya consume la rejilla, para
 * no tocar el diseño de "Trabajos".
 *
 * Los degradados salen del tema del negocio: solo se ven si la imagen no carga.
 */
export function toPhoto(item: GalleryItem, business: BusinessConfig): GalleryPhoto {
  return {
    label: item.title,
    alt: item.altText || item.title,
    src: item.imageUrl,
    from: business.theme.surface,
    to: business.theme.surfaceAlt,
    icon: business.logo,
  }
}

/**
 * Decide qué mostrar a partir de lo que devolvió la API.
 *
 * Regla clave: una respuesta correcta con cero elementos es un estado vacío
 * legítimo, **no** motivo para caer al respaldo. Enseñar fotos locales cuando el
 * negocio todavía no ha publicado ninguna sería inventar su trabajo.
 */
export function galleryOutcome(
  result: GalleryItem[] | unknown,
  business: BusinessConfig,
): GalleryOutcome {
  if (Array.isArray(result)) {
    if (result.length === 0) return { status: 'empty' }
    return {
      status: 'success',
      photos: result.map((item) => toPhoto(item, business)),
      source: 'api',
    }
  }

  /*
   * 404: la API no conoce ese negocio. La ruta ya lo resolvió antes de llegar
   * aquí, así que lo honesto es decir que no hay galería, no fingir una.
   */
  if (result instanceof ApiNotFoundError) {
    return { status: 'empty' }
  }

  /*
   * TEMPORAL — respaldo con la galería local.
   *
   * Solo para fallo de red o 5xx, mientras el piloto convive con datos en
   * archivos. Se retira cuando la API sea la única fuente: entonces este bloque
   * pasa a `error` sin más.
   */
  if (business.gallery.length > 0) {
    return { status: 'fallback', photos: business.gallery }
  }

  return { status: 'error' }
}
