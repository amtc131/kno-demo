import { BarberSection } from '@/components/barber-demo/BarberSection'
import { useBusiness } from '@/domain/business/BusinessContext'
import { formatMoney } from '@/domain/business/format'

interface ServicesProps {
  /** Abre la reserva con el servicio ya seleccionado. */
  onBook: (serviceId: string) => void
}

export function Services({ onBook }: ServicesProps) {
  const { services } = useBusiness()

  return (
    <BarberSection
      id="barberia-servicios"
      eyebrow="Carta"
      title="Servicios"
      subtitle="Precios claros, sin sorpresas al pagar."
    >
      <ul className="grid gap-4 sm:grid-cols-2 sm:gap-5">
        {services.map((service) => (
          <li key={service.id}>
            <article className="barber-card group flex h-full flex-col p-6 transition duration-200 hover:border-[color:var(--brand-soft)]">
              <div className="flex items-start justify-between gap-4">
                <h3 className="barber-display min-w-0 text-lg sm:text-xl">{service.name}</h3>
                <p className="whitespace-nowrap text-xl font-extrabold tabular-nums text-[color:var(--brand-primary)]">
                  {formatMoney(service.price)}
                </p>
              </div>

              <p className="mt-3 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
                {service.description}
              </p>

              <div className="mt-6 flex items-center justify-between gap-3 border-t border-[color:var(--bs-line)] pt-5">
                <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[color:var(--bs-text-soft)]">
                  {service.duration}
                </span>
                <button
                  type="button"
                  onClick={() => onBook(service.id)}
                  aria-label={`Reservar ${service.name}`}
                  className="barber-btn-ghost min-h-[44px] px-5 text-xs"
                >
                  Reservar
                </button>
              </div>
            </article>
          </li>
        ))}
      </ul>
    </BarberSection>
  )
}
