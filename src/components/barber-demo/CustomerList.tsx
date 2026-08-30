import { useState } from 'react'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { formatMoney } from '@/domain/business/format'
import type { Customer } from '@/domain/business/types'

function HistoryModal({ customer, onClose }: { customer: Customer | null; onClose: () => void }) {
  return (
    <Modal
      open={Boolean(customer)}
      onClose={onClose}
      title={customer ? `Historial de ${customer.name}` : 'Historial'}
    >
      {customer && (
        <div className="p-5 sm:p-6">
          <dl className="grid grid-cols-1 gap-2 text-center sm:grid-cols-3">
            {[
              { label: 'Visitas', value: String(customer.visits) },
              { label: 'Última visita', value: customer.lastVisit },
              { label: 'Habitual', value: customer.usualService },
            ].map((item) => (
              <div
                key={item.label}
                className="flex items-center justify-between gap-3 rounded-xl bg-surface-soft px-3 py-2.5 text-left sm:flex-col sm:justify-center sm:gap-0 sm:px-2 sm:text-center"
              >
                <dt className="text-xs leading-tight text-ink-muted sm:text-[11px]">{item.label}</dt>
                <dd className="text-sm font-bold leading-tight sm:mt-1">{item.value}</dd>
              </div>
            ))}
          </dl>

          <h4 className="mt-6 text-sm font-bold uppercase tracking-wide text-ink-muted">
            Visitas registradas
          </h4>
          <ul className="mt-3 divide-y divide-line-soft rounded-xl border border-line">
            {customer.history.map((visit, index) => (
              <li key={index} className="flex items-center gap-3 px-4 py-3">
                <span
                  aria-hidden="true"
                  className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg bg-brand-50 text-sm"
                >
                  ✂️
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-semibold">{visit.service}</span>
                  <span className="block truncate text-xs text-ink-muted">{visit.date}</span>
                </span>
                <span className="whitespace-nowrap text-sm font-bold tabular-nums">
                  {formatMoney(visit.amount)}
                </span>
              </li>
            ))}
          </ul>

          <Button onClick={onClose} className="mt-5 w-full">
            Cerrar
          </Button>
        </div>
      )}
    </Modal>
  )
}

/** Historial básico de clientes. En V1 no hay CRM ni recuperación automática. */
export function CustomerList() {
  const { customers } = useBarberDemo()
  const [selected, setSelected] = useState<Customer | null>(null)

  return (
    <div className="space-y-5">
      <div>
        <h3 className="text-lg font-bold uppercase tracking-wide text-ink-muted">Clientes</h3>
        <p className="mt-1 text-sm text-ink-soft">
          {customers.length} clientes registrados. Se dan de alta solos al registrar una atención.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {customers.map((customer) => (
          <article key={customer.id} className="card card-hover flex h-full flex-col p-5">
            <div className="flex items-start gap-3">
              <span
                aria-hidden="true"
                className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-full bg-brand-50 text-sm font-bold text-brand-700"
              >
                {customer.initials}
              </span>
              <div className="min-w-0 flex-1">
                <h4 className="truncate font-bold tracking-tight">{customer.name}</h4>
                <p className="truncate text-xs text-ink-muted">
                  {customer.phone ?? 'Sin teléfono registrado'}
                </p>
              </div>
            </div>

            <dl className="mt-4 flex-1 divide-y divide-line-soft text-sm">
              {[
                { label: 'Visitas', value: String(customer.visits) },
                { label: 'Última visita', value: customer.lastVisit },
                { label: 'Servicio habitual', value: customer.usualService },
              ].map((row) => (
                <div key={row.label} className="flex items-center justify-between gap-3 py-2">
                  <dt className="text-ink-muted">{row.label}</dt>
                  <dd className="min-w-0 truncate text-right font-semibold">{row.value}</dd>
                </div>
              ))}
            </dl>

            <Button
              variant="secondary"
              onClick={() => setSelected(customer)}
              className="mt-4 w-full"
            >
              Ver historial
            </Button>
          </article>
        ))}
      </div>

      <HistoryModal customer={selected} onClose={() => setSelected(null)} />
    </div>
  )
}
