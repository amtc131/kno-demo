import { Reveal } from '@/components/Section'
import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink, formatMoney } from '@/domain/business/format'

/**
 * Resumen del negocio, justo debajo del hero.
 *
 * Funciona como índice de la página: cada tarjeta lleva a su sección o al enlace
 * externo que corresponde. Todo lo que muestra sale de los datos reales.
 */
export function BusinessOverview({ onBook }: { onBook: () => void }) {
  const business = useBusiness()
  const { services } = business
  const cheapest = Math.min(...services.map((service) => service.price))

  const items = [
    { icon: '✂️', label: 'Servicios', detail: `${services.length} servicios`, href: '#barberia-servicios' },
    { icon: '💰', label: 'Precios', detail: `Desde ${formatMoney(cheapest)}`, href: '#barberia-servicios' },
    { icon: '🕐', label: 'Horarios', detail: business.schedule.open.hours, href: '#barberia-contacto' },
    { icon: '📍', label: 'Ubicación', detail: 'Cómo llegar', href: business.location.mapsUrl, external: true },
    { icon: '📸', label: 'Trabajos', detail: 'Galería', href: '#barberia-galeria' },
    { icon: '📲', label: 'WhatsApp', detail: business.phoneDisplay, href: businessWhatsAppLink(business), external: true },
  ]

  return (
    <section
      id="barberia-resumen"
      className="scroll-mt-20 border-t border-[color:var(--bs-line)] bg-[color:var(--bs-raised)]"
    >
      <div className="mx-auto w-full max-w-6xl px-4 py-16 sm:px-6 sm:py-20">
        <Reveal>
          <header className="max-w-2xl">
            <p className="barber-eyebrow">El negocio</p>
            <h2 className="barber-display mt-5 text-3xl sm:text-4xl">
              Todo lo que necesitas saber
            </h2>
          </header>
        </Reveal>

        <ul className="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((item) => (
            <li key={item.label}>
              <a
                href={item.href}
                {...(item.external ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
                className="barber-card flex min-h-[76px] items-center gap-4 px-5 py-4 transition duration-200 hover:border-[color:var(--brand-soft)]"
              >
                <span aria-hidden="true" className="text-xl">
                  {item.icon}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block text-[11px] font-semibold uppercase tracking-[0.16em] text-[color:var(--bs-text-soft)]">
                    {item.label}
                  </span>
                  <span className="mt-1 block truncate text-sm font-semibold">{item.detail}</span>
                </span>
              </a>
            </li>
          ))}

          {/* Reservas: es la acción principal, así que va como botón. */}
          <li>
            <button
              type="button"
              onClick={onBook}
              className="barber-card flex min-h-[76px] w-full items-center gap-4 px-5 py-4 text-left transition duration-200 hover:border-[color:var(--brand-soft)]"
            >
              <span aria-hidden="true" className="text-xl">
                📅
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-[11px] font-semibold uppercase tracking-[0.16em] text-[color:var(--bs-text-soft)]">
                  Reservas
                </span>
                <span className="mt-1 block truncate text-sm font-semibold text-[color:var(--brand-primary)]">
                  {business.booking.externalUrl ? 'Agenda en línea' : 'Reservar cita'}
                </span>
              </span>
            </button>
          </li>
        </ul>
      </div>
    </section>
  )
}
