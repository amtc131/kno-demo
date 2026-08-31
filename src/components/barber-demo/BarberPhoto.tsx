import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import type { GalleryPhoto } from '@/domain/business/types'
import { cn } from '@/lib/cn'

interface BarberPhotoProps {
  /** Foto real. Si no se pasa, se usa la del propio `photo`; si tampoco hay, el marcador. */
  src?: string | null
  photo: GalleryPhoto
  className?: string
  /** El hero carga su imagen de inmediato; el resto espera a acercarse. */
  eager?: boolean
  /** Muestra el rótulo sobre la foto, como hace el marcador de la demo. */
  caption?: boolean
}

/**
 * Foto de la página pública.
 *
 * Punto único de entrada para las imágenes del negocio. Las fotos reales pasan
 * por `.barber-photo`, que las iguala al tema oscuro (menos saturación, algo más
 * de contraste) y les añade degradado y viñeta para que el texto de encima se
 * lea. Si no hay archivo todavía, cae en el marcador de la demo.
 */
export function BarberPhoto({
  src,
  photo,
  className,
  eager = false,
  caption = false,
}: BarberPhotoProps) {
  const file = src ?? photo.src

  if (file) {
    return (
      <div className={cn('barber-photo-frame', className)}>
        <img
          src={file}
          alt={photo.alt ?? photo.label}
          loading={eager ? 'eager' : 'lazy'}
          decoding="async"
          style={photo.focus ? { objectPosition: photo.focus } : undefined}
          className="barber-photo h-full w-full object-cover"
        />
        {caption && (
          <span className="absolute inset-x-0 bottom-0 z-[1] px-3 py-2 text-xs font-semibold text-[color:var(--bs-text)]">
            {photo.label}
          </span>
        )}
      </div>
    )
  }

  return (
    <PhotoPlaceholder
      label={photo.label}
      from={photo.from}
      to={photo.to}
      icon={photo.icon}
      className={className}
    />
  )
}
