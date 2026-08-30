import { BarberPhoto } from '@/components/barber-demo/BarberPhoto'
import { BarberSection } from '@/components/barber-demo/BarberSection'
import { useGallery } from '@/domain/gallery/useGallery'
import type { GalleryPhoto } from '@/domain/business/types'
import { cn } from '@/lib/cn'

/*
 * Rejilla editorial: la primera foto ocupa el doble de alto y ancho y el resto
 * la acompaña. Como el número de fotos va creciendo, la última se estira para
 * cerrar la fila en lugar de dejar huecos; al ensancharse gana también alto,
 * porque si no quedaría una franja demasiado estrecha para verse.
 *
 * Móvil son 2 columnas; escritorio, 3 (donde la foto grande ya ocupa 2 de ellas
 * más las dos primeras pequeñas de la tercera columna).
 */
const mobileSpan = ['', 'col-span-2 row-span-2']
const desktopSpan = ['', '', 'lg:col-span-2 lg:row-span-2', 'lg:col-span-3 lg:row-span-2']

function lastTileSpan(total: number): string {
  const spans: string[] = []

  // Móvil: tras la foto grande, las demás van de dos en dos.
  const restMobile = total - 1
  if (restMobile > 0 && restMobile % 2 === 1) spans.push(mobileSpan[1])

  // Escritorio: la grande y las dos siguientes llenan las dos primeras filas.
  const restDesktop = total - 3
  if (restDesktop > 0 && restDesktop % 3 !== 0) {
    spans.push(desktopSpan[1 + (3 - (restDesktop % 3))])
  }

  return spans.join(' ')
}

/** La rejilla, sin saber de dónde salieron las fotos. */
function PhotoGrid({ photos }: { photos: GalleryPhoto[] }) {
  const total = photos.length

  return (
    <div className="grid auto-rows-[140px] grid-cols-2 gap-3 sm:auto-rows-[190px] sm:gap-4 lg:auto-rows-[230px] lg:grid-cols-3">
      {photos.map((photo, index) => (
        <figure
          key={`${photo.label}-${index}`}
          className={cn(
            'group relative overflow-hidden rounded-xl border border-[color:var(--bs-line)]',
            'transition duration-300 hover:border-[color:var(--brand-soft)]',
            index === 0 && 'col-span-2 row-span-2',
            index === total - 1 && index !== 0 && lastTileSpan(total),
          )}
        >
          <BarberPhoto caption photo={photo} className="h-full w-full rounded-none" />
        </figure>
      ))}
    </div>
  )
}

/** Marcador mientras llega la galería, con la altura de la rejilla real. */
function Skeleton() {
  return (
    <div
      role="status"
      aria-label="Cargando trabajos"
      className="grid auto-rows-[140px] grid-cols-2 gap-3 sm:auto-rows-[190px] sm:gap-4 lg:auto-rows-[230px] lg:grid-cols-3"
    >
      {[0, 1, 2].map((i) => (
        <div
          key={i}
          className={cn(
            'animate-pulse rounded-xl border border-[color:var(--bs-line)] bg-[color:var(--bs-surface-2)]',
            i === 0 && 'col-span-2 row-span-2',
          )}
        />
      ))}
    </div>
  )
}

/** Mismo tono que las secciones vacías que ya existen (Productos, Reseñas). */
function Notice({ icon, title, description }: { icon: string; title: string; description: string }) {
  return (
    <div className="barber-card flex flex-col items-start gap-3 border-dashed p-8 sm:flex-row sm:items-center sm:gap-5">
      <span
        aria-hidden="true"
        className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-[color:var(--bs-surface-2)] text-2xl"
      >
        {icon}
      </span>
      <div className="min-w-0">
        <p className="barber-display text-lg">{title}</p>
        <p className="mt-1.5 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
          {description}
        </p>
      </div>
    </div>
  )
}

export function Gallery() {
  const gallery = useGallery()

  return (
    <BarberSection
      id="barberia-galeria"
      eyebrow="Portafolio"
      title="Trabajos"
      subtitle="Algunos de nuestros cortes y el espacio donde trabajamos."
      tone="raised"
    >
      {gallery.status === 'loading' && <Skeleton />}

      {/* `success` y `fallback` pintan lo mismo: la diferencia es de dónde vino. */}
      {(gallery.status === 'success' || gallery.status === 'fallback') && (
        <PhotoGrid photos={gallery.photos} />
      )}

      {gallery.status === 'empty' && (
        <Notice
          icon="📸"
          title="Próximamente"
          description="Aquí aparecerán los trabajos que el negocio publique."
        />
      )}

      {gallery.status === 'error' && (
        <Notice
          icon="⚠️"
          title="No pudimos cargar los trabajos"
          description="El servicio no está respondiendo. Vuelve a intentarlo en un momento."
        />
      )}
    </BarberSection>
  )
}
