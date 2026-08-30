import { useEffect, useState, type FormEvent } from 'react'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import { useBusiness } from '@/domain/business/BusinessContext'
import { formatMoney } from '@/domain/business/format'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { fieldClass, labelClass } from '@/lib/formStyles'

interface BookingModalProps {
  open: boolean
  onClose: () => void
  /** Servicio preseleccionado cuando se abre desde una tarjeta de servicio. */
  initialServiceId?: string
}

interface BookingValues {
  nombre: string
  telefono: string
  servicio: string
  fecha: string
  hora: string
}

/** Fecha de hoy en formato aceptado por <input type="date">. */
function today(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60000
  return new Date(now.getTime() - offset).toISOString().slice(0, 10)
}

/**
 * Reserva de cita. Todo se maneja con estado local: no hay backend ni se guarda nada.
 */
export function BookingModal({ open, onClose, initialServiceId }: BookingModalProps) {
  const business = useBusiness()
  const { services } = business
  const { availableSlots } = business.booking
  const [values, setValues] = useState<BookingValues>({
    nombre: '',
    telefono: '',
    servicio: initialServiceId ?? services[0].id,
    fecha: today(),
    hora: availableSlots[0],
  })
  const [confirmed, setConfirmed] = useState(false)
  const { registerAttention } = useBarberDemo()

  // Al abrir desde una tarjeta de servicio, ese servicio queda seleccionado.
  useEffect(() => {
    if (!open) return
    setConfirmed(false)
    setValues((current) => ({ ...current, servicio: initialServiceId ?? current.servicio }))
  }, [open, initialServiceId])

  const update =
    (field: keyof BookingValues) =>
    (event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setValues((current) => ({ ...current, [field]: event.target.value }))

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    // La reserva entra en la agenda compartida: se ve en Agenda, Clientes y Dashboard.
    registerAttention({
      name: values.nombre,
      phone: values.telefono.trim() || undefined,
      serviceId: values.servicio,
      kind: 'cita',
    })
    setConfirmed(true)
  }

  const service = services.find((item) => item.id === values.servicio) ?? services[0]

  return (
    <Modal open={open} onClose={onClose} title={confirmed ? 'Reserva confirmada' : 'Reservar cita'}>
      {confirmed ? (
        <div className="animate-pop-in p-6 text-center">
          <span
            aria-hidden="true"
            className="mx-auto flex h-16 w-16 items-center justify-center rounded-2xl bg-mint-50 text-3xl"
          >
            ✅
          </span>
          <h3 className="mt-4 text-xl font-bold tracking-tight">Reserva confirmada.</h3>
          <p className="mt-1 text-sm text-ink-soft">
            {values.nombre ? `Gracias, ${values.nombre.split(' ')[0]}.` : 'Gracias.'} Te esperamos.
          </p>

          <dl className="mt-5 divide-y divide-line rounded-xl border border-line text-left text-sm">
            {[
              { label: 'Negocio', value: business.name },
              { label: 'Servicio', value: `${service.name} — ${formatMoney(service.price)}` },
              { label: 'Fecha', value: values.fecha },
              { label: 'Hora', value: values.hora },
              { label: 'Teléfono', value: values.telefono || '—' },
            ].map((row) => (
              <div key={row.label} className="flex items-center justify-between gap-3 px-4 py-2.5">
                <dt className="text-ink-muted">{row.label}</dt>
                <dd className="min-w-0 truncate text-right font-semibold">{row.value}</dd>
              </div>
            ))}
          </dl>

          <p className="mt-4 rounded-lg bg-warn-50 px-3 py-2 text-xs leading-relaxed text-warn-500">
            Demostración: la reserva aparece en tu agenda, pero no se guarda al recargar.
          </p>

          <div className="mt-5 flex flex-col gap-2 sm:flex-row">
            <Button variant="secondary" onClick={() => setConfirmed(false)} className="w-full">
              Hacer otra reserva
            </Button>
            <Button onClick={onClose} className="w-full">
              Listo
            </Button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4 p-5 sm:p-6">
          <div>
            <label htmlFor="reserva-nombre" className={labelClass}>
              Nombre
            </label>
            <input
              id="reserva-nombre"
              type="text"
              required
              autoComplete="name"
              placeholder="Tu nombre"
              value={values.nombre}
              onChange={update('nombre')}
              className={fieldClass}
            />
          </div>

          <div>
            <label htmlFor="reserva-telefono" className={labelClass}>
              Teléfono <span className="font-normal text-ink-muted">(opcional)</span>
            </label>
            <input
              id="reserva-telefono"
              type="tel"
              inputMode="tel"
              autoComplete="tel"
              placeholder="Puedes dejarlo vacío"
              value={values.telefono}
              onChange={update('telefono')}
              className={fieldClass}
            />
          </div>

          <div>
            <label htmlFor="reserva-servicio" className={labelClass}>
              Servicio
            </label>
            <select
              id="reserva-servicio"
              value={values.servicio}
              onChange={update('servicio')}
              className={fieldClass}
            >
              {services.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name} — {formatMoney(item.price)}
                </option>
              ))}
            </select>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label htmlFor="reserva-fecha" className={labelClass}>
                Fecha
              </label>
              <input
                id="reserva-fecha"
                type="date"
                required
                min={today()}
                value={values.fecha}
                onChange={update('fecha')}
                className={fieldClass}
              />
            </div>

            <div>
              <label htmlFor="reserva-hora" className={labelClass}>
                Hora
              </label>
              <select
                id="reserva-hora"
                value={values.hora}
                onChange={update('hora')}
                className={fieldClass}
              >
                {availableSlots.map((slot) => (
                  <option key={slot} value={slot}>
                    {slot}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <Button type="submit" size="lg" className="w-full">
            Confirmar reserva
          </Button>
        </form>
      )}
    </Modal>
  )
}
