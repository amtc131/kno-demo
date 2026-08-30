import { useCallback, useEffect, useState } from 'react'
import { ApiNotFoundError, isApiConfigured } from '@/lib/api/apiClient'
import { fetchBusinessBySlug } from '@/lib/api/business'
import { mergeBusinessIdentity, resolveBusiness } from '@/domain/business/resolveBusiness'
import type { BusinessConfig } from '@/domain/business/types'

/** De dónde salió la configuración que se está mostrando. */
export type BusinessSource =
  /** Identidad de PostgreSQL + resto local. */
  | 'api'
  /** La API no está configurada (producción actual): todo local. */
  | 'local'
  /** La API falló y se usó el registro local. Ver la nota temporal abajo. */
  | 'fallback'

export type BusinessResolution =
  | { status: 'loading' }
  | { status: 'success'; business: BusinessConfig; source: BusinessSource }
  | { status: 'not-found'; slug: string }
  | { status: 'error'; message: string; retry: () => void }

/**
 * Resuelve el negocio de una ruta.
 *
 *     slug → API (PostgreSQL) → identidad
 *                             ↘ configuración local (servicios, tema, galería)
 *                               → BusinessConfig completa
 *
 * Es el único sitio que decide de dónde sale un negocio. Los componentes siguen
 * recibiendo un `BusinessConfig` y no saben si vino de la API o del archivo.
 */
export function useResolvedBusiness(slug: string | null): BusinessResolution {
  const [resolution, setResolution] = useState<BusinessResolution>({ status: 'loading' })
  const [attempt, setAttempt] = useState(0)

  const retry = useCallback(() => setAttempt((n) => n + 1), [])

  useEffect(() => {
    if (!slug) {
      setResolution({ status: 'not-found', slug: '' })
      return
    }

    // Configuración local del negocio: hoy sigue siendo la fuente de todo lo
    // que no es identidad, y también el respaldo si la API no responde.
    const local = resolveBusiness({ slug })

    /*
     * Sin API configurada (VITE_API_URL vacío) no se intenta ninguna petición:
     * es el caso del despliegue actual en Vercel, donde todavía no hay backend.
     * Se resuelve en local y sin parpadeo de carga.
     */
    if (!isApiConfigured()) {
      setResolution(
        local
          ? { status: 'success', business: local, source: 'local' }
          : { status: 'not-found', slug },
      )
      return
    }

    const controller = new AbortController()
    let cancelled = false

    setResolution({ status: 'loading' })

    fetchBusinessBySlug(slug, controller.signal)
      .then((identity) => {
        if (cancelled) return

        if (!local) {
          /*
           * El negocio existe en PostgreSQL pero todavía no tiene configuración
           * local (servicios, tema, galería). Hasta que esos datos también se
           * migren, no hay con qué pintar la página.
           */
          setResolution({ status: 'not-found', slug })
          return
        }

        setResolution({
          status: 'success',
          business: mergeBusinessIdentity(local, identity),
          source: 'api',
        })
      })
      .catch((error: unknown) => {
        if (cancelled) return

        if (error instanceof ApiNotFoundError) {
          setResolution({ status: 'not-found', slug })
          return
        }

        /*
         * TEMPORAL — respaldo con el registro local.
         *
         * Mientras la API no esté desplegada y el resto del modelo siga en
         * archivos, que la demo caiga por un backend apagado no aporta nada.
         * Se retira en cuanto la API sea la fuente de verdad completa: entonces
         * este bloque pasa a `status: 'error'` sin más.
         */
        if (local) {
          console.warn(
            `[KNO] La API no respondió; se usa la configuración local de "${slug}". ` +
              'Respaldo temporal, ver useResolvedBusiness.',
          )
          setResolution({ status: 'success', business: local, source: 'fallback' })
          return
        }

        setResolution({
          status: 'error',
          message: error instanceof Error ? error.message : 'No se pudo cargar el negocio',
          retry,
        })
      })

    return () => {
      cancelled = true
      controller.abort()
    }
  }, [slug, attempt, retry])

  return resolution
}
