import { useState } from 'react'
import { Button } from '@/components/Button'
import { Badge } from '@/components/ui/Badge'
import { RegisterAttentionModal } from '@/components/barber-demo/RegisterAttentionModal'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { kindMeta, statusMeta } from '@/components/barber-demo/labels'
import { formatMoney } from '@/domain/business/format'
import type { Appointment, AttentionStatus } from '@/domain/business/types'
import { cn } from '@/lib/cn'

/** Siguiente paso natural para cada estado, para avanzar el día con un toque. */
const nextStep: Partial<Record<AttentionStatus, { to: AttentionStatus; label: string }>> = {
  PROGRAMADA: { to: 'ESPERANDO', label: 'Ya llegó' },
  ESPERANDO: { to: 'EN_ATENCION', label: 'Pasar a la silla' },
  EN_ATENCION: { to: 'ATENDIDA', label: 'Terminar' },
}

const filters = [
  { id: 'todas', label: 'Todas' },
  { id: 'PROGRAMADA', label: 'Programadas' },
  { id: 'ESPERANDO', label: 'Esperando' },
  { id: 'EN_ATENCION', label: 'En atención' },
  { id: 'ATENDIDA', label: 'Atendidas' },
] as const

function StatusBadge({ status }: { status: AttentionStatus }) {
  const meta = statusMeta[status]
  return <Badge tone={meta.tone}>{meta.label}</Badge>
}

function KindBadge({ entry }: { entry: Appointment }) {
  const meta = kindMeta[entry.kind]
  // Con cita es lo esperado (neutral); sin cita destaca en ámbar.
  return (
    <Badge tone={entry.kind === 'sin-cita' ? 'warning' : 'neutral'} icon={meta.icon}>
      {meta.label}
    </Badge>
  )
}

function AgendaRow({ entry }: { entry: Appointment }) {
  const { changeStatus, serviceById } = useBarberDemo()
  const service = serviceById(entry.serviceId)
  const step = nextStep[entry.status]
  const closed = entry.status === 'ATENDIDA' || entry.status === 'CANCELADA'

  return (
    <li
      className={cn(
        'flex flex-col gap-3 p-4 transition sm:flex-row sm:items-center sm:gap-4',
        entry.status === 'EN_ATENCION' && 'bg-brand-50/50',
        entry.status === 'ESPERANDO' && 'bg-warn-50/40',
      )}
    >
      <span className="w-16 flex-shrink-0 text-base font-extrabold tabular-nums">{entry.time}</span>

      <div className="min-w-0 flex-1">
        <p className="truncate font-bold tracking-tight">{entry.customer}</p>
        <p className="truncate text-sm text-ink-soft">
          {service.name} · {formatMoney(service.price)}
          {entry.phone ? ` · ${entry.phone}` : ''}
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <KindBadge entry={entry} />
        <StatusBadge status={entry.status} />
      </div>

      {/* Sin ancho fijo: las etiquetas varían ("Ya llegó", "Pasar a la silla") y un
          contenedor estrecho hacía que los botones se encimaran. Al alinearlos a la
          derecha, todas las filas terminan en el mismo borde. */}
      <div className="flex flex-shrink-0 flex-wrap items-center gap-2 sm:justify-end">
        {step && (
          <Button
            onClick={() => changeStatus(entry.id, step.to)}
            // En móvil ocupa el espacio que queda junto a "Cancelar"; en escritorio, su ancho natural.
            className="flex-1 flex-shrink-0 sm:flex-none"
          >
            {step.label}
          </Button>
        )}
        {!closed && (
          <button
            type="button"
            onClick={() => changeStatus(entry.id, 'CANCELADA')}
            className="min-h-[44px] flex-shrink-0 whitespace-nowrap rounded-xl px-3 text-sm font-semibold text-ink-muted transition hover:bg-danger-50 hover:text-danger-500"
          >
            Cancelar
          </button>
        )}
      </div>
    </li>
  )
}

export function Agenda() {
  const { agenda, stats } = useBarberDemo()
  const [filter, setFilter] = useState<(typeof filters)[number]['id']>('todas')
  const [registering, setRegistering] = useState(false)

  const visible = filter === 'todas' ? agenda : agenda.filter((entry) => entry.status === filter)

  return (
    <div className="space-y-5">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 className="text-base font-bold tracking-tight">Hoy</h3>
          <p className="mt-1 text-sm text-ink-soft">
            {stats.attended} atendidos · {agenda.length} registros en el día
          </p>
        </div>

        <Button size="lg" onClick={() => setRegistering(true)} className="w-full sm:w-auto">
          + Registrar atención
        </Button>
      </div>

      {/* Filtros por estado: en móvil se desplazan de lado. */}
      <div className="-mx-4 overflow-x-auto px-4 sm:mx-0 sm:px-0">
        <div className="flex w-max gap-2 sm:w-auto sm:flex-wrap">
          {filters.map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => setFilter(item.id)}
              aria-pressed={filter === item.id}
              className={cn(
                'min-h-[44px] whitespace-nowrap rounded-full border px-4 text-sm font-semibold transition sm:min-h-[40px]',
                filter === item.id
                  ? 'border-brand-600 bg-brand-500 text-surface'
                  : 'border-line-strong bg-surface-panel text-ink-soft hover:border-brand-300 hover:text-brand-700',
              )}
            >
              {item.label}
            </button>
          ))}
        </div>
      </div>

      <div className="card overflow-hidden">
        {visible.length === 0 ? (
          <p className="p-8 text-center text-sm text-ink-soft">
            No hay registros con ese estado ahora mismo.
          </p>
        ) : (
          <ul className="divide-y divide-line-soft">
            {visible.map((entry) => (
              <AgendaRow key={entry.id} entry={entry} />
            ))}
          </ul>
        )}
      </div>

      <p className="rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
        <strong>Demostración.</strong> La agenda vive en memoria: los cambios se pierden al
        recargar la página.
      </p>

      <RegisterAttentionModal open={registering} onClose={() => setRegistering(false)} />
    </div>
  )
}
