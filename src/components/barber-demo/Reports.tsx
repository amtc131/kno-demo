import { Badge } from '@/components/ui/Badge'
import { KpiCard } from '@/components/ui/KpiCard'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { formatMoney } from '@/domain/business/format'
import { useInView } from '@/hooks/useInView'

/**
 * Reportes básicos (incluidos en el Plan Negocio): se calculan a partir de la
 * agenda del día. Sin gráficas: solo las cifras que un dueño necesita ver.
 */
export function Reports() {
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.1 })
  const { agenda, stats, customers, services, serviceById } = useBarberDemo()

  const attended = agenda.filter((entry) => entry.status === 'ATENDIDA')

  // Reparto por servicio, ordenado por lo que más se cobró.
  const byService = services
    .map((service) => {
      const count = attended.filter((entry) => entry.serviceId === service.id).length
      return { service, count, total: count * service.price }
    })
    .filter((row) => row.count > 0)
    .sort((a, b) => b.total - a.total)

  const maxTotal = Math.max(1, ...byService.map((row) => row.total))
  const ticket = stats.attended > 0 ? Math.round(stats.sales / stats.attended) : 0

  return (
    <div ref={ref} className="space-y-6">
      <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
        <KpiCard icon="💰" label="Ventas del día" value={stats.sales} prefix="$" animate={inView} />
        <KpiCard icon="🧾" label="Ticket promedio" value={ticket} prefix="$" animate={inView} />
        <KpiCard icon="👥" label="Atendidos" value={stats.attended} animate={inView} />
        <KpiCard icon="🗂️" label="Clientes registrados" value={customers.length} animate={inView} />
      </div>

      <section className="panel p-5">
        <header className="flex flex-wrap items-center justify-between gap-3">
          <h3 className="font-bold tracking-tight">Servicios del día</h3>
          <Badge tone="neutral">{attended.length} atenciones</Badge>
        </header>

        <ul className="mt-5 space-y-4">
          {byService.map((row) => (
            <li key={row.service.id}>
              <div className="flex items-center justify-between gap-3 text-sm">
                <span className="flex min-w-0 items-center gap-2">
                  <span aria-hidden="true">{row.service.icon}</span>
                  <span className="truncate font-medium">{row.service.name}</span>
                </span>
                <span className="flex flex-shrink-0 items-center gap-3">
                  <span className="text-ink-muted">×{row.count}</span>
                  <span className="w-20 text-right font-bold tabular-nums">
                    {formatMoney(row.total)}
                  </span>
                </span>
              </div>
              {/* Barra proporcional: comparación sin necesidad de una gráfica. */}
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-sunken">
                <div
                  className="h-full rounded-full bg-brand-500 transition-all duration-700"
                  style={{ width: `${Math.round((row.total / maxTotal) * 100)}%` }}
                />
              </div>
            </li>
          ))}
        </ul>
      </section>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="panel p-5">
          <h3 className="font-bold tracking-tight">Cómo llegaron</h3>
          <ul className="mt-4 space-y-3">
            {[
              { icon: '📅', label: 'Con cita', value: stats.withAppointment },
              { icon: '🚶', label: 'Sin cita', value: stats.walkIn },
            ].map((row) => {
              const percent =
                stats.attended > 0 ? Math.round((row.value / stats.attended) * 100) : 0
              return (
                <li key={row.label}>
                  <div className="flex items-center justify-between gap-3 text-sm">
                    <span className="flex items-center gap-2 font-medium">
                      <span aria-hidden="true">{row.icon}</span>
                      {row.label}
                    </span>
                    <span className="tabular-nums text-ink-soft">
                      {row.value} · {percent}%
                    </span>
                  </div>
                  <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-sunken">
                    <div
                      className="h-full rounded-full bg-accent-500 transition-all duration-700"
                      style={{ width: `${percent}%` }}
                    />
                  </div>
                </li>
              )
            })}
          </ul>
        </section>

        <section className="panel p-5">
          <h3 className="font-bold tracking-tight">Últimas atenciones</h3>
          <ul className="mt-4 divide-y divide-line-soft">
            {attended
              .slice(-5)
              .reverse()
              .map((entry) => (
                <li key={entry.id} className="flex items-center gap-3 py-2.5 text-sm">
                  <span className="w-12 flex-shrink-0 font-bold tabular-nums">{entry.time}</span>
                  <span className="min-w-0 flex-1 truncate font-medium">{entry.customer}</span>
                  <span className="min-w-0 shrink truncate text-ink-muted">
                    {serviceById(entry.serviceId).name}
                  </span>
                </li>
              ))}
          </ul>
        </section>
      </div>

      <p className="rounded-xl border border-line bg-surface-panel px-4 py-3 text-xs leading-relaxed text-ink-muted">
        Reportes básicos del Plan Negocio, calculados con la agenda de hoy. Los reportes avanzados
        (histórico, comparativas por periodo) forman parte del Plan Pro, todavía en desarrollo.
      </p>
    </div>
  )
}
