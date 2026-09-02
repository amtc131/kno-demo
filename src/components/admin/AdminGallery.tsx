import { useCallback, useEffect, useRef, useState } from 'react'
import { GalleryUploadModal } from '@/components/admin/GalleryUploadModal'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import { Badge } from '@/components/ui/Badge'
import { EmptyState } from '@/components/ui/EmptyState'
import { useAuth } from '@/domain/auth/AuthProvider'
import {
  deleteGalleryItem,
  fetchAdminGallery,
  setPublished,
  type AdminGalleryItem,
} from '@/lib/api/adminGallery'
import { ApiForbiddenError, ApiUnauthorizedError } from '@/lib/api/apiClient'
import { navigate } from '@/lib/router'

type Status = 'loading' | 'ready' | 'error'

/**
 * Sección "Trabajos" del panel: lo que el negocio publica en su página, con sus
 * borradores.
 *
 * Se puede subir, publicar, ocultar y quitar. Lo que se sube entra como
 * borrador: publicarlo es siempre una decisión explícita.
 */
export function AdminGallery({ businessId }: { businessId: string }) {
  const { clear } = useAuth()

  const [items, setItems] = useState<AdminGalleryItem[]>([])
  const [status, setStatus] = useState<Status>('loading')
  const [message, setMessage] = useState('')
  /** Id del elemento con una operación en curso: evita el doble clic. */
  const [busyId, setBusyId] = useState<string | null>(null)
  const [confirming, setConfirming] = useState<AdminGalleryItem | null>(null)
  const [uploadOpen, setUploadOpen] = useState(false)
  // Al cerrar el modal, el foco vuelve al botón que lo abrió.
  const uploadButtonRef = useRef<HTMLButtonElement>(null)

  /**
   * Un 401 significa que la sesión se perdió: se limpia el estado y se manda al
   * login. Un 403 no cierra sesión —el usuario sigue siendo quien dice ser—,
   * solo avisa de que esa operación no le corresponde.
   */
  const sessionLost = useCallback(() => {
    clear()
    navigate('/login', { replace: true })
  }, [clear])

  const handleError = useCallback(
    (error: unknown, fallback: string): void => {
      if (error instanceof ApiUnauthorizedError) {
        sessionLost()
        return
      }
      if (error instanceof ApiForbiddenError) {
        setMessage('No tienes permiso para esta operación.')
        return
      }
      setMessage(fallback)
    },
    [sessionLost],
  )

  const load = useCallback(
    async (signal?: AbortSignal) => {
      try {
        const loaded = await fetchAdminGallery(businessId, signal)
        if (signal?.aborted) return
        setItems(loaded)
        setStatus('ready')
      } catch (error) {
        if (signal?.aborted) return
        setStatus('error')
        handleError(error, 'No pudimos cargar los trabajos.')
      }
    },
    [businessId, handleError],
  )

  useEffect(() => {
    const controller = new AbortController()
    setStatus('loading')
    void load(controller.signal)
    return () => controller.abort()
  }, [load])

  const togglePublished = async (item: AdminGalleryItem) => {
    if (busyId) return // ya hay una operación en curso

    setBusyId(item.id)
    setMessage('')
    try {
      await setPublished(businessId, item.id, !item.published)
      // Refetch simple: la lista es corta y así el orden lo sigue decidiendo
      // el servidor, sin duplicar esa lógica aquí.
      await load()
    } catch (error) {
      handleError(error, 'No pudimos cambiar el estado del trabajo.')
    } finally {
      setBusyId(null)
    }
  }

  const confirmDelete = async () => {
    if (!confirming || busyId) return

    const item = confirming
    setBusyId(item.id)
    setMessage('')
    try {
      await deleteGalleryItem(businessId, item.id)
      setConfirming(null)
      await load()
    } catch (error) {
      handleError(error, 'No pudimos eliminar el trabajo.')
    } finally {
      setBusyId(null)
    }
  }

  if (status === 'loading') {
    return (
      <p role="status" aria-live="polite" className="text-sm text-ink-soft">
        Cargando trabajos…
      </p>
    )
  }

  if (status === 'error') {
    return (
      <div className="space-y-4">
        <p role="alert" className="text-sm text-danger-500">
          {message || 'No pudimos cargar los trabajos.'}
        </p>
        <Button variant="secondary" onClick={() => void load()}>
          Reintentar
        </Button>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        <Button
          ref={uploadButtonRef}
          onClick={() => setUploadOpen(true)}
          disabled={busyId !== null}
          className="w-full sm:w-auto"
        >
          <span aria-hidden="true">+</span> Subir trabajo
        </Button>
      </div>

      {message && (
        <p
          role="alert"
          className="rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-sm leading-relaxed text-warn-500"
        >
          {message}
        </p>
      )}

      {items.length === 0 ? (
        <EmptyState
          icon="📸"
          title="Todavía no hay trabajos"
          description="Cuando subas fotos aparecerán aquí para publicarlas en tu página."
        />
      ) : (
        <ul className="card divide-y divide-line-soft overflow-hidden">
          {items.map((item) => {
            const busy = busyId === item.id

            return (
              <li key={item.id} className="flex flex-col gap-4 p-4 sm:flex-row sm:items-center">
                <img
                  src={item.thumbnailUrl}
                  alt={item.altText || item.title}
                  loading="lazy"
                  decoding="async"
                  className="h-20 w-full flex-shrink-0 rounded-lg border border-line object-cover sm:w-28"
                />

                <div className="min-w-0 flex-1">
                  <p className="truncate font-bold tracking-tight">{item.title}</p>
                  <div className="mt-2 flex flex-wrap items-center gap-2">
                    <Badge tone={item.published ? 'success' : 'neutral'}>
                      {item.published ? 'Publicado' : 'Borrador'}
                    </Badge>
                    <span className="text-xs text-ink-muted">Posición {item.position}</span>
                  </div>
                </div>

                <div className="flex flex-shrink-0 flex-wrap gap-2 sm:justify-end">
                  <Button
                    variant="secondary"
                    onClick={() => void togglePublished(item)}
                    disabled={busy || busyId !== null}
                    className="flex-1 sm:flex-none"
                  >
                    {busy ? '…' : item.published ? 'Ocultar' : 'Publicar'}
                  </Button>
                  <button
                    type="button"
                    onClick={() => setConfirming(item)}
                    disabled={busyId !== null}
                    className="min-h-[44px] flex-shrink-0 whitespace-nowrap rounded-xl px-3 text-sm font-semibold text-ink-muted transition hover:bg-danger-50 hover:text-danger-500 disabled:pointer-events-none disabled:opacity-60"
                  >
                    Eliminar
                  </button>
                </div>
              </li>
            )
          })}
        </ul>
      )}

      <GalleryUploadModal
        open={uploadOpen}
        businessId={businessId}
        onClose={() => {
          setUploadOpen(false)
          uploadButtonRef.current?.focus()
        }}
        // Refetch: el nuevo borrador aparece con el orden que decide el servidor.
        onUploaded={() => load()}
        onSessionLost={sessionLost}
      />

      {/* Eliminar no se deshace: se confirma antes. */}
      <Modal
        open={confirming !== null}
        onClose={() => !busyId && setConfirming(null)}
        title="Eliminar trabajo"
      >
        <div className="p-6">
          <p className="text-sm leading-relaxed text-ink-soft">
            ¿Seguro que quieres quitar «{confirming?.title}» de tu galería? La foto no se borra:
            podrás volver a usarla más adelante.
          </p>

          <div className="mt-6 flex flex-col gap-2 sm:flex-row sm:justify-end">
            <Button
              variant="secondary"
              onClick={() => setConfirming(null)}
              disabled={busyId !== null}
            >
              Cancelar
            </Button>
            <Button onClick={() => void confirmDelete()} disabled={busyId !== null}>
              {busyId ? 'Eliminando…' : 'Eliminar'}
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
