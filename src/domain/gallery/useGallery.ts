import { useCallback, useEffect, useState } from 'react'
import { isApiConfigured } from '@/lib/api/apiClient'
import { fetchGallery } from '@/lib/api/gallery'
import { galleryOutcome, type GalleryOutcome } from '@/domain/gallery/galleryOutcome'
import { useBusiness } from '@/domain/business/BusinessContext'

export type GalleryState = { status: 'loading' } | (GalleryOutcome & { retry: () => void })

/**
 * Galería del negocio activo.
 *
 * Igual que `useResolvedBusiness`: sin `VITE_API_URL` no se hace ninguna
 * petición y se usa la galería local, que es el caso del despliegue actual en
 * Vercel. La decisión de qué mostrar vive en `galleryOutcome`, que es pura.
 */
export function useGallery(): GalleryState {
  const business = useBusiness()
  const [outcome, setOutcome] = useState<GalleryOutcome | null>(null)
  const [attempt, setAttempt] = useState(0)

  const retry = useCallback(() => setAttempt((n) => n + 1), [])

  useEffect(() => {
    if (!isApiConfigured()) {
      setOutcome(
        business.gallery.length > 0
          ? { status: 'fallback', photos: business.gallery }
          : { status: 'empty' },
      )
      return
    }

    const controller = new AbortController()
    let cancelled = false

    setOutcome(null)

    fetchGallery(business.slug, controller.signal)
      .then((items) => {
        if (!cancelled) setOutcome(galleryOutcome(items, business))
      })
      .catch((error: unknown) => {
        if (cancelled) return

        const next = galleryOutcome(error, business)
        if (next.status === 'fallback') {
          console.warn(
            `[KNO] La galería de "${business.slug}" no se pudo cargar; se usan las fotos locales. ` +
              'Respaldo temporal, ver galleryOutcome.',
          )
        }
        setOutcome(next)
      })

    return () => {
      cancelled = true
      controller.abort()
    }
  }, [business, attempt])

  if (outcome === null) return { status: 'loading' }
  return { ...outcome, retry }
}
