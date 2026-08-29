import { Button } from '@/components/Button'
import { barber } from '@/data/barberDemoData'

/** Horarios de atención y tarjeta de ubicación. */
export function Schedule() {
  const rows = [
    { ...barber.schedule.weekdays, open: true },
    { ...barber.schedule.sunday, open: false },
  ]

  return (
    <section id="barberia-horarios" className="scroll-mt-20 bg-surface-soft">
      <div className="mx-auto grid w-full max-w-5xl gap-6 px-4 py-12 sm:px-6 sm:py-16 lg:grid-cols-2">
        <div className="card p-6">
          <h2 className="text-xl font-extrabold tracking-tight">Horario de atención</h2>

          <dl className="mt-5 divide-y divide-line">
            {rows.map((row) => (
              <div key={row.days} className="flex items-center justify-between gap-4 py-3">
                <dt className="font-semibold">{row.days}</dt>
                <dd
                  className={
                    row.open ? 'font-medium tabular-nums text-ink-soft' : 'font-medium text-ink-muted'
                  }
                >
                  {row.hours}
                </dd>
              </div>
            ))}
          </dl>

          <p className="mt-4 flex items-start gap-2 rounded-xl bg-brand-50 px-4 py-3 text-sm leading-relaxed text-brand-900">
            <span aria-hidden="true">ℹ️</span>
            {barber.schedule.note}
          </p>
        </div>

        <div className="card p-6">
          <h2 className="text-xl font-extrabold tracking-tight">Ubicación</h2>

          <ul className="mt-5 space-y-3 text-sm">
            <li className="flex items-start gap-2.5">
              <span aria-hidden="true">📍</span>
              <span className="font-semibold">{barber.location.area}</span>
            </li>
            <li className="flex items-start gap-2.5">
              <span aria-hidden="true">📍</span>
              <span>
                <span className="font-semibold">{barber.name}</span>
                <span className="block text-ink-soft">{barber.location.address}</span>
                <span className="block text-ink-muted">{barber.location.reference}</span>
              </span>
            </li>
          </ul>

          {/* Mapa ilustrativo: la versión final integraría el mapa real del negocio. */}
          <div
            className="mt-5 flex h-32 items-center justify-center rounded-xl bg-surface-sunken text-3xl"
            role="img"
            aria-label="Mapa de ejemplo de la ubicación de la barbería"
          >
            <span aria-hidden="true">🗺️</span>
          </div>

          <Button variant="secondary" className="mt-5 w-full">
            Cómo llegar
          </Button>
        </div>
      </div>
    </section>
  )
}
