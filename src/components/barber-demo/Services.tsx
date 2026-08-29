import { Button } from '@/components/Button'
import { formatMoney, services } from '@/data/barberDemoData'

interface ServicesProps {
  /** Abre la reserva con el servicio ya seleccionado. */
  onBook: (serviceId: string) => void
}

export function Services({ onBook }: ServicesProps) {
  return (
    <section id="barberia-servicios" className="scroll-mt-20 bg-surface-panel">
      <div className="mx-auto w-full max-w-5xl px-4 py-12 sm:px-6 sm:py-16">
        <header>
          <h2 className="text-2xl font-extrabold tracking-tight sm:text-3xl">Servicios</h2>
          <p className="mt-2 text-ink-soft">Precios claros, sin sorpresas al pagar.</p>
        </header>

        <ul className="mt-8 grid gap-4 sm:grid-cols-2">
          {services.map((service) => (
            <li key={service.id}>
              <article className="card card-hover flex h-full flex-col p-5">
                <div className="flex items-start gap-3">
                  <span
                    aria-hidden="true"
                    className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl bg-brand-50 text-xl"
                  >
                    {service.icon}
                  </span>
                  <div className="min-w-0 flex-1">
                    <h3 className="text-lg font-bold tracking-tight">{service.name}</h3>
                    <p className="mt-1 text-sm leading-relaxed text-ink-soft">
                      {service.description}
                    </p>
                  </div>
                  <p className="whitespace-nowrap text-xl font-extrabold tabular-nums">
                    {formatMoney(service.price)}
                  </p>
                </div>

                <div className="mt-5 flex items-center justify-between gap-3">
                  <span className="rounded-full bg-surface-sunken px-2.5 py-1 text-xs font-semibold text-ink-soft">
                    ⏱ {service.duration}
                  </span>
                  <Button
                    onClick={() => onBook(service.id)}
                    aria-label={`Reservar ${service.name}`}
                  >
                    Reservar
                  </Button>
                </div>
              </article>
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}
