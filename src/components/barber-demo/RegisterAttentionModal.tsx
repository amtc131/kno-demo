import { useEffect, useState, type FormEvent } from 'react'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import { formatMoney } from '@/domain/business/format'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { fieldClass, labelClass } from '@/lib/formStyles'
import { cn } from '@/lib/cn'
import type { AttentionKind } from '@/domain/business/types'

interface RegisterAttentionModalProps {
  open: boolean
  onClose: () => void
}

/**
 * Registra a quien está en el negocio ahora mismo, con o sin cita.
 * El teléfono es opcional a propósito: muchos clientes de barrio no lo dejan.
 */
export function RegisterAttentionModal({ open, onClose }: RegisterAttentionModalProps) {
  const { registerAttention, services } = useBarberDemo()
  const [name, setName] = useState('')
  const [phone, setPhone] = useState('')
  const [serviceId, setServiceId] = useState(services[0].id)
  const [kind, setKind] = useState<AttentionKind>('sin-cita')
  const [done, setDone] = useState<{ name: string; kind: AttentionKind } | null>(null)

  useEffect(() => {
    if (!open) return
    setName('')
    setPhone('')
    setServiceId(services[0].id)
    setKind('sin-cita')
    setDone(null)
  }, [open, services])

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    registerAttention({ name, phone: phone.trim() || undefined, serviceId, kind })
    setDone({ name: name.trim(), kind })
  }

  return (
    <Modal open={open} onClose={onClose} title={done ? 'Atención registrada' : 'Registrar atención'}>
      {done ? (
        <div className="animate-pop-in p-6 text-center">
          <span
            aria-hidden="true"
            className="mx-auto flex h-16 w-16 items-center justify-center rounded-2xl bg-mint-50 text-3xl"
          >
            ✅
          </span>
          <h3 className="mt-4 text-xl font-bold tracking-tight">
            {done.name} quedó registrado
          </h3>
          <p className="mt-2 text-sm leading-relaxed text-ink-soft">
            {done.kind === 'sin-cita'
              ? 'Aparece en la agenda como Esperando, sin cita previa.'
              : 'Aparece en la agenda como Programada.'}{' '}
            El dashboard y la lista de clientes ya se actualizaron.
          </p>

          <div className="mt-6 flex flex-col gap-2 sm:flex-row">
            <Button variant="secondary" onClick={() => setDone(null)} className="w-full">
              Registrar otro
            </Button>
            <Button onClick={onClose} className="w-full">
              Ver la agenda
            </Button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4 p-5 sm:p-6">
          <div>
            <label htmlFor="atencion-nombre" className={labelClass}>
              Nombre
            </label>
            <input
              id="atencion-nombre"
              type="text"
              required
              autoComplete="name"
              placeholder="Nombre del cliente"
              value={name}
              onChange={(event) => setName(event.target.value)}
              className={fieldClass}
            />
          </div>

          <div>
            <label htmlFor="atencion-telefono" className={labelClass}>
              Teléfono <span className="font-normal text-ink-muted">(opcional)</span>
            </label>
            <input
              id="atencion-telefono"
              type="tel"
              inputMode="tel"
              autoComplete="tel"
              placeholder="Puedes dejarlo vacío"
              value={phone}
              onChange={(event) => setPhone(event.target.value)}
              className={fieldClass}
            />
          </div>

          <div>
            <label htmlFor="atencion-servicio" className={labelClass}>
              Servicio
            </label>
            <select
              id="atencion-servicio"
              value={serviceId}
              onChange={(event) => setServiceId(event.target.value)}
              className={fieldClass}
            >
              {services.map((service) => (
                <option key={service.id} value={service.id}>
                  {service.name} — {formatMoney(service.price)}
                </option>
              ))}
            </select>
          </div>

          <fieldset>
            <legend className={labelClass}>Tipo de atención</legend>
            <div className="grid grid-cols-2 gap-2">
              {(
                [
                  { value: 'cita', icon: '📅', label: 'Cita', hint: 'Tenía hora apartada' },
                  { value: 'sin-cita', icon: '🚶', label: 'Sin cita', hint: 'Llegó directo' },
                ] as const
              ).map((option) => (
                <label
                  key={option.value}
                  className={cn(
                    'flex min-h-[72px] cursor-pointer flex-col items-center justify-center gap-0.5 rounded-xl border-2 px-3 py-2 text-center transition',
                    kind === option.value
                      ? 'border-brand-500 bg-brand-50'
                      : 'border-line hover:border-line-strong',
                  )}
                >
                  <input
                    type="radio"
                    name="tipo-atencion"
                    value={option.value}
                    checked={kind === option.value}
                    onChange={() => setKind(option.value)}
                    className="sr-only"
                  />
                  <span aria-hidden="true" className="text-lg">
                    {option.icon}
                  </span>
                  <span className="text-sm font-bold">{option.label}</span>
                  <span className="text-[11px] leading-tight text-ink-muted">{option.hint}</span>
                </label>
              ))}
            </div>
          </fieldset>

          <Button type="submit" size="lg" className="w-full">
            Registrar
          </Button>
        </form>
      )}
    </Modal>
  )
}
