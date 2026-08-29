import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { Carousel } from '@/components/ui/Carousel'
import { EmptyState } from '@/components/ui/EmptyState'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { barber, relativeTime, type Publication } from '@/data/barberDemoData'

/**
 * Tarjeta que ve el cliente final. No muestra el estado: para el público
 * todas las publicaciones visibles ya están publicadas.
 */
function PublicationCard({ publication }: { publication: Publication }) {
  return (
    <article className="card mx-auto flex max-w-2xl flex-col overflow-hidden">
      {publication.imageUrl ? (
        <img
          src={publication.imageUrl}
          alt={publication.title}
          className="aspect-[16/9] w-full object-cover"
        />
      ) : (
        <PhotoPlaceholder
          label={publication.photo?.label ?? barber.name}
          from={publication.photo?.from ?? '#1f2937'}
          to={publication.photo?.to ?? '#4b5563'}
          icon={publication.photo?.icon ?? '💈'}
          className="aspect-[16/9] w-full rounded-none"
        />
      )}

      <div className="flex flex-col gap-2 p-5 sm:p-6">
        <h3 className="text-lg font-bold tracking-tight sm:text-xl">{publication.title}</h3>
        <p className="whitespace-pre-wrap text-sm leading-relaxed text-ink-soft">
          {publication.content}
        </p>
        <p className="mt-2 flex items-center gap-2 text-xs text-ink-muted">
          <span className="font-medium text-ink-soft">{barber.name}</span>
          <span aria-hidden="true">·</span>
          {relativeTime(publication.createdAt)}
        </p>
      </div>
    </article>
  )
}

/**
 * Promociones y novedades de la página pública.
 * Muestra en carrusel únicamente las publicaciones en estado PUBLICADA.
 */
export function Promotions() {
  const { publishedPublications } = useBarberDemo()

  return (
    <section id="barberia-promociones" className="scroll-mt-20 border-t border-line bg-surface-soft">
      <div className="mx-auto w-full max-w-5xl px-4 py-12 sm:px-6 sm:py-16">
        <header className="mb-8">
          <h2 className="text-2xl font-extrabold tracking-tight sm:text-3xl">
            📢 Promociones y novedades
          </h2>
          <p className="mt-2 text-ink-soft">Lo último que ha publicado el negocio.</p>
        </header>

        {publishedPublications.length === 0 ? (
          <EmptyState
            icon="📢"
            title="Aún no hay promociones"
            description="Las nuevas promociones aparecerán aquí."
          />
        ) : (
          <Carousel
            label="Promociones y novedades"
            className="sm:px-6"
            slides={publishedPublications.map((publication) => (
              <PublicationCard key={publication.id} publication={publication} />
            ))}
          />
        )}
      </div>
    </section>
  )
}
