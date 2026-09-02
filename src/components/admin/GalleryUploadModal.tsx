import { useCallback, useEffect, useRef, useState } from 'react'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import {
  ACCEPT_ATTRIBUTE,
  formatBytes,
  isSessionLost,
  MAX_ALT_TEXT_LENGTH,
  MAX_TITLE_LENGTH,
  uploadErrorMessage,
  validateUpload,
} from '@/domain/gallery/upload'
import { uploadGalleryItem } from '@/lib/api/adminGallery'
import { fieldClass, labelClass } from '@/lib/formStyles'

interface GalleryUploadModalProps {
  open: boolean
  businessId: string
  onClose: () => void
  /** Se llama tras un 201, para recargar el listado. */
  onUploaded: () => void | Promise<void>
  /** Sesión perdida (401): quien llama limpia y manda al login. */
  onSessionLost: () => void
}

/**
 * Formulario de "Subir trabajo".
 *
 * Sube al endpoint de la API, que autoriza y reenvía al servicio de imágenes.
 * Aquí no se comprime ni se redimensiona nada: el archivo viaja tal cual y del
 * procesamiento se encarga el servicio de imágenes.
 *
 * Lo que se sube entra siempre como borrador. Publicarlo es una decisión
 * aparte, con el botón que ya existe en el listado.
 */
export function GalleryUploadModal({
  open,
  businessId,
  onClose,
  onUploaded,
  onSessionLost,
}: GalleryUploadModalProps) {
  const [file, setFile] = useState<File | null>(null)
  const [title, setTitle] = useState('')
  const [altText, setAltText] = useState('')
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [error, setError] = useState('')
  const [uploading, setUploading] = useState(false)

  const fileInputRef = useRef<HTMLInputElement>(null)

  /*
   * La vista previa es un object URL: apunta al archivo local, no sube nada.
   * Hay que liberarlo a mano cuando cambia el archivo o se desmonta el
   * componente, o el navegador se queda con el blob en memoria.
   */
  useEffect(() => {
    if (!file) {
      setPreviewUrl(null)
      return
    }

    const url = URL.createObjectURL(file)
    setPreviewUrl(url)
    return () => URL.revokeObjectURL(url)
  }, [file])

  const reset = useCallback(() => {
    setFile(null)
    setTitle('')
    setAltText('')
    setError('')
    // El input de archivo mantiene su valor aunque se limpie el estado: sin
    // esto, volver a elegir el mismo archivo no dispararía onChange.
    if (fileInputRef.current) fileInputRef.current.value = ''
  }, [])

  // Al abrir, formulario limpio y foco en lo primero que hay que hacer.
  useEffect(() => {
    if (!open) return
    reset()
    setUploading(false)
    const timer = setTimeout(() => fileInputRef.current?.focus(), 0)
    return () => clearTimeout(timer)
  }, [open, reset])

  /** Mientras sube no se cierra: el archivo ya va en camino. */
  const closeIfIdle = () => {
    if (uploading) return
    reset()
    onClose()
  }

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    if (uploading) return // no hay doble envío

    const draft = { file, title, altText }
    const invalid = validateUpload(draft)
    if (invalid) {
      setError(invalid)
      return
    }

    setUploading(true)
    setError('')
    try {
      await uploadGalleryItem(businessId, {
        // validateUpload ya garantizó que hay archivo.
        file: file as File,
        title: title.trim(),
        altText: altText.trim(),
      })

      await onUploaded()
      reset()
      onClose()
    } catch (uploadError) {
      if (isSessionLost(uploadError)) {
        onSessionLost()
        return
      }
      setError(uploadErrorMessage(uploadError))
    } finally {
      setUploading(false)
    }
  }

  return (
    <Modal open={open} onClose={closeIfIdle} title="Subir trabajo">
      <form onSubmit={(event) => void handleSubmit(event)} className="space-y-4 p-4 sm:p-6" noValidate>
        <div>
          <label htmlFor="upload-file" className={labelClass}>
            Foto <span className="text-ink-muted">(JPG, PNG o WebP · máx. 5 MB)</span>
          </label>
          <input
            ref={fileInputRef}
            id="upload-file"
            name="file"
            type="file"
            accept={ACCEPT_ATTRIBUTE}
            required
            disabled={uploading}
            aria-describedby={error ? 'upload-error' : undefined}
            onChange={(event) => {
              setError('')
              setFile(event.target.files?.[0] ?? null)
            }}
            className={
              'w-full cursor-pointer rounded-lg border border-line bg-surface-soft p-2.5 text-sm text-ink-soft ' +
              'transition hover:border-line-strong focus:border-brand-500 focus:outline-none ' +
              'file:mr-3 file:min-h-[44px] file:cursor-pointer file:rounded-lg file:border-0 ' +
              'file:bg-surface-sunken file:px-4 file:text-sm file:font-semibold file:text-ink ' +
              'disabled:opacity-60'
            }
          />
        </div>

        {previewUrl && file && (
          <div className="flex items-center gap-3 rounded-xl border border-line bg-surface-soft p-3">
            <img
              src={previewUrl}
              alt={altText.trim() || `Vista previa de ${file.name}`}
              className="h-20 w-20 flex-shrink-0 rounded-lg border border-line object-cover"
            />
            <div className="min-w-0 text-sm">
              <p className="truncate font-semibold">{file.name}</p>
              <p className="mt-0.5 text-xs text-ink-muted">{formatBytes(file.size)}</p>
            </div>
          </div>
        )}

        <div>
          <label htmlFor="upload-title" className={labelClass}>
            Título <span className="text-ink-muted">(opcional)</span>
          </label>
          <input
            id="upload-title"
            type="text"
            value={title}
            maxLength={MAX_TITLE_LENGTH}
            disabled={uploading}
            onChange={(event) => setTitle(event.target.value)}
            className={fieldClass}
            placeholder="Corte degradado"
          />
        </div>

        <div>
          <label htmlFor="upload-alt" className={labelClass}>
            Descripción de la imagen <span className="text-ink-muted">(opcional)</span>
          </label>
          <input
            id="upload-alt"
            type="text"
            value={altText}
            maxLength={MAX_ALT_TEXT_LENGTH}
            disabled={uploading}
            onChange={(event) => setAltText(event.target.value)}
            className={fieldClass}
            placeholder="Para quien no puede ver la foto"
          />
        </div>

        {error && (
          <p
            id="upload-error"
            role="alert"
            className="rounded-xl border border-danger-500/30 bg-danger-50 px-4 py-3 text-sm leading-relaxed text-danger-500"
          >
            {error}
          </p>
        )}

        <p className="text-xs leading-relaxed text-ink-muted">
          Se guarda como borrador: nadie la ve en tu página hasta que la publiques.
        </p>

        <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
          <Button type="button" variant="secondary" onClick={closeIfIdle} disabled={uploading}>
            Cancelar
          </Button>
          <Button type="submit" disabled={uploading}>
            {uploading ? 'Subiendo…' : 'Subir'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
