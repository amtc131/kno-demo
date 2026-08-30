import { WhatsAppIcon } from '@/components/icons'
import { BarberFloatingCard } from '@/components/barber-demo/BarberFloatingCard'
import { BarberPhoto } from '@/components/barber-demo/BarberPhoto'
import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink, findService, formatMoney } from '@/domain/business/format'
import type { BusinessConfig } from '@/domain/business/types'

/**
 * Tarjetas que acompañan a la fotografía.
 *
 * Dos salen de datos reales del negocio (un servicio con su precio y los
 * horarios que ofrece la reserva); la de "reserva confirmada" es ilustrativa y
 * va marcada como ejemplo para no hacerla pasar por una cita real.
 *
 * `position` solo se aplica desde `lg`: en móvil las tarjetas fluyen debajo de
 * la foto, sin posiciones absolutas que tapen nada.
 */
function heroCards(business: BusinessConfig) {
  const slots = business.booking.availableSlots
  // El segundo servicio del catálogo si existe; si no, el primero.
  const highlighted = business.services[1] ?? business.services[0]
  const featuredId = business.promotions.featured?.serviceId ?? highlighted.id

  return [
    {
      icon: '★',
      eyebrow: 'Reserva confirmada',
      title: findService(business, featuredId).name,
      detail: `Hoy · ${slots[0]}`,
      sample: true,
      position: 'lg:absolute lg:-left-12 lg:top-10 lg:w-64',
    },
    {
      icon: '✂️',
      eyebrow: 'Servicio',
      title: highlighted.name,
      detail: `${formatMoney(highlighted.price)} · ${highlighted.duration}`,
      sample: false,
      position: 'lg:absolute lg:-left-8 lg:bottom-28 lg:w-56',
    },
    {
      icon: '📅',
      eyebrow: 'Disponibilidad',
      title: business.schedule.open.days,
      detail: slots.join(' · '),
      sample: false,
      position: 'lg:absolute lg:-bottom-7 lg:right-8 lg:w-60',
    },
  ]
}

interface BarberHeroProps {
  onBook: () => void
}

export function BarberHero({ onBook }: BarberHeroProps) {
  const business = useBusiness()
  const cards = heroCards(business)

  return (
    <section id="barberia-inicio" className="relative scroll-mt-20">
      <div className="mx-auto grid w-full max-w-6xl items-center gap-12 px-4 pb-20 pt-10 sm:px-6 sm:pb-24 sm:pt-14 lg:grid-cols-[1fr_1.05fr] lg:gap-16 lg:pb-28 lg:pt-20">
        <div className="min-w-0">
          <p className="barber-eyebrow">
            <span>{business.legalName}</span>
          </p>

          <h1 className="barber-display mt-6 text-balance text-[2.5rem] sm:text-6xl lg:text-7xl">
            {business.name}
          </h1>

          <p className="barber-display mt-3 text-lg text-[color:var(--brand-primary)] sm:text-2xl">
            {business.hero.title}
          </p>

          <p className="mt-6 max-w-md text-base leading-relaxed text-[color:var(--bs-text-soft)] sm:text-lg">
            {business.hero.subtitle}
          </p>

          <div className="mt-9 flex flex-col gap-3 sm:flex-row">
            <button type="button" onClick={onBook} className="barber-btn w-full sm:w-auto">
              Reservar cita
            </button>
            <a
              href={businessWhatsAppLink(business)}
              target="_blank"
              rel="noopener noreferrer"
              className="barber-btn-ghost w-full sm:w-auto"
            >
              <WhatsAppIcon className="h-4 w-4" />
              WhatsApp
            </a>
          </div>

          <dl className="mt-12 grid grid-cols-2 gap-6 border-t border-[color:var(--bs-line)] pt-6 text-sm sm:max-w-md">
            <div className="min-w-0">
              <dt className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
                Horario
              </dt>
              <dd className="mt-1.5 font-semibold">{business.schedule.open.hours}</dd>
            </div>
            <div className="min-w-0">
              <dt className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
                Días
              </dt>
              <dd className="mt-1.5 font-semibold">{business.schedule.open.days}</dd>
            </div>
          </dl>
        </div>

        {/*
          La foto manda y las tarjetas la rodean. El contenedor es el marco de
          referencia de las posiciones absolutas de escritorio.
        */}
        <div className="relative">
          <div className="overflow-hidden rounded-2xl border border-[color:var(--bs-line-strong)] shadow-[0_40px_80px_-50px_rgba(0,0,0,1)]">
            <BarberPhoto
              eager
              photo={business.hero.photo}
              className="aspect-[4/5] w-full sm:aspect-[4/3] lg:aspect-[4/5]"
            />
          </div>

          <div
            role="group"
            aria-label="Detalles del negocio"
            className="mt-4 grid gap-3 sm:grid-cols-3 lg:mt-0 lg:block"
          >
            {cards.map((card) => (
              <BarberFloatingCard
                key={card.eyebrow}
                icon={card.icon}
                eyebrow={card.eyebrow}
                title={card.title}
                detail={card.detail}
                sample={card.sample}
                className={card.position}
              />
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
