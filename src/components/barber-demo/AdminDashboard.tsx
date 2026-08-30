import { Badge } from '@/components/ui/Badge'
import { EmptyState } from '@/components/ui/EmptyState'
import { KpiCard } from '@/components/ui/KpiCard'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { to12h } from '@/domain/business/format'
import { useInView } from '@/hooks/useInView'

function greeting(): string {
  const hour = new Date().getHours()
  if (hour < 12) return 'Buenos días'
  if (hour < 19) return 'Buenas tardes'
  return 'Buenas noches'
}

/** Inicio del panel: saludo, métricas del día y lo que viene. */
export function AdminDashboard() {
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.1 })
  const { stats, upcoming, activity, serviceById } = useBarberDemo()

  return (
    <div ref={ref} className="space-y-6">
      <header>
        <h2 className="text-lg font-bold tracking-tight">
          {greeting()} <span aria-hidden="true">👋</span>
        </h2>
        <p className="mt-1 text-sm text-ink-soft">Aquí tienes el resumen de hoy.</p>
      </header>

      <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
        <KpiCard
          icon="👥"
          label="Atendidos hoy"
          value={stats.attended}
          hint="clientes que ya pasaron"
          animate={inView}
        />
        <KpiCard
          icon="📅"
          label="Con cita"
          value={stats.withAppointment}
          hint="tenían hora apartada"
          animate={inView}
        />
        <KpiCard
          icon="🚶"
          label="Sin cita"
          value={stats.walkIn}
          hint="llegaron directo"
          animate={inView}
        />
        <KpiCard
          icon="💰"
          label="Ventas"
          value={stats.sales}
          prefix="$"
          hint="cobrado hoy"
          animate={inView}
        />
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="panel p-5">
          <header className="flex items-center justify-between gap-3">
            <h3 className="font-bold tracking-tight">Próximas citas</h3>
            <Badge tone="brand">{upcoming.length}</Badge>
          </header>

          {upcoming.length === 0 ? (
            <EmptyState
              icon="📅"
              title="No quedan citas para hoy"
              description="Las nuevas reservas aparecerán aquí automáticamente."
              className="mt-4"
            />
          ) : (
            <ul className="mt-4 divide-y divide-line-soft">
              {upcoming.map((entry) => (
                <li key={entry.id} className="flex items-center gap-3 py-3">
                  <span className="w-[4.5rem] flex-shrink-0 text-sm font-bold tabular-nums">
                    {to12h(entry.time)}
                  </span>
                  <span className="min-w-0 flex-1 truncate text-sm font-medium">
                    {entry.customer}
                  </span>
                  <span className="min-w-0 shrink truncate text-sm text-ink-muted">
                    {serviceById(entry.serviceId).name}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="panel p-5">
          <h3 className="font-bold tracking-tight">Actividad reciente</h3>

          <ol className="mt-4 space-y-3">
            {activity.slice(0, 6).map((item, index) => (
              <li key={item.id} className="flex gap-3">
                {/* Línea de tiempo discreta. */}
                <span aria-hidden="true" className="flex flex-col items-center pt-1.5">
                  <span
                    className={
                      index === 0
                        ? 'h-2 w-2 rounded-full bg-accent-500'
                        : 'h-2 w-2 rounded-full bg-line-strong'
                    }
                  />
                  {index < Math.min(activity.length, 6) - 1 && (
                    <span className="mt-1 w-px flex-1 bg-line" />
                  )}
                </span>
                <span className="flex-1 pb-1">
                  <span className="block text-sm leading-relaxed">{item.text}</span>
                  <span className="block text-xs tabular-nums text-ink-muted">{item.time}</span>
                </span>
              </li>
            ))}
          </ol>
        </section>
      </div>
    </div>
  )
}
