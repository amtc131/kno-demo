import { BarberPhoto } from '@/components/barber-demo/BarberPhoto'
import { BarberSection } from '@/components/barber-demo/BarberSection'
import { Carousel } from '@/components/ui/Carousel'
import { EmptyState } from '@/components/ui/EmptyState'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { useBusiness } from '@/domain/business/BusinessContext'
import { findService, formatMoney, relativeTime } from '@/domain/business/format'
import type { Publication } from '@/domain/business/types'

/**
 * Tarjeta que ve el cliente final. No muestra el estado: para el público
 * todas las publicaciones visibles ya están publicadas.
 */
function PublicationCard({ publication }: { publication: Publication }) {
  const business = useBusiness()

  return (
    <article className="barber-card mx-auto grid max-w-3xl overflow-hidden sm:grid-cols-2">
      <BarberPhoto
        src={publication.imageUrl}
        photo={
          publication.photo ?? {
            label: publication.title,
            from: '#171717',
            to: '#3f3f3f',
            icon: business.logo,
          }
        }
        className="aspect-[16/10] w-full rounded-none sm:aspect-auto sm:h-full"
      />

      <div className="flex flex-col justify-center gap-3 p-6 sm:p-7">
        <h3 className="barber-display text-lg sm:text-xl">{publication.title}</h3>
        <p className="whitespace-pre-wrap text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
          {publication.content}
        </p>
        <p className="mt-1 text-[11px] uppercase tracking-[0.16em] text-[color:var(--bs-text-soft)]">
          {relativeTime(publication.createdAt)}
        </p>
      </div>
    </article>
  )
}

/**
 * Promociones y novedades de la página pública.
 *
 * Arriba, la promoción destacada del negocio; debajo, en carrusel, únicamente
 * las publicaciones en estado PUBLICADA (las que el dueño aprobó en el panel).
 */
export function Promotions({ onBook }: { onBook: (serviceId?: string) => void }) {
  const business = useBusiness()
  const { publishedPublications } = useBarberDemo()

  // Un negocio puede no tener nada destacado: entonces la sección va sin bloque.
  const featured = business.promotions.featured
  const featuredService = featured ? findService(business, featured.serviceId) : null

  return (
    <BarberSection
      id="barberia-promociones"
      eyebrow="Novedades"
      title="Promociones"
      subtitle="El servicio destacado y lo último que ha publicado el negocio."
      tone="raised"
    >
      {/* Promoción destacada: el elemento con más peso visual de la página. */}
      {featured && featuredService && (
        <article className="barber-card relative mb-12 overflow-hidden border-[color:var(--brand-soft)]">
          <div className="grid items-center gap-8 p-7 sm:p-10 lg:grid-cols-[1.2fr_1fr]">
            <div className="min-w-0">
              <p className="barber-eyebrow">{featured.title}</p>
              <h3 className="barber-display mt-5 text-3xl sm:text-4xl lg:text-5xl">
                {featuredService.name}
              </h3>
              {/*
                En móvil el precio va pegado al nombre, antes del botón: leerlo
                después del CTA rompía el orden natural de la promoción. En
                escritorio manda la cifra grande de la derecha.
              */}
              <p className="barber-display mt-4 text-4xl text-[color:var(--brand-primary)] lg:hidden">
                {formatMoney(featuredService.price)}
              </p>

              <p className="mt-4 max-w-md leading-relaxed text-[color:var(--bs-text-soft)]">
                {featured.text}
              </p>

              <button
                type="button"
                onClick={() => onBook(featuredService.id)}
                className="barber-btn mt-8 w-full sm:w-auto"
              >
                Reservar
              </button>
            </div>

            <p className="barber-display hidden text-right text-7xl text-[color:var(--brand-primary)] lg:block">
              {formatMoney(featuredService.price)}
            </p>
          </div>
        </article>
      )}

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
    </BarberSection>
  )
}
