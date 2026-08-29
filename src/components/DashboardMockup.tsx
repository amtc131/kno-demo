import { useCountUp } from '@/hooks/useCountUp'
import { useInView } from '@/hooks/useInView'
import { dashboardStats } from '@/data/demo'

function StatTile({
  label,
  value,
  prefix,
  trend,
  animate,
}: {
  label: string
  value: number
  prefix: string
  trend: string
  animate: boolean
}) {
  const current = useCountUp(value, animate)

  return (
    <div className="rounded-xl border border-line bg-surface-panel p-3 sm:p-4">
      <p className="text-xs font-medium text-ink-muted">{label}</p>
      <p className="mt-1 text-xl font-extrabold tracking-tight tabular-nums sm:text-2xl">
        {prefix}
        {current.toLocaleString('es-MX')}
      </p>
      <p className="mt-1 text-xs font-semibold text-mint-600">{trend}</p>
    </div>
  )
}

/** Mockup estático del panel de administración. No hay datos reales detrás. */
export function DashboardMockup() {
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.3 })

  return (
    <div ref={ref} className="relative">
      {/* Halo suave detrás del panel para separarlo del fondo. */}
      <div
        aria-hidden="true"
        className="absolute inset-x-0 -inset-y-6 -z-10 rounded-[2.5rem] sm:-inset-x-6 bg-gradient-to-br from-brand-100/70 via-brand-50/40 to-transparent blur-2xl"
      />

      <div className="card overflow-hidden shadow-lift">
        <div className="flex items-center gap-2 border-b border-line bg-surface-soft px-4 py-3">
          <span className="h-2.5 w-2.5 rounded-full bg-danger-500/60" aria-hidden="true" />
          <span className="h-2.5 w-2.5 rounded-full bg-warn-500/60" aria-hidden="true" />
          <span className="h-2.5 w-2.5 rounded-full bg-mint-500/60" aria-hidden="true" />
          <p className="ml-2 truncate text-xs font-medium text-ink-muted">
            Panel de Barbería El Primo
          </p>
        </div>

        <div className="p-4 sm:p-5">
          <div className="flex items-baseline justify-between">
            <h3 className="text-sm font-bold uppercase tracking-wide text-ink-muted">Hoy</h3>
            <p className="text-xs text-ink-muted">Martes, 14 de abril</p>
          </div>

          <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
            {dashboardStats.map((stat) => (
              <StatTile key={stat.label} {...stat} animate={inView} />
            ))}
          </div>

          <div className="mt-4 rounded-2xl border border-brand-200 bg-brand-50/70 p-4">
            <div className="flex items-center gap-2">
              <span aria-hidden="true" className="text-lg">🤖</span>
              <h4 className="text-sm font-bold text-brand-900">Asistente</h4>
            </div>
            <p className="mt-2 text-sm leading-relaxed text-brand-900/80">
              «Tienes 4 clientes que podrían regresar esta semana.»
            </p>
            <button
              type="button"
              className="mt-3 inline-flex min-h-[40px] items-center rounded-lg bg-brand-500 px-4 text-sm font-semibold text-surface transition hover:bg-brand-600"
            >
              Ver recomendación
            </button>
          </div>

          <div className="mt-4 space-y-2">
            {[
              { time: '4:00 PM', name: 'Luis Ramírez', service: 'Corte' },
              { time: '5:00 PM', name: 'Ana Torres', service: 'Corte + barba' },
            ].map((appointment) => (
              <div
                key={appointment.time}
                className="flex items-center gap-3 rounded-xl border border-line bg-surface-panel px-3 py-2.5"
              >
                <span className="rounded-lg bg-surface-sunken px-2 py-1 text-xs font-bold tabular-nums text-ink-soft">
                  {appointment.time}
                </span>
                <span className="min-w-0 flex-1 truncate text-sm font-medium">{appointment.name}</span>
                <span className="hidden truncate text-xs text-ink-muted sm:block">
                  {appointment.service}
                </span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
